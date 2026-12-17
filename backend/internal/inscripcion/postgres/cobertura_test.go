package postgres_test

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
	"serums/backend/tests/testutil"
)

func TestCoberturaBordesRevisionReasignacionYCierre(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)
	pid, _ := prepararProceso(t, b)
	rev := inscripcionpg.Revisores{Pool: b.API}

	// Bordes con UUIDs inválidos o proceso aún no abierto.
	if _, err := rev.Resumen(ctx, "malo"); err == nil {
		t.Fatal("debió rechazar UUID inválido en Resumen")
	}
	if _, err := rev.Resumen(ctx, pid); err == nil {
		t.Fatal("debió rechazar Resumen antes de apertura")
	}
	if _, err := rev.Cerrar(ctx, casosdeuso.AccionExpediente{Proceso: "malo"}); err == nil {
		t.Fatal("debió rechazar UUID inválido en Cerrar")
	}
	if _, err := rev.EntregaParaMerito(ctx, pid, 1); err == nil {
		t.Fatal("debió rechazar EntregaParaMerito inexistente")
	}
	if _, err := rev.Bandeja(ctx, "malo", "rev1", false, "", ""); err == nil {
		t.Fatal("debió rechazar UUID inválido en Bandeja")
	}
	if _, err := rev.Bandeja(ctx, pid, "rev1", false, "DESCONOCIDO", ""); err == nil {
		t.Fatal("debió rechazar estado inválido en Bandeja")
	}
	if _, err := rev.Bandeja(ctx, pid, "rev1", false, "", "cursor-malo"); err == nil {
		t.Fatal("debió rechazar cursor inválido en Bandeja")
	}
	if _, err := rev.Reasignar(ctx, casosdeuso.AccionExpediente{Proceso: pid, Expediente: "malo"}, casosdeuso.Reasignacion{}); err == nil {
		t.Fatal("debió rechazar UUID inválido en Reasignar")
	}

	// Abrir proceso y crear un expediente confirmado.
	if _, err := (inscripcionpg.Aperturas{Pool: b.API}).Abrir(ctx, pid, 1, auditoria.Entrada{
		Usuario: "admin1", Accion: casosdeuso.AccionAbrir, ElementoTipo: "proceso", ElementoID: pid,
	}); err != nil {
		t.Fatal(err)
	}
	b.EjecutarSQL(t,
		`INSERT INTO identidad_postulante (usuario, tipo_documento, numero_documento) VALUES ('post.cov', 'DNI', '80112233')`,
		`INSERT INTO revisor_inscripcion (usuario, habilitado) VALUES ('rev.a', true), ('rev.b', true), ('rev.off', false)`,
		`INSERT INTO postulante_habilitado (carga_id, fila_origen, tipo_documento, numero_documento, apellido_paterno, apellido_materno, nombres, profesion_codigo, nota, nacio_en_extranjero)
		 SELECT carga_a_id, 1, 'DNI', '80112233', 'Perez', 'Lima', 'Sol', (SELECT codigo FROM profesion ORDER BY codigo LIMIT 1), 15.0, false FROM padron_version WHERE proceso_id='`+pid+`'`,
	)
	cif := testutil.Cifrador(t)
	post := casosdeuso.Postulantes{Repo: inscripcionpg.Postulantes{Pool: b.API, Cifrador: cif}}
	perfil, err := post.Perfil(ctx, pid, "post.cov")
	if err != nil {
		t.Fatal(err)
	}
	exp, err := post.Guardar(ctx, pid, "post.cov", casosdeuso.Datos{Profesion: perfil.Profesiones[0], Correo: "sol@example.test", Paso: 2}, 0, "k-cov-1")
	if err != nil {
		t.Fatal(err)
	}

	loc1, _ := documental.NuevoAlmacenLocal(t.TempDir())
	loc2, _ := documental.NuevoAlmacenLocal(t.TempDir())
	p1 := &replicaDePrueba{AlmacenLocal: loc1}
	p2 := &replicaDePrueba{AlmacenLocal: loc2}
	firma, _ := documental.NuevoFirmante(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	pdf, _ := firma.Cargo("m", pid, exp.ID, perfil.Profesiones[0], "a", "b", time.Now().UTC())
	docsRepo := inscripcionpg.Documentos{Pool: b.API, Cifrador: cif, Principal: p1, Replica: p2, Firma: firma, SimularVerificacion: true}
	docs := casosdeuso.Documentos{Repo: docsRepo, Escaner: &antivirus.Simulado{}, ValidarPDF: documental.ValidarPDF}

	act := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: exp.Version, Clave: "d1",
		Actor: auditoria.Entrada{Usuario: "post.cov", Rol: "postulante", Accion: "ADJUNTAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	d1, v1, err := docs.Adjuntar(ctx, act, casosdeuso.Colegiatura, bytes.NewReader(pdf))
	if err != nil {
		t.Fatal(err)
	}
	act.Version, act.Clave = v1, "d2"
	d2, v2, err := docs.Adjuntar(ctx, act, casosdeuso.PPP, bytes.NewReader(pdf))
	if err != nil {
		t.Fatal(err)
	}
	act.Version, act.Clave, act.Actor.Accion = v2, "conf", "CONFIRMAR_INSCRIPCION"
	cargo, v3, err := docs.Confirmar(ctx, act, casosdeuso.Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{d1.ID, d2.ID}})
	if err != nil {
		t.Fatal(err)
	}

	// Leer archivo y cargo; también con principal caído leyendo desde réplica.
	p1.caida = true
	if _, err := docsRepo.Archivo(ctx, act, d1.ID, true, false); err != nil {
		t.Fatalf("debió leer archivo desde réplica cuando cae principal: %v", err)
	}
	if _, err := docsRepo.Cargo(ctx, act, cargo.ID); err != nil {
		t.Fatalf("debió leer cargo: %v", err)
	}
	if _, err := docsRepo.Cargo(ctx, act, "malo"); err == nil {
		t.Fatal("debió rechazar recepcionId inválido")
	}
	if _, err := docsRepo.Archivo(ctx, act, "malo", true, false); err == nil {
		t.Fatal("debió rechazar documentoId inválido")
	}
	p1.caida = false

	// Cierre bloqueado mientras inscripción sigue abierta y con versión obsoleta.
	if _, err := rev.Cerrar(ctx, casosdeuso.AccionExpediente{Proceso: pid, Version: 1, Clave: "c-obs", Actor: auditoria.Entrada{Usuario: "admin1"}}); err == nil {
		t.Fatal("debió rechazar versión obsoleta en Cerrar")
	}
	if _, err := rev.Cerrar(ctx, casosdeuso.AccionExpediente{Proceso: pid, Version: 2, Clave: "c-ab", Actor: auditoria.Entrada{Usuario: "admin1"}}); err == nil {
		t.Fatal("debió rechazar cierre antes de fin de inscripción")
	}

	// Reparto automático, bandeja con cursor válido y bordes de Reasignar.
	if err := (inscripcionpg.Reparto{Pool: b.API}).AtenderPendientes(ctx); err != nil {
		t.Fatal(err)
	}
	band, err := rev.Bandeja(ctx, pid, "admin1", true, "INSCRITO", "")
	if err != nil || len(band.Items) != 1 {
		t.Fatalf("bandeja admin: %+v %v", band, err)
	}
	cursorValido := band.Items[0].Recibido.UTC().Format(time.RFC3339Nano) + "|" + band.Items[0].Expediente
	if band2, err := rev.Bandeja(ctx, pid, "admin1", true, "", cursorValido); err != nil || len(band2.Items) != 0 {
		t.Fatalf("bandeja con cursor: %+v %v", band2, err)
	}
	if _, err := rev.Bandeja(ctx, pid, band.Items[0].Revisor, false, "", ""); err != nil {
		t.Fatal(err)
	}

	// Reasignar: revisor deshabilitado, versión obsoleta, reasignación válida, idempotencia y conflicto.
	actRea := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: v3, Clave: "rea-1",
		Actor: auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional", Accion: "REASIGNAR_REVISION_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	if _, err := rev.Reasignar(ctx, actRea, casosdeuso.Reasignacion{Revisor: "rev.off", Motivo: "m"}); err == nil {
		t.Fatal("debió rechazar revisor no habilitado")
	}
	otro := "rev.b"
	if band.Items[0].Revisor == "rev.b" {
		otro = "rev.a"
	}
	actRea.Version = v3 - 1
	if _, err := rev.Reasignar(ctx, actRea, casosdeuso.Reasignacion{Revisor: otro, Motivo: "m"}); err == nil {
		t.Fatal("debió rechazar versión obsoleta en Reasignar")
	}
	actRea.Version = v3
	if _, err := rev.Reasignar(ctx, actRea, casosdeuso.Reasignacion{Revisor: otro, Motivo: "balanceo"}); err != nil {
		t.Fatalf("reasignación válida falló: %v", err)
	}
	// Repetir con misma clave e iguales datos → idempotente; con distinto motivo → conflicto.
	if _, err := rev.Reasignar(ctx, actRea, casosdeuso.Reasignacion{Revisor: otro, Motivo: "balanceo"}); err != nil {
		t.Fatalf("idempotencia reasignación falló: %v", err)
	}
	if _, err := rev.Reasignar(ctx, actRea, casosdeuso.Reasignacion{Revisor: otro, Motivo: "otro motivo"}); err == nil {
		t.Fatal("debió rechazar conflicto de idempotencia en Reasignar")
	}
}

