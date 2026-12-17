package postgres_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"serums/backend/internal/merito"
	meritopg "serums/backend/internal/merito/postgres"
	"serums/backend/tests/testutil"
)

func prepararEntrega003(t *testing.T, b *testutil.BaseDePrueba) (procesoID string, ventanaInicio, ventanaFin time.Time) {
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

	procesoID = crear(`INSERT INTO proceso (anio, periodo, estado, creado_por)
		VALUES (2026, 'II', 'LISTO_PARA_CONVOCAR', 'admin1') RETURNING id`)
	confID := crear(`INSERT INTO configuracion_version (proceso_id, numero, creado_por)
		VALUES ($1, 1, 'admin1') RETURNING id`, procesoID)
	cargaID := crear(`INSERT INTO carga (proceso_id, tipo, nombre_archivo, formato, tamano_bytes, estado, subido_por)
		VALUES ($1, 'PADRON', 'padron.csv', 'CSV', 100, 'APROBADA', 'admin1') RETURNING id`, procesoID)
	padronID := crear(`INSERT INTO padron_version (proceso_id, numero, estado, origen, carga_a_id)
		VALUES ($1, 1, 'APROBADO', 'RESTAURACION', $2) RETURNING id`, procesoID, cargaID)

	if _, err := b.Duenio.Exec(ctx, `INSERT INTO regla_proceso (configuracion_version_id, clave, valor, norma) VALUES
		($1, 'peso_evaluacion', '0.7'::jsonb, 'DS 005-97-SA art. 26'),
		($1, 'peso_promedio_ponderado', '0.3'::jsonb, 'DS 005-97-SA art. 26'),
		($1, 'decimales_puntaje', '4'::jsonb, 'Instructivo 4.20'),
		($1, 'criterio_desempate', '["fecha_inscripcion"]'::jsonb, 'Instructivo 4.28')`, confID); err != nil {
		t.Fatal(err)
	}

	ventanaInicio = time.Date(2026, 10, 1, 13, 0, 0, 0, time.UTC)
	ventanaFin = time.Date(2026, 10, 10, 23, 0, 0, 0, time.UTC)
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO hito_cronograma (configuracion_version_id, hito, inicio, fin) VALUES
		($1, 'INSCRIPCION', NOW() - interval '5 day', NOW() - interval '3 day'),
		($1, 'ADJUDICACION_REMUNERADA', $2, $3)`, confID, ventanaInicio, ventanaFin); err != nil {
		t.Fatal(err)
	}

	if _, err := b.Duenio.Exec(ctx, `INSERT INTO apertura_inscripcion (proceso_id, cierre, configuracion_id, padron_id, abierta_en, abierta_por)
		VALUES ($1, 1, $2, $3, NOW(), 'admin1')`, procesoID, confID, padronID); err != nil {
		t.Fatal(err)
	}

	// 4 postulantes: 3 aptos (1 en MEDICINA + 2 empatados exactos en ENFERMERIA) y 1 no apto en MEDICINA
	type seedPost struct {
		usr, dni, ap, am, nom, prof, nota, ppp, res, causal string
		inscrito                                            time.Time
	}
	t0 := time.Date(2026, 9, 15, 15, 0, 0, 0, time.UTC)
	lista := []seedPost{
		{"post1", "12345678", "QUISPE", "HUAMAN", "ANA", "MEDICINA", "16.0000", "15.0000", "APTO", "", t0},
		{"post2", "22345678", "PEREZ", "ROJAS", "LUIS", "ENFERMERIA", "15.0000", "15.0000", "APTO", "", t0},
		{"post3", "32345678", "GARCIA", "CRUZ", "MARIA", "ENFERMERIA", "15.0000", "15.0000", "APTO", "", t0},
		{"post4", "42345678", "FLORES", "TORRES", "JOSE", "MEDICINA", "12.0000", "12.0000", "NO_APTO", "SIN_COLEGIATURA", t0.Add(time.Minute)},
	}

	if _, err := b.Duenio.Exec(ctx, `INSERT INTO revisor_inscripcion (usuario, habilitado) VALUES ('rev1', true) ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}

	var regs []map[string]any
	for i, p := range lista {
		if _, err := b.Duenio.Exec(ctx, `INSERT INTO identidad_postulante (usuario, tipo_documento, numero_documento)
			VALUES ($1, 'DNI', $2) ON CONFLICT DO NOTHING`, p.usr, p.dni); err != nil {
			t.Fatal(err)
		}
		if _, err := b.Duenio.Exec(ctx, `INSERT INTO postulante_habilitado
			(carga_id, fila_origen, tipo_documento, numero_documento, apellido_paterno, apellido_materno, nombres, profesion_codigo, nota, nacio_en_extranjero)
			VALUES ($1, $2, 'DNI', $3, $4, $5, $6, $7, $8, false)`,
			cargaID, i+1, p.dni, p.ap, p.am, p.nom, p.prof, p.nota); err != nil {
			t.Fatal(err)
		}
		expID := crear(`INSERT INTO expediente_inscripcion (proceso_id, usuario, profesion, paso, contacto_cifrado, clave_guardado) VALUES ($1, $2, $3, 3, 'x'::bytea, $4) RETURNING id`, procesoID, p.usr, p.prof, "cg-"+p.usr)
		asigID := crear(`INSERT INTO asignacion_inscripcion (expediente_id, revisor, clave) VALUES ($1, 'rev1', $2) RETURNING id`, expID, "a-"+p.usr)
		if p.res == "APTO" {
			if _, err := b.Duenio.Exec(ctx, `INSERT INTO dictamen_inscripcion (expediente_id, asignacion_id, registrado_en, resultado, ppp, clave)
				VALUES ($1, $2, NOW(), 'APTO', $3, $4)`, expID, asigID, p.ppp, "d-"+p.usr); err != nil {
				t.Fatal(err)
			}
			regs = append(regs, map[string]any{
				"expedienteId": expID,
				"cargaId":      cargaID,
				"fila":         i + 1,
				"profesion":    p.prof,
				"nota":         p.nota,
				"ppp":          p.ppp,
				"inscritoEn":   p.inscrito,
			})
		} else {
			if _, err := b.Duenio.Exec(ctx, `INSERT INTO dictamen_inscripcion (expediente_id, asignacion_id, registrado_en, resultado, causal, fundamento, clave)
				VALUES ($1, $2, NOW(), 'NO_APTO', $3, 'Falta constancia', $4)`, expID, asigID, p.causal, "d-"+p.usr); err != nil {
				t.Fatal(err)
			}
		}
	}

	raw, err := json.Marshal(regs)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(raw)
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO entrega_inscripcion (proceso_id, version, inscritos, aptos, no_aptos, registros, huella)
		VALUES ($1, 1, 4, 3, 1, $2, $3)`, procesoID, raw, hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	return procesoID, ventanaInicio, ventanaFin
}

func TestFlujoCompletoMeritoSorteoYSalasEnPostgres(t *testing.T) {
	b := testutil.Postgres(t)
	ctx := context.Background()
	alm := meritopg.Almacen{Pool: b.API}

	pid, vIni, vFin := prepararEntrega003(t, b)
	_ = vFin

	// 1. Antes de publicar, mi-merito devuelve PENDIENTE y público 404
	if mi, err := alm.ObtenerMiMerito(ctx, pid, merito.FaseRemunerada, "post1"); err != nil || mi.Condicion != "PENDIENTE" {
		t.Fatalf("esperaba PENDIENTE antes de publicar: %+v err=%v", mi, err)
	}
	if _, err := alm.ObtenerPublicacionPublica(ctx, pid, merito.FaseRemunerada, ""); err == nil {
		t.Fatal("esperaba error antes de publicar")
	}

	// 2. Calcular orden de mérito (e idempotencia)
	c1, err := alm.Calcular(ctx, pid, merito.FaseRemunerada, "admin1")
	if err != nil {
		t.Fatalf("Calcular: %v", err)
	}
	if c1.TotalAptos != 3 || c1.TotalNoAptos != 1 || c1.EmpatesPendientes != 1 {
		t.Fatalf("totales inesperados: %+v", c1)
	}
	c2, err := alm.Calcular(ctx, pid, merito.FaseRemunerada, "admin1")
	if err != nil || c2.ID != c1.ID || c2.HuellaCalculo != c1.HuellaCalculo {
		t.Fatalf("Calcular no fue idempotente: %+v vs %+v err=%v", c1, c2, err)
	}

	// 3. Aprobar con empates pendientes debe fallar
	if _, err := alm.AprobarMerito(ctx, pid, merito.FaseRemunerada, "RD-001", "aprob1"); err == nil {
		t.Fatal("esperaba rechazo por empates pendientes")
	}

	// 4. Consultar detalle y localizar el grupo empatado en ENFERMERIA
	det, err := alm.ObtenerCalculo(ctx, pid, merito.FaseRemunerada, "ENFERMERIA", false)
	if err != nil || len(det.Posiciones) != 2 || !det.Posiciones[0].EmpatePendiente {
		t.Fatalf("detalle ENFERMERIA inesperado: %+v err=%v", det, err)
	}
	grupo := det.Posiciones[0].GrupoEmpate

	// 5. Ejecutar sorteo verificable y comprobar que no se puede re-sortear
	if _, err := alm.Sortear(ctx, pid, merito.FaseRemunerada, "ENFERMERIA", "NO-EXISTE", "ACTA-DIGEP-2026-II", "admin1"); err == nil {
		t.Fatal("esperaba GRUPO_NO_ENCONTRADO")
	}
	acta, err := alm.Sortear(ctx, pid, merito.FaseRemunerada, "ENFERMERIA", grupo, "ACTA-DIGEP-2026-II", "admin1")
	if err != nil || len(acta.Resultado) != 2 {
		t.Fatalf("Sortear falló: %+v err=%v", acta, err)
	}
	if _, err := alm.Sortear(ctx, pid, merito.FaseRemunerada, "ENFERMERIA", grupo, "OTRA-SEMILLA", "admin1"); err == nil {
		t.Fatal("esperaba rechazo al intentar re-sortear grupo resuelto")
	}
	if ver, err := alm.VerificarActa(ctx, acta.ID, true); err != nil || !ver.Valido {
		t.Fatalf("VerificarActa borrador falló: %+v err=%v", ver, err)
	}
	if _, err := alm.VerificarActa(ctx, acta.ID, false); err == nil {
		t.Fatal("acta no publicada no debe verificarse en modo público")
	}

	// 6. Separación de funciones al aprobar mérito (ni quien calculó ni quien sorteó)
	if _, err := alm.AprobarMerito(ctx, pid, merito.FaseRemunerada, "RD-001", "admin1"); err == nil {
		t.Fatal("admin1 no puede aprobar su propio cálculo")
	}
	// Simular otro usuario que ejecutó sorteo para cubrir rama participoEnSorteo
	if _, err := b.Duenio.Exec(ctx, `UPDATE acta_sorteo_merito SET ejecutado_por = 'sorteador1' WHERE id = $1`, acta.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := alm.AprobarMerito(ctx, pid, merito.FaseRemunerada, "RD-001", "sorteador1"); err == nil {
		t.Fatal("quien ejecutó el sorteo no puede aprobar el mérito")
	}
	aprob, err := alm.AprobarMerito(ctx, pid, merito.FaseRemunerada, "RD-001-2026", "aprob1")
	if err != nil || aprob.Estado != "APROBADO" {
		t.Fatalf("AprobarMerito falló: %+v err=%v", aprob, err)
	}

	// 7. Publicar mérito (Comité Central) y verificar portal antes de publicar salas
	pub, err := alm.PublicarMerito(ctx, pid, merito.FaseRemunerada, "comite1")
	if err != nil || pub.Estado != "PUBLICADO" || pub.HuellaPublicacion == "" {
		t.Fatalf("PublicarMerito falló: %+v err=%v", pub, err)
	}
	if portalSinSalas, err := alm.ObtenerPublicacionPublica(ctx, pid, merito.FaseRemunerada, ""); err != nil || len(portalSinSalas.Salas) != 0 {
		t.Fatalf("portal sin salas inesperado: %+v err=%v", portalSinSalas, err)
	}
	if verPub, err := alm.VerificarActa(ctx, acta.ID, false); err != nil || !verPub.Valido {
		t.Fatalf("VerificarActa pública falló: %+v err=%v", verPub, err)
	}

	// 8. Listar conductores y programar salas (incluyendo rechazo por validación y actualización de borrador)
	conds, err := alm.ListarConductores(ctx)
	if err != nil || len(conds) < 2 {
		t.Fatalf("ListarConductores: %+v err=%v", conds, err)
	}
	if _, err := alm.GuardarSalas(ctx, pid, merito.FaseRemunerada, nil, "admin1"); err == nil {
		t.Fatal("esperaba error por cobertura vacía")
	}
	// Simular conflicto de interés (conductor3 figura como postulante) en cargarValidacionSalas
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO identidad_postulante (usuario, tipo_documento, numero_documento) VALUES ('conductor3', 'DNI', '99887766') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Duenio.Exec(ctx, `INSERT INTO expediente_inscripcion (proceso_id, usuario, profesion, paso, contacto_cifrado, clave_guardado) VALUES ($1, 'conductor3', 'MEDICINA', 3, 'x'::bytea, 'cg-c3')`, pid); err != nil {
		t.Fatal(err)
	}
	if _, err := alm.GuardarSalas(ctx, pid, merito.FaseRemunerada, []merito.SalaEntrada{
		{Profesion: "MEDICINA", Nombre: "Conflicto", PuestoDesde: 1, PuestoHasta: 1, Inicio: vIni, Fin: vIni.Add(time.Hour), ConductorUsuario: "conductor3"},
		{Profesion: "ENFERMERIA", Nombre: "Enf", PuestoDesde: 1, PuestoHasta: 2, Inicio: vIni, Fin: vIni.Add(time.Hour), ConductorUsuario: "conductor2"},
	}, "admin1"); err == nil {
		t.Fatal("esperaba rechazo CONFLICTO_INTERES para conductor3")
	}
	salas := []merito.SalaEntrada{
		{Profesion: "MEDICINA", Nombre: "Medicina Sala 1", PuestoDesde: 1, PuestoHasta: 1, Inicio: vIni, Fin: vIni.Add(2 * time.Hour), ConductorUsuario: "conductor1"},
		{Profesion: "ENFERMERIA", Nombre: "Enfermería Sala 1", PuestoDesde: 1, PuestoHasta: 2, Inicio: vIni, Fin: vIni.Add(2 * time.Hour), ConductorUsuario: "conductor2"},
	}
	prog, err := alm.GuardarSalas(ctx, pid, merito.FaseRemunerada, salas, "admin1")
	if err != nil || prog.Estado != "BORRADOR" || len(prog.Salas) != 2 {
		t.Fatalf("GuardarSalas falló: %+v err=%v", prog, err)
	}
	// Actualizar borrador existente
	salas[0].Nombre = "Medicina Sala 1 Actualizada"
	if prog2, err := alm.GuardarSalas(ctx, pid, merito.FaseRemunerada, salas, "admin1"); err != nil || prog2.Salas[1].Nombre != "Medicina Sala 1 Actualizada" {
		t.Fatalf("actualización de borrador falló: %+v err=%v", prog2, err)
	}

	// 9. Separación de funciones al aprobar salas + publicación (entrega a 005)
	if _, err := alm.AprobarSalas(ctx, pid, merito.FaseRemunerada, "RD-002", "admin1"); err == nil {
		t.Fatal("admin1 no puede aprobar las salas que programó")
	}
	if _, err := alm.AprobarSalas(ctx, pid, merito.FaseRemunerada, "RD-002-2026", "aprob1"); err != nil {
		t.Fatalf("AprobarSalas falló: %v", err)
	}
	progPub, err := alm.PublicarSalas(ctx, pid, merito.FaseRemunerada, "comite1")
	if err != nil || progPub.Estado != "PUBLICADO" || progPub.HuellaEntrega == "" {
		t.Fatalf("PublicarSalas falló: %+v err=%v", progPub, err)
	}

	// 10. Consultar MiMerito para APTO y NO_APTO
	miApto, err := alm.ObtenerMiMerito(ctx, pid, merito.FaseRemunerada, "post1")
	if err != nil || miApto.Condicion != "APTO" || miApto.Puesto != 1 || miApto.PuntajeFinal != "15.7000" || miApto.Turno == nil || miApto.Turno.NumeroTurno != 1 {
		t.Fatalf("MiMerito APTO inesperado: %+v err=%v", miApto, err)
	}
	miNoApto, err := alm.ObtenerMiMerito(ctx, pid, merito.FaseRemunerada, "post4")
	if err != nil || miNoApto.Condicion != "NO_APTO" || miNoApto.CausalNoApto != "SIN_COLEGIATURA" || miNoApto.Turno != nil {
		t.Fatalf("MiMerito NO_APTO inesperado: %+v err=%v", miNoApto, err)
	}

	// 11. Consultar portal público y verificar DNI enmascarado y cero PII
	portal, err := alm.ObtenerPublicacionPublica(ctx, pid, merito.FaseRemunerada, "")
	if err != nil || len(portal.Aptos) != 3 || len(portal.NoAptos) != 1 || len(portal.Salas) != 2 || len(portal.ActasSorteo) != 1 {
		t.Fatalf("portal público inesperado: %+v err=%v", portal, err)
	}
	rawPortal, _ := json.Marshal(portal)
	if strings.Contains(string(rawPortal), "12345678") || strings.Contains(string(rawPortal), "42345678") {
		t.Fatalf("el portal público expuso un DNI sin enmascarar: %s", string(rawPortal))
	}
	// Filtrado por profesión en portal público y programa ya publicado no se puede editar ni re-aprobar
	portalMed, err := alm.ObtenerPublicacionPublica(ctx, pid, merito.FaseRemunerada, "MEDICINA")
	if err != nil || len(portalMed.Aptos) != 1 || len(portalMed.Salas) != 1 {
		t.Fatalf("portal MEDICINA inesperado: %+v err=%v", portalMed, err)
	}
	if _, err := alm.GuardarSalas(ctx, pid, merito.FaseRemunerada, salas, "admin1"); err == nil {
		t.Fatal("no se puede modificar un programa publicado")
	}
	if _, err := alm.AprobarSalas(ctx, pid, merito.FaseRemunerada, "RD-X", "aprob1"); err == nil {
		t.Fatal("no se puede re-aprobar un programa publicado")
	}
	if _, err := alm.PublicarSalas(ctx, pid, merito.FaseRemunerada, "comite1"); err == nil {
		t.Fatal("no se puede re-publicar un programa publicado")
	}
	if _, err := alm.AprobarMerito(ctx, pid, merito.FaseRemunerada, "RD-X", "aprob1"); err == nil {
		t.Fatal("no se puede re-aprobar mérito publicado")
	}
	if _, err := alm.PublicarMerito(ctx, pid, merito.FaseRemunerada, "comite1"); err == nil {
		t.Fatal("no se puede re-publicar mérito publicado")
	}
	if _, err := alm.Sortear(ctx, pid, merito.FaseRemunerada, "ENFERMERIA", grupo, "SEMILLA", "admin1"); err == nil {
		t.Fatal("no se puede sortear en mérito publicado")
	}
	if _, err := alm.VerificarActa(ctx, "99999999-9999-9999-9999-999999999999", true); err == nil {
		t.Fatal("acta inexistente debe devolver error")
	}
	if _, err := alm.ObtenerCalculo(ctx, pid, merito.FaseEquivalente, "", true); err == nil {
		t.Fatal("fase sin cálculo debe devolver error")
	}
	if _, err := alm.ObtenerPrograma(ctx, pid, merito.FaseEquivalente, true); err == nil {
		t.Fatal("fase sin programa debe devolver error")
	}
	// Probar proceso sin entrega de 003 y proceso con huella alterada en entrega_inscripcion
	var pidVacio string
	if err := b.Duenio.QueryRow(ctx, `INSERT INTO proceso (anio, periodo, estado, creado_por) VALUES (2027, 'I', 'EN_PREPARACION', 'admin1') RETURNING id`).Scan(&pidVacio); err != nil {
		t.Fatal(err)
	}
	if _, err := alm.Calcular(ctx, pidVacio, merito.FaseRemunerada, "admin1"); err == nil {
		t.Fatal("esperaba error sin entrega 003")
	}
	if _, err := alm.GuardarSalas(ctx, pidVacio, merito.FaseRemunerada, salas, "admin1"); err == nil {
		t.Fatal("esperaba error al programar salas sin mérito publicado")
	}
	if _, err := alm.AprobarSalas(ctx, pidVacio, merito.FaseRemunerada, "RD-1", "aprob1"); err == nil {
		t.Fatal("esperaba error al aprobar programa inexistente")
	}
	if _, err := alm.PublicarSalas(ctx, pidVacio, merito.FaseRemunerada, "comite1"); err == nil {
		t.Fatal("esperaba error al publicar programa inexistente")
	}
	if _, err := alm.AprobarMerito(ctx, pidVacio, merito.FaseRemunerada, "RD-1", "aprob1"); err == nil {
		t.Fatal("esperaba error al aprobar mérito inexistente")
	}
	if _, err := alm.PublicarMerito(ctx, pidVacio, merito.FaseRemunerada, "comite1"); err == nil {
		t.Fatal("esperaba error al publicar mérito inexistente")
	}
	if _, err := alm.Sortear(ctx, pidVacio, merito.FaseRemunerada, "MEDICINA", "G", "SEMILLA", "admin1"); err == nil {
		t.Fatal("esperaba error al sortear mérito inexistente")
	}
	// Corromper huella de entrega_inscripcion y probar fase EQUIVALENTE
	if _, err := b.Duenio.Exec(ctx, `UPDATE entrega_inscripcion SET huella = repeat('f', 64) WHERE proceso_id = $1`, pid); err != nil {
		t.Fatal(err)
	}
	if _, err := alm.Calcular(ctx, pid, merito.FaseEquivalente, "admin1"); err == nil {
		t.Fatal("esperaba error INTEGRIDAD_ALTERADA cuando la huella de entrega_inscripcion no coincide")
	}
	// Usuario sin expediente devuelve PENDIENTE en ObtenerMiMerito
	if miDes, err := alm.ObtenerMiMerito(ctx, pid, merito.FaseRemunerada, "nadie"); err != nil || miDes.Condicion != "PENDIENTE" {
		t.Fatalf("esperaba PENDIENTE para usuario sin expediente: %+v err=%v", miDes, err)
	}
	// Contexto cancelado ejercita rutas de error de conexión en todos los métodos
	ctxCancel, cancel := context.WithCancel(ctx)
	cancel()
	_, _ = alm.Calcular(ctxCancel, pid, merito.FaseRemunerada, "admin1")
	_, _ = alm.ObtenerCalculo(ctxCancel, pid, merito.FaseRemunerada, "", false)
	_, _ = alm.Sortear(ctxCancel, pid, merito.FaseRemunerada, "MEDICINA", "G", "SEMILLA", "admin1")
	_, _ = alm.VerificarActa(ctxCancel, acta.ID, true)
	_, _ = alm.AprobarMerito(ctxCancel, pid, merito.FaseRemunerada, "RD-1", "aprob1")
	_, _ = alm.PublicarMerito(ctxCancel, pid, merito.FaseRemunerada, "comite1")
	_, _ = alm.ObtenerPrograma(ctxCancel, pid, merito.FaseRemunerada, false)
	_, _ = alm.GuardarSalas(ctxCancel, pid, merito.FaseRemunerada, salas, "admin1")
	_, _ = alm.AprobarSalas(ctxCancel, pid, merito.FaseRemunerada, "RD-1", "aprob1")
	_, _ = alm.PublicarSalas(ctxCancel, pid, merito.FaseRemunerada, "comite1")
	_, _ = alm.ListarConductores(ctxCancel)
	_, _ = alm.ObtenerMiMerito(ctxCancel, pid, merito.FaseRemunerada, "post1")
	_, _ = alm.ObtenerPublicacionPublica(ctxCancel, pid, merito.FaseRemunerada, "")
}
