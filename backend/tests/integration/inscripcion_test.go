package integration

import (
	"bytes"
	"context"
	"encoding/base64"
	"testing"
	"time"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/inscripcion/documental"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

func prepararProcesoInscripcion(t *testing.T, b *testutil.BaseDePrueba, anio int, periodo string) (string, string) {
	t.Helper()
	ctx := context.Background()
	crearID := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := b.Duenio.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	id := crearID(`INSERT INTO proceso (anio, periodo, estado, creado_por)
		VALUES ($1, $2, 'LISTO_PARA_CONVOCAR', 'admin-prueba') RETURNING id`, anio, periodo)
	conf := crearID(`INSERT INTO configuracion_version (proceso_id, numero, creado_por)
		VALUES ($1, 1, 'admin-prueba') RETURNING id`, id)
	carga := crearID(`INSERT INTO carga (proceso_id, tipo, nombre_archivo, formato, tamano_bytes, estado, subido_por)
		VALUES ($1, 'PADRON', 'padron.csv', 'CSV', 0, 'APROBADA', 'admin-prueba') RETURNING id`, id)
	padron := crearID(`INSERT INTO padron_version (proceso_id, numero, estado, origen, carga_a_id)
		VALUES ($1, 1, 'APROBADO', 'RESTAURACION', $2) RETURNING id`, id, carga)
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO huella (proceso_id, cierre, elemento, version_id, valor, snapshot, calculada_por)
		VALUES ($1, 1, 'CONFIGURACION', $2, repeat('0',64), 'x'::bytea, 'admin-prueba'),
		       ($1, 1, 'PADRON', $3, repeat('0',64), 'x'::bytea, 'admin-prueba')`, id, conf, padron); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO hito_cronograma (configuracion_version_id, hito, inicio, fin)
		VALUES ($1, 'INSCRIPCION', NOW() - interval '1 hour', NOW() + interval '1 hour'),
		       ($1, 'SUBSANACION_OBSERVACIONES', NOW() + interval '2 hour', NOW() + interval '3 hour'),
		       ($1, 'PUBLICACION_APTOS_NO_APTOS', NOW() + interval '4 hour', NOW() + interval '5 hour')`, conf); err != nil {
		t.Fatal(err)
	}
	return id, carga
}

