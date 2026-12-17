package postgres_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"os"
	"strings"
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

type replicaDePrueba struct {
	inscripcionpg.Copia
	caida bool
}

func (r *replicaDePrueba) Leer(ctx context.Context, id string) ([]byte, error) {
	if r.caida {
		return nil, errors.New("caída simulada de la réplica")
	}
	return r.Copia.Leer(ctx, id)
}
func (r *replicaDePrueba) Poner(ctx context.Context, id string, b []byte) error {
	if r.caida {
		return errors.New("caída simulada de la réplica")
	}
	return r.Copia.Poner(ctx, id, b)
}

func TestPDFDosCopiasYCargoUnico(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)
	id, _ := prepararProceso(t, b)
	_, err := (inscripcionpg.Aperturas{Pool: b.API}).Abrir(ctx, id, 1, auditoria.Entrada{Usuario: "admin", Accion: "ABRIR_INSCRIPCION", ElementoTipo: "proceso", ElementoID: id})
	if err != nil {
		t.Fatal(err)
	}
	b.EjecutarSQL(t,
		"INSERT INTO identidad_postulante (usuario,tipo_documento,numero_documento) VALUES ('titular.prueba','DNI','12345678')",
		`INSERT INTO postulante_habilitado (carga_id,fila_origen,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion_codigo,nota,nacio_en_extranjero)
        SELECT carga_a_id,1,'DNI','12345678','Prueba','','Luz',(SELECT codigo FROM profesion ORDER BY codigo LIMIT 1),15,false FROM padron_version`)
	cif := testutil.Cifrador(t)
	repo := inscripcionpg.Postulantes{Pool: b.API, Cifrador: cif}
	postulantes := casosdeuso.Postulantes{Repo: repo}
	cancelado, cancelar := context.WithCancel(ctx)
	cancelar()
	if _, err := repo.MisProcesos(cancelado, "titular.prueba"); err == nil {
		t.Fatal("la consulta cancelada debe fallar")
	}
	if ps, e := repo.MisProcesos(ctx, "titular.prueba"); e != nil || len(ps) != 1 || ps[0].ID != id {
		t.Fatalf("proceso del titular: %v %v", ps, e)
	}
	if ps, e := repo.MisProcesos(ctx, "otro"); e != nil || len(ps) != 0 || ps == nil {
		t.Fatalf("lista de otro postulante: %v %v", ps, e)
	}
	perfil, err := postulantes.Perfil(ctx, id, "titular.prueba")
	if err != nil {
		t.Fatal(err)
	}
	datos := casosdeuso.Datos{Profesion: perfil.Profesiones[0], Correo: "luz@example.test", Paso: 2}
	exp, err := postulantes.Guardar(ctx, id, "titular.prueba", datos, 0, "borrador")
	if err != nil {
		t.Fatal(err)
	}
	primera, err := documental.NuevoAlmacenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	segunda, err := documental.NuevoAlmacenLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	principal, replica := &replicaDePrueba{Copia: primera}, &replicaDePrueba{Copia: segunda}
	var escaner antivirus.Escaner = &antivirus.Simulado{}
	real := os.Getenv("INSCRIPCION_PROBAR_FLUJO_REAL") == "1"
	if real {
		destino := func(nombre string) inscripcionpg.Copia {
			leer := func(k string) string { return os.Getenv("INSCRIPCION_" + nombre + "_" + k) }
			s, err := documental.NuevoAlmacenS3(documental.ConfigS3{Endpoint: leer("ENDPOINT"), Region: leer("REGION"), Bucket: leer("BUCKET"), AccessKeyID: leer("ACCESS_KEY_ID"), SecretAccessKey: leer("SECRET_ACCESS_KEY"), Prefijo: strings.Trim(leer("PREFIJO")+"/qa003", "/")})
			if err != nil {
				t.Fatal(err)
			}
			return s
		}
		principal.Copia, replica.Copia = destino("R2"), destino("B2")
		escaner = antivirus.ClamAV{Direccion: os.Getenv("CLAMAV_PRUEBA")}
	}
	firma, err := documental.NuevoFirmante(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	if err != nil {
		t.Fatal(err)
	}
	ejemplo, err := firma.Cargo("ejemplo", "proceso", "expediente", "PRUEBA", "abc", "def", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := documental.ValidarPDF(ctx, ejemplo); err != nil {
		t.Fatalf("el PDF sintético debe ser válido: %v", err)
	}
	servicio := casosdeuso.Documentos{
		Repo:    inscripcionpg.Documentos{Pool: b.API, Cifrador: cif, Principal: principal, Replica: replica, Firma: firma, SimularVerificacion: true},
		Escaner: escaner, ValidarPDF: documental.ValidarPDF,
	}
	a := casosdeuso.AccionExpediente{Proceso: id, Expediente: exp.ID, Version: exp.Version, Clave: "colegiatura",
		Actor: auditoria.Entrada{Usuario: "titular.prueba", Rol: "postulante", Accion: "ADJUNTAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	if _, _, err := servicio.Adjuntar(ctx, a, casosdeuso.Colegiatura, bytes.NewBufferString("%PDF-sin-estructura")); err == nil {
		t.Fatal("aceptó un archivo malformado")
	}
	if real {
		fin := bytes.LastIndex(ejemplo, []byte("startxref"))
		if fin < 0 {
			t.Fatal("sin startxref")
		}
		ejemplo = bytes.Join([][]byte{ejemplo[:fin], bytes.Repeat([]byte(" "), casosdeuso.MaximoPDFDemo-len(ejemplo)), ejemplo[fin:]}, nil)
		if _, _, err := servicio.Adjuntar(ctx, a, casosdeuso.Colegiatura, bytes.NewReader(append(ejemplo, ' '))); err == nil {
			t.Fatal("aceptó más de 1 MB")
		}
	}
	replica.caida = true
	_, _, err = servicio.Adjuntar(ctx, a, casosdeuso.Colegiatura, bytes.NewReader(ejemplo))
	if !errors.Is(err, casosdeuso.ErrCustodia) {
		t.Fatalf("esperaba error de réplica al cargar: %v", err)
	}
	replica.caida = false
	p1, v1, err := servicio.Adjuntar(ctx, a, casosdeuso.Colegiatura, bytes.NewReader(ejemplo))
	if err != nil {
		t.Fatal(err)
	}
	cifrado, err := principal.Leer(ctx, p1.ID)
	if err != nil || bytes.Contains(cifrado, []byte("%PDF-")) {
		t.Fatalf("PDF sin cifrar o ausente: %v", err)
	}
	a.Version, a.Clave = v1, "ppp"
	p2, v2, err := servicio.Adjuntar(ctx, a, casosdeuso.PPP, bytes.NewReader(ejemplo))
	if err != nil {
		t.Fatal(err)
	}
	a.Version, a.Clave, a.Actor.Accion = v2, "confirmar", "CONFIRMAR_INSCRIPCION"
	confirmar := casosdeuso.Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{p1.ID, p2.ID}}
	replica.caida = true
	if _, _, err := servicio.Confirmar(ctx, a, confirmar); !errors.Is(err, casosdeuso.ErrCustodia) {
		t.Fatalf("emitió sin las dos copias o devolvió otro error: %v", err)
	}
	var n int
	if err := b.Duenio.QueryRow(ctx, "SELECT count(*) FROM cargo_inscripcion").Scan(&n); err != nil || n != 0 {
		t.Fatalf("cargo persistido prematuramente: %d %v", n, err)
	}
	replica.caida = false
	b.EjecutarSQL(t, "INSERT INTO respuesta_simulada_inscripcion(usuario,fuente,resultado) VALUES ('titular.prueba','impedimentos','IMPEDIMENTO')")
	if _, _, err := servicio.Confirmar(ctx, a, confirmar); err == nil {
		t.Fatal("emitió cargo con impedimento confirmado")
	} else if rechazo, ok := proceso.ComoRechazo(err); !ok || rechazo.Codigo != "IMPEDIMENTO_CONFIRMADO" {
		t.Fatalf("rechazo inesperado: %v", err)
	}
	b.EjecutarSQL(t, "DELETE FROM respuesta_simulada_inscripcion WHERE usuario='titular.prueba'")
	type resultado struct {
		cargo casosdeuso.Recepcion
		err   error
	}
	resultados := make(chan resultado, 2)
	for range 2 {
		go func() {
			r, _, err := servicio.Confirmar(ctx, a, confirmar)
			resultados <- resultado{r, err}
		}()
	}
	primero, segundo := <-resultados, <-resultados
	r, repetido := primero.cargo, segundo.cargo
	if primero.err != nil || segundo.err != nil || r.ID == "" ||
		repetido.ID != r.ID || !repetido.Instante.Equal(r.Instante) {
		t.Fatalf("los reintentos deben producir un único cargo: %+v %+v", primero, segundo)
	}
	aplicado, err := postulantes.Borrador(ctx, id, a.Actor.Usuario)
	if err != nil || aplicado.Recepcion == nil || len(aplicado.Archivos) != 2 {
		t.Fatalf("expediente incompleto: %+v %v", aplicado, err)
	}
	if _, err := postulantes.Guardar(ctx, id, a.Actor.Usuario, datos, aplicado.Version, "editar"); err == nil {
		t.Fatal("se modificó el expediente confirmado")
	}
	pdf, err := servicio.Repo.Cargo(ctx, a, r.ID)
	if err != nil || documental.ValidarPDF(ctx, pdf) != nil {
		t.Fatalf("cargo ilegible: %v", err)
	}
	for nombre, caida := range map[string]*replicaDePrueba{"principal": principal, "replica": replica} {
		caida.caida = true
		inicio := time.Now()
		dato, err := servicio.Repo.(inscripcionpg.Documentos).Archivo(ctx, a, p1.ID, true, false)
		caida.caida = false
		if err != nil || !bytes.Equal(dato, ejemplo) {
			t.Fatalf("lectura sin %s: %v", nombre, err)
		}
		t.Logf("lectura sin %s en %s, %d bytes, objetos %s y %s", nombre, time.Since(inicio), len(dato), p1.ID, p2.ID)
	}
	probarSubsanacionYCierre(t, b, servicio, repo, a, r, ejemplo)
	a.Actor.Usuario = "otra.prueba"
	if _, err := servicio.Repo.Cargo(ctx, a, r.ID); err == nil {
		t.Fatal("una cuenta ajena descargó el cargo")
	}
}