func TestInscripcionPostgresPropagaFallas(t *testing.T) {
	ctx := context.Background()
	b := testutil.Postgres(t)
	pool, f := b.PoolConFallas(t)
	pid, _ := prepararProceso(t, b)
	cif := testutil.Cifrador(t)

	aperturas := inscripcionpg.Aperturas{Pool: pool}
	postulantes := inscripcionpg.Postulantes{Pool: pool, Cifrador: cif}
	revisores := inscripcionpg.Revisores{Pool: pool}
	reparto := inscripcionpg.Reparto{Pool: pool}

	// Fallas en apertura
	entradaAp := auditoria.Entrada{Usuario: "admin1", Accion: casosdeuso.AccionAbrir, ElementoTipo: "proceso", ElementoID: pid}
	testutil.RecorrerFallas(t, f, func() error { _, err := aperturas.FechaApertura(ctx, pid); return err }, nil)
	testutil.RecorrerFallas(t, f, func() error { _, err := aperturas.Abrir(ctx, pid, 1, entradaAp); return err }, nil)

	// Preparar postulante y revisores
	b.EjecutarSQL(t,
		`INSERT INTO identidad_postulante (usuario, tipo_documento, numero_documento) VALUES ('post.f', 'DNI', '80998877')`,
		`INSERT INTO revisor_inscripcion (usuario, habilitado) VALUES ('rev.f1', true), ('rev.f2', true)`,
		`INSERT INTO postulante_habilitado (carga_id, fila_origen, tipo_documento, numero_documento, apellido_paterno, apellido_materno, nombres, profesion_codigo, nota, nacio_en_extranjero)
		 SELECT carga_a_id, 1, 'DNI', '80998877', 'Falla', 'Test', 'Eva', (SELECT codigo FROM profesion ORDER BY codigo LIMIT 1), 16.0, false FROM padron_version WHERE proceso_id='`+pid+`'`,
	)

	var prof string
	testutil.RecorrerFallas(t, f, func() error {
		p, err := postulantes.Perfil(ctx, pid, "post.f")
		if err == nil && len(p.Profesiones) > 0 {
			prof = p.Profesiones[0]
		}
		return err
	}, nil)
	var exp casosdeuso.Borrador
	testutil.RecorrerFallas(t, f, func() error {
		var err error
		exp, err = postulantes.Guardar(ctx, pid, "post.f", casosdeuso.Datos{Profesion: prof, Correo: "eva@example.test", Paso: 2}, 0, "kf-1")
		return err
	}, nil)
	testutil.RecorrerFallas(t, f, func() error { _, err := postulantes.Borrador(ctx, pid, "post.f"); return err }, nil)

	loc1, _ := documental.NuevoAlmacenLocal(t.TempDir())
	loc2, _ := documental.NuevoAlmacenLocal(t.TempDir())
	firma, _ := documental.NuevoFirmante(base64.StdEncoding.EncodeToString(make([]byte, 32)))
	pdf, _ := firma.Cargo("m", pid, exp.ID, prof, "a", "b", time.Now().UTC())
	docs := inscripcionpg.Documentos{Pool: pool, Cifrador: cif, Principal: loc1, Replica: loc2, Firma: firma, SimularVerificacion: true}

	act := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: exp.Version, Clave: "df-1",
		Actor: auditoria.Entrada{Usuario: "post.f", Rol: "postulante", Accion: "ADJUNTAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	var d1, d2 casosdeuso.Archivo
	var v1, v2, v3 int
	testutil.RecorrerFallas(t, f, func() error {
		var err error
		d1, v1, err = docs.GuardarArchivo(ctx, act, casosdeuso.Colegiatura, pdf)
		return err
	}, nil)
	act.Version, act.Clave = v1, "df-2"
	testutil.RecorrerFallas(t, f, func() error {
		var err error
		d2, v2, err = docs.GuardarArchivo(ctx, act, casosdeuso.PPP, pdf)
		return err
	}, nil)
	act.Version, act.Clave, act.Actor.Accion = v2, "cf-1", "CONFIRMAR_INSCRIPCION"
	var cargo casosdeuso.Recepcion
	testutil.RecorrerFallas(t, f, func() error {
		var err error
		cargo, v3, err = docs.Confirmar(ctx, act, casosdeuso.Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{d1.ID, d2.ID}})
		return err
	}, nil)
	testutil.RecorrerFallas(t, f, func() error { _, err := docs.Archivo(ctx, act, d1.ID, true, false); return err }, nil)
	testutil.RecorrerFallas(t, f, func() error { _, err := docs.Cargo(ctx, act, cargo.ID); return err }, nil)

	// Reparto, verificaciones (con respuesta simulada INDISPONIBLE y FAVORABLE), revisión, reasignación, dictamen, resumen y cierre
	testutil.RecorrerFallas(t, f, func() error { return reparto.AtenderPendientes(ctx) }, nil)
	b.EjecutarSQL(t,
		`INSERT INTO respuesta_simulada_inscripcion (usuario, fuente, resultado)
		 VALUES ('post.f', 'identidad', 'FAVORABLE'), ('post.f', 'título', 'INDISPONIBLE')`,
	)
	testutil.RecorrerFallas(t, f, func() error {
		return (inscripcionpg.VerificacionesSimuladas{Pool: pool}).Atender(ctx)
	}, nil)
	v3++
	var band casosdeuso.Bandeja
	testutil.RecorrerFallas(t, f, func() error {
		var err error
		band, err = revisores.Bandeja(ctx, pid, "admin1", true, "", "")
		return err
	}, nil)
	revAsignado := band.Items[0].Revisor
	testutil.RecorrerFallas(t, f, func() error { _, err := revisores.MisProcesos(ctx, revAsignado); return err }, nil)

	otro := "rev.f2"
	if revAsignado == "rev.f2" {
		otro = "rev.f1"
	}
	actRea := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: v3, Clave: "rea-f1",
		Actor: auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional", Accion: "REASIGNAR_REVISION_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	testutil.RecorrerFallas(t, f, func() error {
		_, err := revisores.Reasignar(ctx, actRea, casosdeuso.Reasignacion{Revisor: otro, Motivo: "fallas"})
		return err
	}, nil)

	b.EjecutarSQL(t, `INSERT INTO hito_cronograma (configuracion_version_id, hito, inicio, fin)
		SELECT configuracion_id, 'REVISION_INSCRIPCIONES', NOW() - interval '1 hour', NOW() + interval '1 hour'
		FROM apertura_inscripcion WHERE proceso_id = '`+pid+`'`)
	actRev := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: v3 + 1, Clave: "rev-f1",
		Actor: auditoria.Entrada{Usuario: otro, Rol: "revisor", Accion: "REVISAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	testutil.RecorrerFallas(t, f, func() error { _, err := revisores.Detalle(ctx, actRev); return err }, nil)
	testutil.RecorrerFallas(t, f, func() error {
		return revisores.RegistrarRevision(ctx, actRev, casosdeuso.Revision{Documento: d1.ID, Decision: casosdeuso.Observado, Causal: "ILEGIBLE", Explicacion: "borroso"})
	}, nil)
	actRev.Version, actRev.Clave = v3+2, "rev-f2"
	testutil.RecorrerFallas(t, f, func() error {
		return revisores.RegistrarRevision(ctx, actRev, casosdeuso.Revision{Documento: d2.ID, Decision: casosdeuso.Conforme})
	}, nil)
	actDev := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: v3 + 3, Clave: "dev-f1",
		Actor: auditoria.Entrada{Usuario: otro, Rol: "revisor", Accion: "DEVOLVER_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	testutil.RecorrerFallas(t, f, func() error { return revisores.Devolver(ctx, actDev) }, nil)

	b.EjecutarSQL(t, `UPDATE hito_cronograma SET inicio = NOW() - interval '1 hour', fin = NOW() + interval '1 hour' WHERE hito = 'SUBSANACION_OBSERVACIONES'`)
	actSub := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: v3 + 4, Clave: "sub-pdf",
		Actor: auditoria.Entrada{Usuario: "post.f", Rol: "postulante", Accion: "ADJUNTAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	var d1Nuevo casosdeuso.Archivo
	var vSub int
	testutil.RecorrerFallas(t, f, func() error {
		var err error
		d1Nuevo, vSub, err = docs.GuardarArchivo(ctx, actSub, casosdeuso.Colegiatura, pdf)
		return err
	}, nil)
	actSub.Version, actSub.Clave, actSub.Actor.Accion = vSub, "sub-conf", "SUBSANAR_INSCRIPCION"
	var vSub2 int
	testutil.RecorrerFallas(t, f, func() error {
		var err error
		_, vSub2, err = docs.Subsanar(ctx, actSub, []string{d1Nuevo.ID})
		return err
	}, nil)

	b.EjecutarSQL(t, `UPDATE hito_cronograma SET fin = NOW() - interval '1 minute' WHERE hito = 'SUBSANACION_OBSERVACIONES'`)
	actRev2 := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: vSub2, Clave: "rev-f3",
		Actor: auditoria.Entrada{Usuario: otro, Rol: "revisor", Accion: "REVISAR_PDF_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	testutil.RecorrerFallas(t, f, func() error {
		return revisores.RegistrarRevision(ctx, actRev2, casosdeuso.Revision{Documento: d1Nuevo.ID, Decision: casosdeuso.Conforme})
	}, nil)

	b.EjecutarSQL(t, `UPDATE verificacion_inscripcion SET estado = 'FAVORABLE', resuelta_en = NOW() WHERE expediente_id = '`+exp.ID+`'`)
	actDic := casosdeuso.AccionExpediente{Proceso: pid, Expediente: exp.ID, Version: vSub2 + 1, Clave: "dic-f1",
		Actor: auditoria.Entrada{Usuario: otro, Rol: "revisor", Accion: "DICTAMINAR_INSCRIPCION", ElementoTipo: "expediente", ElementoID: exp.ID}}
	testutil.RecorrerFallas(t, f, func() error {
		return revisores.Dictaminar(ctx, actDic, casosdeuso.Decision{Resultado: "APTO", PPP: "16.0000"})
	}, nil)

	b.EjecutarSQL(t, `UPDATE hito_cronograma SET fin = NOW() - interval '1 minute' WHERE hito = 'INSCRIPCION'`)
	testutil.RecorrerFallas(t, f, func() error { _, err := revisores.Resumen(ctx, pid); return err }, nil)
	actCierre := casosdeuso.AccionExpediente{Proceso: pid, Version: 2, Clave: "cie-f1",
		Actor: auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional", Accion: "CERRAR_REVISION_INSCRIPCION", ElementoTipo: "proceso", ElementoID: pid}}
	testutil.RecorrerFallas(t, f, func() error { _, err := revisores.Cerrar(ctx, actCierre); return err }, nil)
	// Borrador después de subsanación y dictamen, y reintento de Dictaminar ya definitivo.
	testutil.RecorrerFallas(t, f, func() error { _, err := postulantes.Borrador(ctx, pid, "post.f"); return err }, nil)
	if err := revisores.Dictaminar(ctx, actDic, casosdeuso.Decision{Resultado: "NO_APTO", Causal: "SIN_SUBSANACION", Fundamento: "duplicado"}); err == nil {
		t.Fatal("debió rechazar segundo dictamen distinto")
	}
	if _, err := revisores.EntregaParaMerito(ctx, pid, 1); err != nil {
		t.Fatalf("EntregaParaMerito válida falló: %v", err)
	}
	if _, err := (inscripcionpg.Revisores{Pool: b.API}).Detalle(ctx, casosdeuso.AccionExpediente{Proceso: "malo", Expediente: "malo"}); err == nil {
		t.Fatal("debió rechazar UUIDs inválidos en Detalle")
	}
	if _, _, err := docs.GuardarArchivo(ctx, actSub, casosdeuso.Colegiatura, pdf); err == nil {
		t.Fatal("debió rechazar GuardarArchivo tras cierre")
	}
	if _, err := docs.Cargo(ctx, casosdeuso.AccionExpediente{Proceso: "malo", Expediente: "malo"}, cargo.ID); err == nil {
		t.Fatal("debió rechazar Cargo con UUIDs inválidos")
	}
	if err := docs.VerificarTitular(ctx, casosdeuso.AccionExpediente{Proceso: "malo", Expediente: "malo"}); err == nil {
		t.Fatal("debió rechazar VerificarTitular con UUIDs inválidos")
	}
	actRev2.Clave = "rev-f-nueva"
	if err := revisores.RegistrarRevision(ctx, actRev2, casosdeuso.Revision{Documento: d1Nuevo.ID, Decision: casosdeuso.Conforme}); err == nil {
		t.Fatal("debió rechazar revisión tras dictamen")
	}
	actDev.Clave = "dev-f-nueva"
	if err := revisores.Devolver(ctx, actDev); err == nil {
		t.Fatal("debió rechazar devolución tras dictamen")
	}
	actSub.Clave = "sub-f-nueva"
	if _, _, err := docs.Subsanar(ctx, actSub, []string{d1Nuevo.ID}); err != nil {
		t.Fatalf("reintento de subsanación ya confirmada falló: %v", err)
	}
	if _, _, err := docs.Confirmar(ctx, act, casosdeuso.Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{d1.ID, d2.ID}}); err != nil {
		t.Fatalf("reintento idempotente de confirmar falló: %v", err)
	}
	// Bordes adicionales en Guardar (conflicto de versión e idempotencia con datos distintos) y Revisores.
	if _, err := postulantes.Guardar(ctx, pid, "post.f", casosdeuso.Datos{Profesion: prof, Correo: "otro@example.test", Paso: 2}, 0, "kf-1"); err == nil {
		t.Fatal("debió rechazar reutilización de clave con datos distintos")
	}
	if _, err := postulantes.Guardar(ctx, pid, "post.f", casosdeuso.Datos{Profesion: prof, Correo: "eva@example.test", Paso: 2}, 1, "kf-obs"); err == nil {
		t.Fatal("debió rechazar edición de expediente ya confirmado")
	}
	if _, err := revisores.MisProcesos(ctx, "nadie"); err != nil {
		t.Fatal(err)
	}
}
