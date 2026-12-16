package postgres_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"strconv"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/inscripcion/documental"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/tests/testutil"
)

func TestRevisionReparteYRestringeAcceso(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)
	id, _ := prepararProceso(t, b)
	_, err := (inscripcionpg.Aperturas{Pool: b.API}).Abrir(ctx, id, 1, auditoria.Entrada{
		Usuario: "admin", Accion: "ABRIR_INSCRIPCION", ElementoTipo: "proceso", ElementoID: id})
	if err != nil {
		t.Fatal(err)
	}
	contenido := []byte("PDF sintético de prueba de custodia")
	cif := testutil.Cifrador(t)
	prepararColaRevision(ctx, t, b, id, fmt.Sprintf("%x", sha256.Sum256(contenido)), cif.Cifrar([]byte("{}")))
	repo := inscripcionpg.Revisores{Pool: b.API}
	r := casosdeuso.Revisores{Repo: repo}
	espera, err := repo.Bandeja(ctx, id, "admin", true, "PENDIENTE_ASIGNACION", "")
	if err != nil || len(espera.Items) != 10 {
		t.Fatalf("bandeja sin asignación: %+v %v", espera, err)
	}
	b.EjecutarSQL(t, "INSERT INTO revisor_inscripcion(usuario) VALUES ('rev1'),('rev2'),('rev3')")
	if err := (inscripcionpg.Reparto{Pool: b.API}).AtenderPendientes(ctx); err != nil {
		t.Fatal(err)
	}
	mios, err := repo.MisProcesos(ctx, "rev1")
	if err != nil || len(mios) != 1 || mios[0].ID != id {
		t.Fatalf("procesos asignados: %+v %v", mios, err)
	}
	ajenos, err := repo.MisProcesos(ctx, "cuenta-ajena")
	if err != nil || len(ajenos) != 0 {
		t.Fatalf("procesos visibles para una cuenta ajena: %+v %v", ajenos, err)
	}
	var primero casosdeuso.EntradaBandeja
	for _, usuario := range []string{"rev1", "rev2", "rev3"} {
		lote, err := repo.Bandeja(ctx, id, usuario, false, "INSCRITO", "")
		n := 3
		if usuario == "rev1" {
			n = 4
		}
		if err != nil || len(lote.Items) != n {
			t.Fatalf("reparto de %s: %+v %v", usuario, lote, err)
		}
		if usuario == "rev1" {
			primero = lote.Items[0]
		}
	}
	a := casosdeuso.AccionExpediente{Proceso: id, Expediente: primero.Expediente, Clave: "revisar-1",
		Actor: auditoria.Entrada{Usuario: "rev1", Accion: "REVISAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: primero.Expediente}}
	ver := func() casosdeuso.DetalleRevision {
		t.Helper()
		d, err := repo.Detalle(ctx, a)
		if err != nil {
			t.Fatal(err)
		}
		a.Version = d.Version
		return d
	}
	detalle := ver()
	if len(detalle.Archivos) != 2 {
		t.Fatalf("archivos inesperados: %+v", detalle)
	}
	p1, p2 := detalle.Archivos[0].ID, detalle.Archivos[1].ID
	otra := a
	otra.Actor.Usuario = "rev2"
	if _, err = repo.Detalle(ctx, otra); err == nil {
		t.Fatal("revisor ajeno consultó el expediente")
	}
	principal, err := documental.NuevoAlmacenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	replica, err := documental.NuevoAlmacenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = replica.Poner(ctx, p1, cif.Cifrar(contenido)); err != nil {
		t.Fatal(err)
	}
	docs := inscripcionpg.Documentos{Pool: b.API, Cifrador: cif, Principal: principal, Replica: replica}
	if pdf, err := docs.Archivo(ctx, a, p1, false, true); err != nil || !bytes.Equal(pdf, contenido) {
		t.Fatalf("no leyó desde la copia disponible: %v", err)
	}
	if _, err = docs.Archivo(ctx, otra, p1, false, true); err == nil {
		t.Fatal("revisor ajeno descargó el PDF")
	}
	if err = r.Registrar(ctx, a, casosdeuso.Revision{Documento: p1, Decision: casosdeuso.Conforme}); err != nil {
		t.Fatal(err)
	}
	if err = repo.Devolver(ctx, a); err == nil {
		t.Fatal("devolvió con una versión obsoleta")
	}
	ver()
	if err = repo.Devolver(ctx, a); err == nil {
		t.Fatal("devolvió con un documento sin revisar")
	}
	admin := a
	admin.Actor.Usuario = "admin"
	admin.Actor.Accion = "REASIGNAR_REVISION_INSCRIPCION"
	admin.Clave = "reasignar"
	if _, err = r.Reasignar(ctx, admin, casosdeuso.Reasignacion{Revisor: "rev2"}); err == nil {
		t.Fatal("reasignó sin motivo")
	}
	item, err := r.Reasignar(ctx, admin, casosdeuso.Reasignacion{Revisor: "rev2", Motivo: "Cobertura de turno"})
	if err != nil || item.Revisor != "rev2" {
		t.Fatalf("reasignación: %+v %v", item, err)
	}
	if _, err = docs.Archivo(ctx, a, p1, false, true); err == nil {
		t.Fatal("el revisor anterior conservó acceso")
	}
	if err = r.Registrar(ctx, a, casosdeuso.Revision{Documento: p2, Decision: casosdeuso.Conforme}); err == nil {
		t.Fatal("el revisor anterior guardó una decisión después de la reasignación")
	}
	a = otra
	if d := ver(); len(d.Revisiones) != 0 {
		t.Fatalf("el nuevo revisor debe revisar de nuevo: %+v", d.Revisiones)
	}
	a.Clave = "observa"
	if err = r.Registrar(ctx, a, casosdeuso.Revision{Documento: p1, Decision: casosdeuso.Observado, Causal: "ILEGIBLE", Explicacion: "Adjunte una versión legible"}); err != nil {
		t.Fatal(err)
	}
	ver()
	a.Clave = "conforme"
	if err = r.Registrar(ctx, a, casosdeuso.Revision{Documento: p2, Decision: casosdeuso.Conforme}); err != nil {
		t.Fatal(err)
	}
	var titular string
	if err = b.API.QueryRow(ctx, "SELECT usuario FROM expediente_inscripcion WHERE id=$1", a.Expediente).Scan(&titular); err != nil {
		t.Fatal(err)
	}
	postulante := inscripcionpg.Postulantes{Pool: b.API, Cifrador: cif}
	antes, err := postulante.Borrador(ctx, id, titular)
	if err != nil || len(antes.Observaciones) != 0 {
		t.Fatalf("se filtró una observación sin publicar: %v", err)
	}
	ver()
	a.Clave = "devolucion"
	if err = repo.Devolver(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err = repo.Devolver(ctx, a); err != nil {
		t.Fatalf("reintento de devolución: %v", err)
	}
	despues, err := postulante.Borrador(ctx, id, titular)
	if err != nil || len(despues.Observaciones) != 1 || despues.VentanaSubsanacion == nil {
		t.Fatalf("observaciones incompletas: %+v %v", despues, err)
	}
}

func prepararColaRevision(ctx context.Context, t *testing.T, b *testutil.BaseDePrueba, procesoID, huella string, contacto []byte) {
	t.Helper()
	ejecutar := func(q string, args ...any) {
		t.Helper()
		if _, err := b.Duenio.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	ejecutar(`INSERT INTO hito_cronograma(configuracion_version_id,hito,inicio,fin)
        SELECT configuracion_id,'REVISION_INSCRIPCIONES',NOW()-interval '1 hour',NOW()+interval '1 hour'
        FROM apertura_inscripcion WHERE proceso_id=$1`, procesoID)
	for i := range 10 {
		usuario := "titular" + strconv.Itoa(i)
		ejecutar("INSERT INTO identidad_postulante (usuario,tipo_documento,numero_documento) VALUES ($1,'DNI',$2)", usuario, strconv.Itoa(12345670+i))
		var id string
		err := b.Duenio.QueryRow(ctx, `INSERT INTO expediente_inscripcion(proceso_id,usuario,profesion,paso,contacto_cifrado,clave_guardado)
            VALUES($1,$2,(SELECT codigo FROM profesion ORDER BY codigo LIMIT 1),1,$3,'demo') RETURNING id`, procesoID, usuario, contacto).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		for _, tipo := range []string{"COLEGIATURA", "PPP"} {
			ejecutar(`WITH nuevo AS (
                INSERT INTO documento_inscripcion(id,expediente_id,tipo,sha256,bytes,clave_carga)
                VALUES(gen_random_uuid(),$1,$2,$3,10,$2) RETURNING id)
                INSERT INTO archivo_actual_inscripcion(expediente_id,documento_id,tipo) SELECT $1,id,$2 FROM nuevo`, id, tipo, huella)
		}
		ejecutar(`INSERT INTO cargo_inscripcion(expediente_id,emitido_en,colegio_id,ppp_id,autoria_version,datos_cifrados)
            SELECT $1,NOW(),c.documento_id,p.documento_id,'prueba',$2
            FROM archivo_actual_inscripcion c JOIN archivo_actual_inscripcion p ON p.expediente_id=c.expediente_id
            WHERE c.expediente_id=$1 AND c.tipo='COLEGIATURA' AND p.tipo='PPP'`, id, contacto)
	}
}
