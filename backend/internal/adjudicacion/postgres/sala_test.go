package postgres_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"serums/backend/internal/adjudicacion"
	adjpg "serums/backend/internal/adjudicacion/postgres"
	"serums/backend/internal/merito"
	meritopg "serums/backend/internal/merito/postgres"
	"serums/backend/tests/testutil"
)

func prepararSalaPublicada004(t *testing.T, b *testutil.BaseDePrueba) (salaID, cupoMinsaID, cupoPnpID string) {
	t.Helper()
	ctx := context.Background()
	crear := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := b.Duenio.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatalf("sql %s: %v", sql, err)
		}
		return id
	}

	// Catálogo mínimo para prueba: 2 instituciones (MINSA + SANIDAD-PNP) y 2 establecimientos
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO institucion (id, nombre, nombre_normalizado, tipo) VALUES
		('MINSA-AYA', 'DIRESA Ayacucho', 'diresa ayacucho', 'MINSA'),
		('SANIDAD-PNP', 'Sanidad PNP', 'sanidad pnp', 'PNP') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO ubigeo (codigo, departamento, provincia, distrito, departamento_normalizado, provincia_normalizada, distrito_normalizado)
		VALUES ('050101','AYACUCHO','HUAMANGA','AYACUCHO','ayacucho','huamanga','ayacucho') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO establecimiento (codigo_renipress, nombre, ubigeo, institucion_id) VALUES
		('00009001', 'P.S. Huamanga Sur', '050101', 'MINSA-AYA'),
		('00009002', 'Policlínico PNP', '050101', 'SANIDAD-PNP') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}

	procesoID := crear(`INSERT INTO proceso (anio, periodo, estado, creado_por) VALUES (2026, 'II', 'LISTO_PARA_CONVOCAR', 'admin1') RETURNING id`)
	confID := crear(`INSERT INTO configuracion_version (proceso_id, numero, creado_por) VALUES ($1, 1, 'admin1') RETURNING id`, procesoID)
	cargaID := crear(`INSERT INTO carga (proceso_id, tipo, nombre_archivo, formato, tamano_bytes, estado, subido_por) VALUES ($1, 'PADRON', 'p.csv', 'CSV', 10, 'APROBADA', 'admin1') RETURNING id`, procesoID)
	padronID := crear(`INSERT INTO padron_version (proceso_id, numero, estado, origen, carga_a_id) VALUES ($1, 1, 'APROBADO', 'RESTAURACION', $2) RETURNING id`, procesoID, cargaID)
	ofertaID := crear(`INSERT INTO oferta_version (proceso_id, numero, ambito, estado, origen, creado_por, aprobado_por, aprobado_en, resolucion)
		VALUES ($1, 1, 'NACIONAL', 'APROBADA', 'NORMAL', 'admin1', 'aprob1', NOW(), 'RD-OF-1') RETURNING id`, procesoID)
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO plaza (oferta_version_id, fila_origen, institucion_id, codigo_renipress, ubigeo, profesion_codigo, modalidad, grado_dificultad, cantidad) VALUES
		($1, 1, 'MINSA-AYA', '00009001', '050101', 'MEDICINA', 'REMUNERADA', 'GD-3', 1),
		($1, 2, 'SANIDAD-PNP', '00009002', '050101', 'MEDICINA', 'REMUNERADA', 'GD-2', 1)`, ofertaID); err != nil {
		t.Fatal(err)
	}

	if _, err := b.Duenio.Exec(ctx, `INSERT INTO regla_proceso (configuracion_version_id, clave, valor, norma) VALUES
		($1, 'peso_evaluacion', '0.7'::jsonb, 'DS 005-97-SA'),
		($1, 'peso_promedio_ponderado', '0.3'::jsonb, 'DS 005-97-SA'),
		($1, 'decimales_puntaje', '4'::jsonb, 'Instructivo'),
		($1, 'criterio_desempate', '["fecha_inscripcion"]'::jsonb, 'Instructivo'),
		($1, 'numero_llamados', '2'::jsonb, 'Instructivo 10.2.6'),
		($1, 'intentos_por_turno', '3'::jsonb, 'Instructivo 10.2.6 A'),
		($1, 'tiempo_turno_segundos', '30'::jsonb, 'Instructivo 10.2.6 A')`, confID); err != nil {
		t.Fatal(err)
	}
	vIni := time.Date(2026, 10, 1, 13, 0, 0, 0, time.UTC)
	vFin := time.Date(2026, 10, 10, 23, 0, 0, 0, time.UTC)
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO hito_cronograma (configuracion_version_id, hito, inicio, fin) VALUES
		($1, 'INSCRIPCION', NOW() - interval '5 day', NOW() - interval '3 day'),
		($1, 'ADJUDICACION_REMUNERADA', $2, $3)`, confID, vIni, vFin); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO apertura_inscripcion (proceso_id, cierre, configuracion_id, padron_id, abierta_en, abierta_por)
		VALUES ($1, 1, $2, $3, NOW(), 'admin1')`, procesoID, confID, padronID); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO revisor_inscripcion (usuario, habilitado) VALUES ('rev1', true) ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}

	// 3 postulantes MEDICINA: post1 (nacido en extranjero = SI, puesto 1), post2 (puesto 2), post3 (puesto 3)
	type sp struct {
		u, dni, ap, nom, nota string
		ext                   bool
		ins                   time.Time
	}
	t0 := time.Date(2026, 9, 15, 15, 0, 0, 0, time.UTC)
	posts := []sp{
		{"post1", "11111111", "EXTRANJERO", "UNO", "18.0000", true, t0},
		{"post2", "22222222", "NACIONAL", "DOS", "17.0000", false, t0.Add(time.Second)},
		{"post3", "33333333", "NACIONAL", "TRES", "16.0000", false, t0.Add(2 * time.Second)},
	}
	var regs []map[string]any
	for i, p := range posts {
		_, _ = b.Duenio.Exec(ctx, `INSERT INTO identidad_postulante (usuario, tipo_documento, numero_documento) VALUES ($1,'DNI',$2) ON CONFLICT DO NOTHING`, p.u, p.dni)
		_, _ = b.Duenio.Exec(ctx, `INSERT INTO postulante_habilitado (carga_id, fila_origen, tipo_documento, numero_documento, apellido_paterno, apellido_materno, nombres, profesion_codigo, nota, nacio_en_extranjero)
			VALUES ($1,$2,'DNI',$3,$4,'DEMO',$5,'MEDICINA',$6,$7)`, cargaID, i+1, p.dni, p.ap, p.nom, p.nota, p.ext)
		expID := crear(`INSERT INTO expediente_inscripcion (proceso_id, usuario, profesion, paso, contacto_cifrado, clave_guardado) VALUES ($1,$2,'MEDICINA',3,'x'::bytea,$3) RETURNING id`, procesoID, p.u, "cg-"+p.u)
		asigID := crear(`INSERT INTO asignacion_inscripcion (expediente_id, revisor, clave) VALUES ($1,'rev1',$2) RETURNING id`, expID, "a-"+p.u)
		_, _ = b.Duenio.Exec(ctx, `INSERT INTO dictamen_inscripcion (expediente_id, asignacion_id, registrado_en, resultado, ppp, clave) VALUES ($1,$2,NOW(),'APTO','16.0000',$3)`, expID, asigID, "d-"+p.u)
		regs = append(regs, map[string]any{"expedienteId": expID, "cargaId": cargaID, "fila": i + 1, "profesion": "MEDICINA", "nota": p.nota, "ppp": "16.0000", "inscritoEn": p.ins})
	}
	raw, _ := json.Marshal(regs)
	sum := sha256.Sum256(raw)
	_, _ = b.Duenio.Exec(ctx, `INSERT INTO entrega_inscripcion (proceso_id, version, inscritos, aptos, no_aptos, registros, huella) VALUES ($1,1,3,3,0,$2,$3)`, procesoID, raw, hex.EncodeToString(sum[:]))

	// Ejecutar flujo 004 para obtener sala publicada congelada
	mAlm := meritopg.Almacen{Pool: b.API}
	if _, err := mAlm.Calcular(ctx, procesoID, merito.FaseRemunerada, "admin1"); err != nil {
		t.Fatal(err)
	}
	if _, err := mAlm.AprobarMerito(ctx, procesoID, merito.FaseRemunerada, "RD-M1", "aprob1"); err != nil {
		t.Fatal(err)
	}
	if _, err := mAlm.PublicarMerito(ctx, procesoID, merito.FaseRemunerada, "comite1"); err != nil {
		t.Fatal(err)
	}
	prog, err := mAlm.GuardarSalas(ctx, procesoID, merito.FaseRemunerada, []merito.SalaEntrada{
		{Profesion: "MEDICINA", Nombre: "Medicina Sala 1", PuestoDesde: 1, PuestoHasta: 3, Inicio: vIni, Fin: vIni.Add(2 * time.Hour), ConductorUsuario: "conductor1"},
	}, "admin1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mAlm.AprobarSalas(ctx, procesoID, merito.FaseRemunerada, "RD-S1", "aprob1"); err != nil {
		t.Fatal(err)
	}
	if _, err := mAlm.PublicarSalas(ctx, procesoID, merito.FaseRemunerada, "comite1"); err != nil {
		t.Fatal(err)
	}
	salaID = prog.Salas[0].ID

	// Abrir para materializar cupos y recuperar cupoMinsaID / cupoPnpID
	aAlm := adjpg.Almacen{Pool: b.API, Hub: adjudicacion.NuevoHubSSE()}
	snap, err := aAlm.Abrir(ctx, salaID, "conductor1")
	if err != nil {
		t.Fatal(err)
	}
	for _, pl := range snap.Plazas {
		if pl.EsFfaaPnp {
			cupoPnpID = pl.CupoID
		} else {
			cupoMinsaID = pl.CupoID
		}
	}
	return salaID, cupoMinsaID, cupoPnpID
}

func TestFlujoCompletoSalaConcurrenciaActasYControlPosterior(t *testing.T) {
	b := testutil.Postgres(t)
	ctx := context.Background()
	hub := adjudicacion.NuevoHubSSE()
	alm := adjpg.Almacen{Pool: b.API, Hub: hub}

	// Arrancar listener LISTEN/NOTIFY en segundo plano sobre un hub dedicado y esperar recepción real
	hubListen := adjudicacion.NuevoHubSSE()
	ctxCanc, cancelYa := context.WithCancel(ctx)
	cancelYa()
	_ = adjpg.EscucharEventos(ctxCanc, b.API, hubListen)

	ctxListen, cancelListen := context.WithCancel(ctx)
	defer cancelListen()
	doneListen := make(chan error, 1)
	go func() { doneListen <- adjpg.EscucharEventos(ctxListen, b.API, hubListen) }()

	salaID, cupoMinsaID, cupoPnpID := prepararSalaPublicada004(t, b)
	chNoti, bajaNoti := hubListen.Suscribir(salaID)
	defer bajaNoti()
	// Emitir un pg_notify hasta confirmar que LISTEN lo recibió (determinista en CI)
	for intento := 0; intento < 20; intento++ {
		_, _ = b.API.Exec(ctx, `SELECT pg_notify('sala_eventos', $1)`, `{"id":999,"salaId":"`+salaID+`","tipo":"PING"}`)
		select {
		case <-chNoti:
			intento = 20
		case <-time.After(100 * time.Millisecond):
		}
	}

	// 1. Solo conductor asignado puede pausar/reanudar/llamar
	if _, err := alm.Pausar(ctx, salaID, "Falla", "conductor2"); err == nil {
		t.Fatal("otro conductor no puede pausar")
	}
	if _, err := alm.Pausar(ctx, salaID, "Falla temporal de audio", "conductor1"); err != nil {
		t.Fatalf("Pausar: %v", err)
	}
	if _, err := alm.Reanudar(ctx, salaID, "conductor1"); err != nil {
		t.Fatalf("Reanudar: %v", err)
	}

	// 2. Llamar turno 1 (post1, nacido en extranjero) y ampliar tiempo por accesibilidad
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err != nil {
		t.Fatalf("Llamar 1: %v", err)
	}
	if _, err := alm.AmpliarTiempo(ctx, salaID, 30, "Lector de pantalla", "conductor1"); err != nil {
		t.Fatalf("AmpliarTiempo: %v", err)
	}

	// 3. Postulante fuera de turno (post2) debe ser rechazado
	if _, err := alm.Adjudicar(ctx, salaID, cupoMinsaID, "k-fuera", "post2", false, ""); err == nil {
		t.Fatal("post2 fuera de turno debe ser rechazado")
	}
	// 4. post1 (nacido en extranjero) NO puede adjudicar plaza PNP (Instructivo 10.1.8)
	if _, err := alm.Adjudicar(ctx, salaID, cupoPnpID, "k-pnp", "post1", false, ""); err == nil {
		t.Fatal("nacido en extranjero no puede adjudicar plaza PNP")
	}

	// 5. Carrera concurrente: 10 goroutines simultáneas intentan adjudicar la única vacante MINSA para post1
	var exitos int32
	var wg sync.WaitGroup
	var adjID string
	var ultimoErr error
	var mu sync.Mutex
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			c, err := alm.Adjudicar(ctx, salaID, cupoMinsaID, "idem-post1-unico", "post1", false, "")
			if err == nil {
				atomic.AddInt32(&exitos, 1)
				mu.Lock()
				adjID = c.ID
				mu.Unlock()
			} else {
				mu.Lock()
				ultimoErr = err
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if exitos == 0 || adjID == "" {
		t.Fatalf("debió adjudicar idempotentemente: exitos=%d ultimoErr=%v", exitos, ultimoErr)
	}
	// Verificar 0 duplicados en BD y disponibles = 0
	var countAdj, disp int
	_ = b.Duenio.QueryRow(ctx, `SELECT count(*) FROM adjudicacion WHERE sala_id = $1`, salaID).Scan(&countAdj)
	_ = b.Duenio.QueryRow(ctx, `SELECT disponibles FROM cupo_plaza WHERE id = $1`, cupoMinsaID).Scan(&disp)
	if countAdj != 1 || disp != 0 {
		t.Fatalf("integridad rota: adjudicaciones=%d disponibles=%d", countAdj, disp)
	}

	// 6. Llamar turno 2 (post2): intentar plaza MINSA ya agotada (consume 1 intento), luego Registrador desiste en contingencia
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err != nil {
		t.Fatalf("Llamar 2: %v", err)
	}
	if _, err := alm.Adjudicar(ctx, salaID, cupoMinsaID, "k-agotada", "post2", false, ""); err == nil {
		t.Fatal("esperaba PLAZA_AGOTADA")
	}
	if _, err := alm.Desistir(ctx, salaID, "reg1", true, "Postulante solicitó desistimiento por voz"); err != nil {
		t.Fatalf("Desistir contingencia: %v", err)
	}

	// 7. Llamar turno 3 (post3): 1er llamado, intentar Ausente (debe fallar), 2do llamado, declarar Ausente
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err != nil {
		t.Fatalf("Llamar 3-1: %v", err)
	}
	if _, err := alm.DeclararAusente(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("no se puede declarar ausente con solo 1 llamado")
	}
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err != nil {
		t.Fatalf("Llamar 3-2: %v", err)
	}
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("no debe permitir 3er llamado")
	}
	if _, err := alm.DeclararAusente(ctx, salaID, "conductor1"); err != nil {
		t.Fatalf("DeclararAusente: %v", err)
	}

	// 8. Cerrar sala y verificar acta + cadena SHA-256 íntegra
	acta, err := alm.Cerrar(ctx, salaID, "conductor1")
	if err != nil {
		t.Fatalf("Cerrar: %v", err)
	}
	if !acta.CadenaValida || acta.TotalTurnos != 3 || acta.Adjudicados != 1 || acta.Desistidos != 1 || acta.Ausentes != 1 {
		t.Fatalf("acta inesperada: %+v", acta)
	}

	// 9. Control posterior: Coordinador regional registra ABANDONO (3 procesos) y Comité Central intenta anular sobre ya no vigente
	inc, err := alm.RegistrarIncidencia(ctx, adjID, "ABANDONO", "OF-001-2026", "No se presentó al establecimiento", "coord1")
	if err != nil || inc.ProcesosInhabilitacion != 3 {
		t.Fatalf("RegistrarIncidencia: %+v err=%v", inc, err)
	}
	if _, err := alm.AnularAdjudicacion(ctx, adjID, "RD-NUL-1", "Falsedad", "comite1"); err == nil {
		t.Fatal("esperaba conflicto al anular adjudicación que ya no está vigente")
	}
	if _, err := alm.RegistrarIncidencia(ctx, adjID, "ABANDONO", "OF-002", "Duplicada", "coord1"); err == nil {
		t.Fatal("esperaba conflicto en segunda incidencia")
	}
	if _, err := alm.RegistrarIncidencia(ctx, adjID, "CAUSAL_INVALIDA", "OF-002", "X", "coord1"); err == nil {
		t.Fatal("esperaba error por causal inválida")
	}
	if _, err := alm.Cerrar(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("esperaba SALA_YA_CERRADA")
	}
	if _, err := alm.Abrir(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("esperaba ESTADO_INVALIDO al reabrir sala cerrada")
	}
	cancelListen()
	<-doneListen
}

func TestContingenciaNulidadYCasosBordePostgres(t *testing.T) {
	b := testutil.Postgres(t)
	ctx := context.Background()
	alm := adjpg.Almacen{Pool: b.API, Hub: adjudicacion.NuevoHubSSE()}

	uuidInexistente := "00000000-0000-0000-0000-000000000099"
	if _, err := alm.ObtenerEstado(ctx, uuidInexistente, "admin1"); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA")
	}
	if _, err := alm.Abrir(ctx, uuidInexistente, "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en Abrir")
	}
	if _, err := alm.Adjudicar(ctx, uuidInexistente, uuidInexistente, "k-0", "post1", false, ""); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en Adjudicar")
	}
	if _, err := alm.Desistir(ctx, uuidInexistente, "post1", false, ""); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en Desistir")
	}
	if _, err := alm.Reanudar(ctx, uuidInexistente, "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en Reanudar")
	}
	if _, err := alm.Llamar(ctx, uuidInexistente, "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en Llamar")
	}
	if _, err := alm.AmpliarTiempo(ctx, uuidInexistente, 10, "X", "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en AmpliarTiempo")
	}
	if _, err := alm.DeclararAusente(ctx, uuidInexistente, "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en DeclararAusente")
	}
	if _, err := alm.Cerrar(ctx, uuidInexistente, "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ENCONTRADA en Cerrar")
	}
	if _, err := alm.AnularAdjudicacion(ctx, uuidInexistente, "RD-1", "M", "comite1"); err == nil {
		t.Fatal("esperaba ADJUDICACION_NO_ENCONTRADA")
	}
	if _, err := alm.RegistrarIncidencia(ctx, uuidInexistente, "ABANDONO", "OF-1", "M", "coord1"); err == nil {
		t.Fatal("esperaba ADJUDICACION_NO_ENCONTRADA")
	}

	salaID, cupoMinsaID, cupoPnpID := prepararSalaPublicada004(t, b)

	// Reabrir sala ya abierta es idempotente
	if _, err := alm.Abrir(ctx, salaID, "conductor1"); err != nil {
		t.Fatalf("reabrir sala abierta debe ser idempotente: %v", err)
	}
	// Acta antes de cerrar → error
	if _, err := alm.ObtenerActa(ctx, salaID); err == nil {
		t.Fatal("esperaba ACTA_NO_ENCONTRADA antes de cerrar")
	}
	// Cerrar con turnos pendientes → error
	if _, err := alm.Cerrar(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("esperaba TURNOS_PENDIENTES")
	}
	// Operaciones sin turno activo → error
	if _, err := alm.AmpliarTiempo(ctx, salaID, 15, "Test", "conductor1"); err == nil {
		t.Fatal("esperaba TURNO_NO_ACTIVO en AmpliarTiempo")
	}
	if _, err := alm.DeclararAusente(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("esperaba TURNO_NO_ACTIVO en DeclararAusente")
	}
	if _, err := alm.Desistir(ctx, salaID, "post1", false, ""); err == nil {
		t.Fatal("esperaba TURNO_NO_ACTIVO en Desistir")
	}
	if _, err := alm.Adjudicar(ctx, salaID, cupoMinsaID, "k-sin-turno", "post1", false, ""); err == nil {
		t.Fatal("esperaba TURNO_NO_ACTIVO en Adjudicar")
	}
	// Reanudar cuando no está pausada → error
	if _, err := alm.Reanudar(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("esperaba ESTADO_INVALIDO en Reanudar")
	}
	// Pausar → Pausar de nuevo, Llamar, Desistir, AmpliarTiempo deben fallar
	if _, err := alm.Pausar(ctx, salaID, "Pausa técnica", "conductor1"); err != nil {
		t.Fatal(err)
	}
	if _, err := alm.Pausar(ctx, salaID, "Otra", "conductor1"); err == nil {
		t.Fatal("esperaba ESTADO_INVALIDO al pausar dos veces")
	}
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ABIERTA al llamar pausada")
	}
	if _, err := alm.Desistir(ctx, salaID, "post1", false, ""); err == nil {
		t.Fatal("esperaba SALA_NO_ABIERTA al desistir pausada")
	}
	if _, err := alm.AmpliarTiempo(ctx, salaID, 15, "X", "conductor1"); err == nil {
		t.Fatal("esperaba SALA_NO_ABIERTA al ampliar pausada")
	}
	if _, err := alm.Reanudar(ctx, salaID, "conductor1"); err != nil {
		t.Fatal(err)
	}

	// Turno 1 (post1): desistir fuera de turno falla; luego Registrador adjudica en contingencia
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err != nil {
		t.Fatal(err)
	}
	if _, err := alm.Desistir(ctx, salaID, "post2", false, ""); err == nil {
		t.Fatal("esperaba FUERA_DE_TURNO en Desistir")
	}
	if _, err := alm.Adjudicar(ctx, salaID, uuidInexistente, "k-plaza-inex", "post1", false, ""); err == nil {
		t.Fatal("esperaba PLAZA_NO_ENCONTRADA")
	}
	c, err := alm.Adjudicar(ctx, salaID, cupoMinsaID, "k-cont-1", "reg1", true, "Corte de energía del postulante")
	if err != nil || c.Modo != "CONTINGENCIA" || c.RegistradorUsuario != "reg1" {
		t.Fatalf("adjudicación contingencia falló: %+v err=%v", c, err)
	}

	// Turno 2 (post2, nacional): adjudica plaza PNP con éxito, luego Comité Central la ANULA
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err != nil {
		t.Fatal(err)
	}
	cPnp, err := alm.Adjudicar(ctx, salaID, cupoPnpID, "k-pnp-ok", "post2", false, "")
	if err != nil {
		t.Fatalf("post2 nacional debía poder adjudicar PNP: %v", err)
	}
	resNul, err := alm.AnularAdjudicacion(ctx, cPnp.ID, "RD-NUL-2026-01", "Verificación posterior de título", "comite1")
	if err != nil || resNul.EstadoAdjudicacion != "NULA" {
		t.Fatalf("AnularAdjudicacion falló: %+v err=%v", resNul, err)
	}

	// Turno 3 (post3): desiste autónomamente, y un nuevo Llamar devuelve SIN_TURNOS_PENDIENTES
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err != nil {
		t.Fatal(err)
	}
	if _, err := alm.Desistir(ctx, salaID, "post3", false, ""); err != nil {
		t.Fatalf("Desistir autónomo: %v", err)
	}
	if _, err := alm.Llamar(ctx, salaID, "conductor1"); err == nil {
		t.Fatal("esperaba SIN_TURNOS_PENDIENTES")
	}
}