// T005: restricciones de esquema, aislamiento entre procesos e idempotencia en PostgreSQL real.
func TestInscripcionAislamientoRestriccionesEIdempotencia(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)

	pA, cargaA := prepararProcesoInscripcion(t, b, 2026, "II")
	pB, cargaB := prepararProcesoInscripcion(t, b, 2027, "I")

	aperturas := inscripcionpg.Aperturas{Pool: b.API}
	for _, pid := range []string{pA, pB} {
		entrada := auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional", Accion: casosdeuso.AccionAbrir, ElementoTipo: "proceso", ElementoID: pid}
		if _, err := aperturas.Abrir(ctx, pid, 1, entrada); err != nil {
			t.Fatalf("abrir proceso %s: %v", pid, err)
		}
	}

	// Restricción: identidad única por (tipo_documento, numero_documento).
	b.EjecutarSQL(t,
		`INSERT INTO identidad_postulante (usuario, tipo_documento, numero_documento) VALUES ('post.unico', 'DNI', '70123456')`,
		`INSERT INTO postulante_habilitado (carga_id, fila_origen, tipo_documento, numero_documento, apellido_paterno, apellido_materno, nombres, profesion_codigo, nota, nacio_en_extranjero)
		 VALUES ('`+cargaA+`', 1, 'DNI', '70123456', 'Quispe', 'Rojas', 'Ana', (SELECT codigo FROM profesion ORDER BY codigo LIMIT 1), 15.5, false),
		        ('`+cargaB+`', 1, 'DNI', '70123456', 'Quispe', 'Rojas', 'Ana', (SELECT codigo FROM profesion ORDER BY codigo LIMIT 1), 16.0, false)`,
	)
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO identidad_postulante (usuario, tipo_documento, numero_documento) VALUES ('post.duplicado', 'DNI', '70123456')`); err == nil {
		t.Fatal("debió rechazar documento duplicado en identidad_postulante")
	}

	cif := testutil.Cifrador(t)
	postulantes := casosdeuso.Postulantes{Repo: inscripcionpg.Postulantes{Pool: b.API, Cifrador: cif}}

	perfilA, err := postulantes.Perfil(ctx, pA, "post.unico")
	if err != nil {
		t.Fatal(err)
	}
	perfilB, err := postulantes.Perfil(ctx, pB, "post.unico")
	if err != nil {
		t.Fatal(err)
	}

	// Aislamiento: un expediente en A y otro independiente en B.
	datosA := casosdeuso.Datos{Profesion: perfilA.Profesiones[0], Correo: "ana.a@example.test", Paso: 2}
	expA, err := postulantes.Guardar(ctx, pA, "post.unico", datosA, 0, "clave-borrador-a")
	if err != nil {
		t.Fatal(err)
	}
	// Idempotencia de borrador: repetir con la misma clave devuelve el mismo expediente y versión.
	expARep, err := postulantes.Guardar(ctx, pA, "post.unico", datosA, 0, "clave-borrador-a")
	if err != nil || expARep.ID != expA.ID || expARep.Version != expA.Version {
		t.Fatalf("idempotencia borrador: %+v vs %+v (%v)", expARep, expA, err)
	}

	datosB := casosdeuso.Datos{Profesion: perfilB.Profesiones[0], Correo: "ana.b@example.test", Paso: 2}
	expB, err := postulantes.Guardar(ctx, pB, "post.unico", datosB, 0, "clave-borrador-b")
	if err != nil || expB.ID == expA.ID {
		t.Fatalf("aislamiento entre procesos falló: A=%s B=%s err=%v", expA.ID, expB.ID, err)
	}

	// Restricción UNIQUE (proceso_id, usuario) en expediente_inscripcion.
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO expediente_inscripcion (proceso_id, usuario, profesion, paso, contacto_cifrado, clave_guardado)
		VALUES ($1, 'post.unico', $2, 1, 'x'::bytea, 'otra')`, pA, perfilA.Profesiones[0]); err == nil {
		t.Fatal("debió rechazar segundo expediente del mismo usuario en el mismo proceso")
	}

	// Aislamiento de titularidad: usar expediente de A con proceso B debe fallar.
	c1, err := documental.NuevoAlmacenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c2, err := documental.NuevoAlmacenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	firma, err := documental.NuevoFirmante(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	pdfValido, err := firma.Cargo("muestra", pA, expA.ID, perfilA.Profesiones[0], "h1", "h2", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	docs := casosdeuso.Documentos{
		Repo:       inscripcionpg.Documentos{Pool: b.API, Cifrador: cif, Principal: c1, Replica: c2, Firma: firma, SimularVerificacion: true},
		Escaner:    &antivirus.Simulado{},
		ValidarPDF: documental.ValidarPDF,
	}

	cruzado := casosdeuso.AccionExpediente{
		Proceso: pB, Expediente: expA.ID, Version: expA.Version, Clave: "cruzado",
		Actor: auditoria.Entrada{Usuario: "post.unico", Rol: "postulante", Accion: "ADJUNTAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: expA.ID},
	}
	if _, _, err := docs.Adjuntar(ctx, cruzado, casosdeuso.Colegiatura, bytes.NewReader(pdfValido)); err == nil {
		t.Fatal("debió impedir operar el expediente de proceso A dentro de proceso B")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "BORRADOR_NO_ENCONTRADO" {
		t.Fatalf("esperaba BORRADOR_NO_ENCONTRADO por cruce de proceso, obtuve %v", err)
	}

	// Idempotencia de confirmación y cargo único en proceso A.
	act := casosdeuso.AccionExpediente{
		Proceso: pA, Expediente: expA.ID, Version: expA.Version, Clave: "pdf-col",
		Actor: auditoria.Entrada{Usuario: "post.unico", Rol: "postulante", Accion: "ADJUNTAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: expA.ID},
	}
	doc1, v1, err := docs.Adjuntar(ctx, act, casosdeuso.Colegiatura, bytes.NewReader(pdfValido))
	if err != nil {
		t.Fatal(err)
	}
	act.Version, act.Clave = v1, "pdf-ppp"
	doc2, v2, err := docs.Adjuntar(ctx, act, casosdeuso.PPP, bytes.NewReader(pdfValido))
	if err != nil {
		t.Fatal(err)
	}
	act.Version, act.Clave, act.Actor.Accion = v2, "confirmar-a", "CONFIRMAR_INSCRIPCION"
	conf := casosdeuso.Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{doc1.ID, doc2.ID}}

	rec1, _, err := docs.Confirmar(ctx, act, conf)
	if err != nil {
		t.Fatal(err)
	}
	rec2, _, err := docs.Confirmar(ctx, act, conf)
	if err != nil {
		t.Fatal(err)
	}
	if rec1.ID != rec2.ID || !rec1.Instante.Equal(rec2.Instante) {
		t.Fatalf("idempotencia de confirmación rota: %+v vs %+v", rec1, rec2)
	}
	var cargos int
	if err := b.Duenio.QueryRow(ctx, `SELECT count(*) FROM cargo_inscripcion WHERE expediente_id = $1`, expA.ID).Scan(&cargos); err != nil || cargos != 1 {
		t.Fatalf("esperaba 1 cargo en base, hay %d (err=%v)", cargos, err)
	}
}
