package postgres_test

import (
	"context"
	"strings"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/inscripcion/casosdeuso"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

func TestDictamenRespetaVerificacionesYVersion(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)
	id, _ := prepararProceso(t, b)
	if _, err := (inscripcionpg.Aperturas{Pool: b.API}).Abrir(ctx, id, 1, auditoria.Entrada{
		Usuario: "admin", Accion: "ABRIR_INSCRIPCION", ElementoTipo: "proceso", ElementoID: id,
	}); err != nil {
		t.Fatal(err)
	}
	cif := testutil.Cifrador(t)
	prepararColaRevision(ctx, t, b, id, strings.Repeat("0", 64), cif.Cifrar([]byte("{}")))
	b.EjecutarSQL(t,
		"INSERT INTO revisor_inscripcion(usuario) VALUES ('rev1'),('rev2')",
		`INSERT INTO verificacion_inscripcion (expediente_id,fuente)
		 SELECT id, fuente FROM expediente_inscripcion
		 CROSS JOIN unnest(ARRAY['identidad','título','colegiatura','antecedentes','impedimentos']) AS fuente
		 WHERE usuario IN ('titular0','titular1')`)
	if err := (inscripcionpg.Reparto{Pool: b.API}).AtenderPendientes(ctx); err != nil {
		t.Fatal(err)
	}
	repo := inscripcionpg.Revisores{Pool: b.API}
	revision := casosdeuso.Revisores{Repo: repo}
	accion := func(titular string) casosdeuso.AccionExpediente {
		t.Helper()
		a := casosdeuso.AccionExpediente{Proceso: id, Clave: "dictamen"}
		err := b.API.QueryRow(ctx, `SELECT e.id,e.version,a.revisor FROM expediente_inscripcion e
		 JOIN asignacion_inscripcion a ON a.expediente_id=e.id WHERE e.usuario=$1`, titular).
			Scan(&a.Expediente, &a.Version, &a.Actor.Usuario)
		if err != nil {
			t.Fatal(err)
		}
		a.Actor.Accion, a.Actor.ElementoTipo, a.Actor.ElementoID = "DICTAMINAR_INSCRIPCION", "expediente", a.Expediente
		return a
	}
	exigirCodigo := func(err error, codigo string) {
		t.Helper()
		if rechazo, ok := proceso.ComoRechazo(err); !ok || rechazo.Codigo != codigo {
			t.Fatalf("esperaba %s: %v", codigo, err)
		}
	}
	a := accion("titular0")
	apto := casosdeuso.Decision{Resultado: "APTO", PPP: "15.5000"}
	noApto := casosdeuso.Decision{Resultado: "NO_APTO", Causal: "IMPEDIMENTO_CONFIRMADO", Fundamento: "Respuesta del simulador"}
	exigirCodigo(revision.Dictaminar(ctx, a, apto), "VERIFICACIONES_PENDIENTES")
	exigirCodigo(revision.Dictaminar(ctx, a, noApto), "IMPEDIMENTO_NO_CONFIRMADO")
	b.EjecutarSQL(t,
		`INSERT INTO respuesta_simulada_inscripcion(usuario,fuente,resultado)
		 SELECT 'titular0',fuente,'FAVORABLE' FROM unnest(ARRAY['identidad','título','colegiatura','antecedentes','impedimentos']) AS fuente`,
		"INSERT INTO respuesta_simulada_inscripcion(usuario,fuente,resultado) VALUES ('titular1','impedimentos','IMPEDIMENTO')")
	if err := (inscripcionpg.VerificacionesSimuladas{Pool: b.API}).Atender(ctx); err != nil {
		t.Fatal(err)
	}
	if err := revision.Dictaminar(ctx, a, apto); err == nil {
		t.Fatal("aceptó un dictamen con versión desactualizada")
	}
	a = accion("titular0")
	exigirCodigo(revision.Dictaminar(ctx, a, apto), "REVISION_INCOMPLETA")
	d, err := repo.Detalle(ctx, a)
	if err != nil || len(d.Archivos) != 2 || len(d.Pendientes) != 0 {
		t.Fatalf("detalle inesperado: %+v %v", d, err)
	}
	for _, archivo := range d.Archivos {
		editar := accion("titular0")
		editar.Clave = archivo.Tipo
		if err := revision.Registrar(ctx, editar, casosdeuso.Revision{Documento: archivo.ID, Decision: casosdeuso.Conforme}); err != nil {
			t.Fatal(err)
		}
	}
	a = accion("titular0")
	for range 2 {
		if err := revision.Dictaminar(ctx, a, apto); err != nil {
			t.Fatal(err)
		}
	}
	leer, err := (inscripcionpg.Postulantes{Pool: b.API, Cifrador: cif}).Borrador(ctx, id, "titular0")
	if err != nil || leer.Dictamen != apto || len(leer.Pendientes) != 0 {
		t.Fatalf("dictamen del titular: %+v %v", leer.Dictamen, err)
	}
	a = accion("titular0")
	a.Clave = "editar-definitivo"
	exigirCodigo(revision.Registrar(ctx, a, casosdeuso.Revision{Documento: d.Archivos[0].ID, Decision: casosdeuso.Conforme}), "DICTAMEN_DEFINITIVO")
	otro := accion("titular1")
	exigirCodigo(revision.Dictaminar(ctx, otro, apto), "VERIFICACIONES_PENDIENTES")
	if err := revision.Dictaminar(ctx, otro, noApto); err != nil {
		t.Fatal(err)
	}
	bandeja, err := repo.Bandeja(ctx, id, "admin", true, "NO_APTO", "")
	if err != nil || len(bandeja.Items) != 1 || bandeja.Items[0].Expediente != otro.Expediente {
		t.Fatalf("filtro de la bandeja: %+v %v", bandeja, err)
	}
}
