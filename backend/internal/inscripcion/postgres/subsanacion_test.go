package postgres_test

import (
	"bytes"
	"context"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/inscripcion/casosdeuso"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/tests/testutil"
)

func probarSubsanacionYCierre(t *testing.T, b *testutil.BaseDePrueba, servicio casosdeuso.Documentos, post inscripcionpg.Postulantes, a casosdeuso.AccionExpediente, original casosdeuso.Recepcion, pdf []byte) {
	t.Helper()
	ctx := context.Background()
	comprobar := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	b.EjecutarSQL(t, "INSERT INTO revisor_inscripcion(usuario) VALUES ('rev1')",
		`INSERT INTO hito_cronograma(configuracion_version_id,hito,inicio,fin)
 SELECT configuracion_id,'REVISION_INSCRIPCIONES',NOW()-interval '1 hour',NOW()+interval '1 hour' FROM apertura_inscripcion`)
	comprobar((inscripcionpg.Reparto{Pool: b.API}).AtenderPendientes(ctx))
	repo := inscripcionpg.Revisores{Pool: b.API}
	revisor := a
	revisor.Actor.Usuario = "rev1"
	leer := func() casosdeuso.DetalleRevision {
		d, err := repo.Detalle(ctx, revisor)
		comprobar(err)
		a.Version = d.Version
		revisor.Version = d.Version
		return d
	}
	for _, f := range leer().Archivos {
		revisor.Clave = "obs-" + f.Tipo
		comprobar(repo.RegistrarRevision(ctx, revisor, casosdeuso.Revision{Documento: f.ID, Decision: "OBSERVADO", Causal: "ILEGIBLE", Explicacion: "Adjunte un PDF legible"}))
		leer()
	}
	comprobar(repo.Devolver(ctx, revisor))
	leer()
	a.Clave = "reemplazo-1"
	if _, _, err := servicio.Adjuntar(ctx, a, "PPP", bytes.NewReader(pdf)); err == nil {
		t.Fatal("admitió un reemplazo anticipado")
	}
	b.EjecutarSQL(t, "UPDATE hito_cronograma SET inicio=NOW()-interval '1 hour' WHERE hito='SUBSANACION_OBSERVACIONES'")
	uno, v, err := servicio.Adjuntar(ctx, a, "PPP", bytes.NewReader(pdf))
	comprobar(err)
	a.Version = v
	if _, _, err = servicio.Repo.Subsanar(ctx, a, []string{uno.ID}); err == nil {
		t.Fatal("aceptó envío incompleto")
	}
	parcial, err := post.Borrador(ctx, a.Proceso, a.Actor.Usuario)
	comprobar(err)
	if !parcial.PuedeSubsanar || len(parcial.Reemplazos) != 1 || parcial.Constancia != nil {
		t.Fatal("no conservó el avance parcial")
	}
	a.Clave = "reemplazo-2"
	dos, v, err := servicio.Adjuntar(ctx, a, "COLEGIATURA", bytes.NewReader(pdf))
	comprobar(err)
	a.Version = v
	a.Clave = "confirmar-reemplazos"
	b.EjecutarSQL(t, "UPDATE hito_cronograma SET fin=now() WHERE hito='SUBSANACION_OBSERVACIONES'")
	if _, _, err = servicio.Repo.Subsanar(ctx, a, []string{uno.ID, dos.ID}); err == nil {
		t.Fatal("aceptó envío vencido")
	}
	b.EjecutarSQL(t, "UPDATE hito_cronograma SET fin=now()+interval '1 hour' WHERE hito='SUBSANACION_OBSERVACIONES'")
	recibo, _, err := servicio.Repo.Subsanar(ctx, a, []string{uno.ID, dos.ID})
	comprobar(err)
	segundo, _, err := servicio.Repo.Subsanar(ctx, a, []string{dos.ID, uno.ID})
	comprobar(err)
	if segundo.ID != recibo.ID || recibo.ID == original.ID {
		t.Fatal("constancia duplicada o igual al cargo")
	}
	constancia, err := servicio.Repo.Cargo(ctx, a, recibo.ID)
	comprobar(err)
	if !bytes.Contains(constancia, []byte("Constancia de subsanacion")) {
		t.Fatal("constancia incorrecta")
	}
	completado, err := post.Borrador(ctx, a.Proceso, a.Actor.Usuario)
	comprobar(err)
	if completado.Constancia == nil || completado.Recepcion.ID != original.ID || completado.PuedeSubsanar {
		t.Fatal("recepciones inconsistentes")
	}
	d := leer()
	if d.Estado != "SUBSANADO" || len(d.Revisiones) != 0 {
		t.Fatal("heredó decisiones previas")
	}
	b.EjecutarSQL(t, "UPDATE hito_cronograma SET fin=NOW()-interval '1 minute' WHERE hito IN ('INSCRIPCION','SUBSANACION_OBSERVACIONES')")
	admin := casosdeuso.AccionExpediente{Proceso: a.Proceso, Version: 2, Actor: auditoria.Entrada{Usuario: "admin", Accion: "CERRAR_REVISION", ElementoTipo: "proceso", ElementoID: a.Proceso}}
	resumen, err := repo.Resumen(ctx, a.Proceso)
	comprobar(err)
	if resumen.VerificacionesPendientes != 1 || resumen.Inscritos != 1 || !resumen.InscripcionTerminada {
		t.Fatalf("resumen incorrecto: %+v", resumen)
	}
	if _, err = repo.Cerrar(ctx, admin); err == nil {
		t.Fatal("cerró con pendientes")
	}
	for _, f := range d.Archivos {
		revisor.Clave = "final-" + f.Tipo
		comprobar(repo.RegistrarRevision(ctx, revisor, casosdeuso.Revision{Documento: f.ID, Decision: "CONFORME"}))
		leer()
	}
	b.EjecutarSQL(t, "UPDATE verificacion_inscripcion SET estado='FAVORABLE',resuelta_en=NOW()")
	revisor.Clave = "dictamen"
	comprobar(repo.Dictaminar(ctx, revisor, casosdeuso.Decision{Resultado: "APTO", PPP: "16.2500"}))
	comprobar(post.SimularAvisos(ctx))
	comprobar(post.SimularAvisos(ctx))
	var enviados int
	comprobar(b.API.QueryRow(ctx, "SELECT count(*) FROM aviso_inscripcion WHERE enviado_en IS NOT NULL AND intentos=1").Scan(&enviados))
	if enviados != 4 {
		t.Fatalf("avisos registrados: %d", enviados)
	}
	cierre, err := repo.Cerrar(ctx, admin)
	comprobar(err)
	repetido, err := repo.Cerrar(ctx, admin)
	comprobar(err)
	if repetido != cierre || cierre.Aptos != 1 || cierre.Inscritos != 1 {
		t.Fatalf("cierre inconsistente: %+v", cierre)
	}
	entrega, err := repo.EntregaParaMerito(ctx, a.Proceso, cierre.Version)
	comprobar(err)
	if !bytes.Contains(entrega.Registros, []byte("16.2500")) || bytes.Contains(entrega.Registros, []byte("@")) {
		t.Fatal("entrega incorrecta")
	}
}
