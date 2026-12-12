package casosdeuso

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
)

var errFalla = errors.New("falla")

// mundo es una base en memoria que implementa todos los puertos; fallas[metodo] hace fallar ese método.
type mundo struct {
	p          *proceso.Proceso
	comps      []proceso.Comparacion
	ultima     int
	desbloq    map[proceso.Elemento]bool
	copia      []byte
	errCopia   error
	cierre     int
	huellas    map[proceso.Elemento]integridad.HuellaCierre
	canonicos  map[proceso.Elemento]string
	archivo    map[proceso.Elemento]string
	incidentes map[string]*integridad.Incidente
	avisos     []string
	filas      []*publicacion.Fila
	auditorias []auditoria.Entrada
	insertadas int
	turno      bool
	ids        []string
	fallas     map[string]bool
	errArchivo error
	snapRoto   bool
	adjs       bool
}

func (m *mundo) f(metodo string) error {
	if m.fallas[metodo] {
		return fmt.Errorf("%s: %w", metodo, errFalla)
	}
	return nil
}

// Lectura
func (m *mundo) Proceso(context.Context, string) (*proceso.Proceso, error) {
	if err := m.f("Proceso"); err != nil {
		return nil, err
	}
	c := *m.p
	return &c, nil
}
func (m *mundo) Recalcular(context.Context, string) ([]proceso.Comparacion, error) {
	return m.comps, m.f("Recalcular")
}
func (m *mundo) UltimaSecuenciaPublicada(context.Context, string) (int, error) {
	return m.ultima, m.f("Ultima")
}
func (m *mundo) Desbloqueado(_ context.Context, _ *proceso.Proceso, e proceso.Elemento) (bool, error) {
	return m.desbloq[e], m.f("Desbloqueado")
}

func (m *mundo) Incidente(_ context.Context, id string) (*integridad.Incidente, error) {
	return m.incidentes[id], m.f("Incidente")
}
func (m *mundo) Incidentes(context.Context, string) ([]*integridad.Incidente, error) {
	var out []*integridad.Incidente
	for _, i := range m.incidentes {
		out = append(out, i)
	}
	return out, m.f("Incidentes")
}
func (m *mundo) Avisos(context.Context, string, []string, bool) ([]integridad.Aviso, error) {
	return nil, m.f("Avisos")
}
func (m *mundo) MarcarLeido(context.Context, string, string, []string) error {
	return m.f("MarcarLeido")
}

// CopiaPublica
func (m *mundo) Leer(context.Context, string) ([]byte, error) { return m.copia, m.errCopia }

// Turno
func (m *mundo) Ejecutar(ctx context.Context, fn func(ids []string) error) (bool, error) {
	if err := m.f("Turno"); err != nil {
		return false, err
	}
	if !m.turno {
		return false, nil
	}
	return true, fn(m.ids)
}

// UnidadDeTrabajo
type ut struct{ m *mundo }

func (u ut) Ejecutar(_ context.Context, fn func(Repositorios) error) error {
	m := u.m
	return fn(Repositorios{Incidentes: incs{m}, Procesos: procs{m}, Elementos: elems{m}, Cola: cola{m}, Auditoria: aud{m}})
}

type incs struct{ m *mundo }

func (r incs) Obtener(_ context.Context, id string) (*integridad.Incidente, error) {
	return r.m.incidentes[id], r.m.f("Obtener")
}
func (r incs) Bloquear(_ context.Context, id string) (*integridad.Bloqueado, error) {
	if err := r.m.f("BloquearInc"); err != nil {
		return nil, err
	}
	i := r.m.incidentes[id]
	if i == nil {
		return nil, nil
	}
	return &integridad.Bloqueado{ID: i.ID, ProcesoID: i.ProcesoID, Estado: i.Estado, Elementos: i.Elementos}, nil
}
func (r incs) UltimoDe(context.Context, string) (string, error) { return "ultimo", r.m.f("UltimoDe") }
func (r incs) Insertar(_ context.Context, procesoID, origen string, elementos []string, _ string, hay bool, _ []byte,
	informe integridad.InformeImpacto) (string, error) {
	if err := r.m.f("Insertar"); err != nil {
		return "", err
	}
	r.m.insertadas++
	id := fmt.Sprintf("inc-%d", r.m.insertadas)
	r.m.incidentes[id] = &integridad.Incidente{ID: id, ProcesoID: procesoID, Origen: origen, Elementos: elementos,
		Estado: integridad.Abierto, HayAdjudicaciones: hay, InformeImpacto: informe}
	return id, nil
}
func (r incs) Avisar(_ context.Context, rol, _, _, _ string) error {
	r.m.avisos = append(r.m.avisos, rol)
	return r.m.f("Avisar")
}
func (r incs) Esperar(_ context.Context, id string, _ bool) error {
	if err := r.m.f("Esperar"); err != nil {
		return err
	}
	r.m.incidentes[id].Estado = integridad.EsperandoResolucion
	return nil
}
func (r incs) MarcarRestaurado(_ context.Context, id, fuente, _ string) error {
	if err := r.m.f("MarcarRestaurado"); err != nil {
		return err
	}
	r.m.incidentes[id].Estado, r.m.incidentes[id].FuenteRestauracion = integridad.Restaurado, &fuente
	return nil
}
func (r incs) Resolver(_ context.Context, id, numero, _, _ string) error {
	if err := r.m.f("Resolver"); err != nil {
		return err
	}
	r.m.incidentes[id].Estado, r.m.incidentes[id].ResolucionNumero = integridad.Resuelto, &numero
	return nil
}

type procs struct{ m *mundo }

func (r procs) Bloquear(context.Context, string) (*proceso.Proceso, error) {
	if err := r.m.f("BloquearProc"); err != nil {
		return nil, err
	}
	return r.m.p, nil
}
func (r procs) Comprometer(context.Context, string) error {
	if err := r.m.f("Comprometer"); err != nil {
		return err
	}
	r.m.p.Estado = proceso.IntegridadComprometida
	return nil
}
func (r procs) VolverAlEstadoPrevio(context.Context, string) (string, error) {
	if err := r.m.f("Volver"); err != nil {
		return "", err
	}
	r.m.p.Estado = proceso.ListoParaConvocar
	return r.m.p.Estado, nil
}
func (r procs) UltimoCierre(context.Context, string) (int, map[proceso.Elemento]integridad.HuellaCierre, error) {
	cp := map[proceso.Elemento]integridad.HuellaCierre{}
	for k, v := range r.m.huellas {
		cp[k] = v
	}
	return r.m.cierre, cp, r.m.f("UltimoCierre")
}
func (r procs) InsertarHuella(context.Context, string, int, proceso.Elemento, integridad.HuellaCierre, string, string) error {
	return r.m.f("InsertarHuella")
}

type elems struct{ m *mundo }

func (r elems) Canonico(_ context.Context, e proceso.Elemento, _ string) (string, error) {
	return r.m.canonicos[e], r.m.f("Canonico")
}
func (r elems) CanonicoArchivo(_ context.Context, e proceso.Elemento, _ string) (string, error) {
	if r.m.errArchivo != nil {
		return "", r.m.errArchivo
	}
	t, ok := r.m.archivo[e]
	if !ok {
		return "", proceso.ErrFuenteNoValida
	}
	return t, nil
}
func (r elems) Restaurar(context.Context, proceso.Elemento, *proceso.Proceso, string, string, string, string) (string, error) {
	return "restaurada", r.m.f("Restaurar")
}
func (r elems) Snapshot(c string) ([]byte, error) {
	if err := r.m.f("Snapshot"); err != nil {
		return nil, err
	}
	return []byte(c), nil
}
func (r elems) LeerSnapshot(b []byte) (string, error) {
	if r.m.snapRoto {
		return "", errFalla
	}
	return string(b), nil
}

type cola struct{ m *mundo }

func (c cola) Ultima(context.Context, string) (int, *string, error) { return len(c.m.filas), nil, nil }
func (c cola) Insertar(_ context.Context, _ string, f *publicacion.Fila) error {
	if err := c.m.f("Cola"); err != nil {
		return err
	}
	c.m.filas = append(c.m.filas, f)
	return nil
}

type aud struct{ m *mundo }

func (a aud) Registrar(_ context.Context, e auditoria.Entrada) error {
	if err := a.m.f("Auditar"); err != nil {
		return err
	}
	a.m.auditorias = append(a.m.auditorias, e)
	return nil
}

type adjudicaciones struct{ m *mundo }

func (a adjudicaciones) HayAdjudicaciones(context.Context, string) (bool, error) {
	return a.m.adjs, a.m.f("Hay")
}
func (a adjudicaciones) DependientesDe(context.Context, string, []proceso.Cambio) ([]string, error) {
	return []string{"ADJ-1"}, a.m.f("Dependientes")
}

var (
	congelado = proceso.CanonicoOferta([]proceso.PlazaCanon{{InstitucionID: "DIRESA-AYACUCHO", CodigoRenipress: "00003372", Ubigeo: "050101", ProfesionCodigo: "MEDICINA", Modalidad: "REMUNERADA", GradoDificultad: "GD-3", Cantidad: 1}})
	alterado  = proceso.CanonicoOferta([]proceso.PlazaCanon{{InstitucionID: "DIRESA-AYACUCHO", CodigoRenipress: "00003372", Ubigeo: "050101", ProfesionCodigo: "MEDICINA", Modalidad: "REMUNERADA", GradoDificultad: "GD-3", Cantidad: 9}})
)

// nuevoMundo: proceso cerrado cuya oferta fue alterada en la base.
func nuevoMundo() *mundo {
	h := proceso.Huella(congelado)
	return &mundo{
		p: &proceso.Proceso{ID: "p1", Anio: 2026, Periodo: "II", Estado: proceso.ListoParaConvocar},
		comps: []proceso.Comparacion{
			{Elemento: proceso.ElementoConfiguracion, Guardada: "c", Recalculada: "c", Coincide: true},
			{Elemento: proceso.ElementoOferta, Guardada: h, Recalculada: "otra", Coincide: false},
		},
		cierre: 1,
		huellas: map[proceso.Elemento]integridad.HuellaCierre{
			proceso.ElementoConfiguracion: {VersionID: "vc", Valor: "c", Snapshot: []byte("c")},
			proceso.ElementoOferta:        {VersionID: "vo", Valor: h, Snapshot: []byte(congelado)},
		},
		canonicos:  map[proceso.Elemento]string{proceso.ElementoOferta: alterado},
		archivo:    map[proceso.Elemento]string{},
		incidentes: map[string]*integridad.Incidente{},
		desbloq:    map[proceso.Elemento]bool{},
		fallas:     map[string]bool{},
	}
}

func firmante() *publicacion.Firmante {
	s := sha256.Sum256([]byte("semilla"))
	return publicacion.NuevoFirmante(ed25519.NewKeyFromSeed(s[:]))
}

func servicio(m *mundo) *Servicio {
	return &Servicio{UT: ut{m}, Lectura: m, Turno: m, Publico: m, Firmante: firmante(), Adjudicaciones: adjudicaciones{m}}
}

func codigo(err error) string {
	var r *proceso.Rechazo
	if errors.As(err, &r) {
		return r.Codigo
	}
	return ""
}

var ctx = context.Background()

// FR-073, RN-045: una huella distinta abre el incidente, bloquea, avisa, encola y audita.
func TestVerificarAbreIncidente(t *testing.T) {
	m := nuevoMundo()
	s := servicio(m)
	res, id, err := s.Verificar(ctx, "p1", integridad.OrigenManual, auditoria.Entrada{Usuario: "aud", Rol: "auditor"})
	if err != nil || id == nil || len(res) != 2 || res[1].Coincide {
		t.Fatalf("%v %v %v", res, id, err)
	}
	inc := m.incidentes[*id]
	if m.p.Estado != proceso.IntegridadComprometida || len(m.avisos) != 2 || len(m.filas) != 1 ||
		m.filas[0].Tipo != publicacion.TipoIncidente || len(m.auditorias) != 1 || len(inc.InformeImpacto.RegistrosAlterados) == 0 {
		t.Fatalf("estado %s avisos %v filas %d auditorias %d informe %+v", m.p.Estado, m.avisos, len(m.filas), len(m.auditorias), inc.InformeImpacto)
	}
	if m.auditorias[0].Detalle["solicitado_por"] != "aud (auditor)" {
		t.Errorf("auditoría: %v", m.auditorias[0].Detalle)
	}
	// Ya comprometido: no abre otro.
	if _, id2, err := s.Verificar(ctx, "p1", integridad.OrigenManual, auditoria.Entrada{}); err != nil || id2 != nil {
		t.Fatalf("comprometido: %v %v", id2, err)
	}
	if id3, err := s.AbrirIncidente(ctx, "p1", "x", nil, auditoria.Entrada{}); err != nil || *id3 != "ultimo" {
		t.Fatalf("abrir con el proceso comprometido devuelve el último: %v %v", id3, err)
	}
}

// RN-047: con adjudicaciones, el informe lista las dependientes; sin firmante no se encola nada.
func TestAbrirIncidenteConAdjudicacionesSinFirmante(t *testing.T) {
	m := nuevoMundo()
	m.adjs, m.snapRoto = true, true
	s := servicio(m)
	s.Firmante = nil
	_, id, err := s.Verificar(ctx, "p1", integridad.OrigenPeriodica, auditoria.Entrada{})
	if err != nil || id == nil {
		t.Fatal(err)
	}
	inc := m.incidentes[*id]
	if !inc.HayAdjudicaciones || inc.InformeImpacto.AdjudicacionesAfectadas[0] != "ADJ-1" || len(m.filas) != 0 ||
		len(inc.InformeImpacto.RegistrosAlterados) != 0 {
		t.Fatalf("%+v filas %d", inc, len(m.filas))
	}
}

// R-22: se compara también con la copia pública; si no responde o va atrasada, solo con lo guardado.
func TestVerificarConCopiaPublica(t *testing.T) {
	m := nuevoMundo()
	m.comps = m.comps[:1]
	m.ultima = 1
	m.copia = []byte(`[{"secuencia":1,"tipo":"CIERRE","huellas":{"configuracion":"x"}}]`)
	res, id, err := servicio(m).Verificar(ctx, "p1", integridad.OrigenManual, auditoria.Entrada{})
	if err != nil || id == nil || res[0].Publicada == nil || res[0].Coincide {
		t.Fatalf("publicada distinta: %+v %v %v", res, id, err)
	}
	for nombre, cambiar := range map[string]func(*mundo){
		"sin respuesta": func(m *mundo) { m.errCopia = errFalla },
		"atrasada":      func(m *mundo) { m.ultima = 2 },
		"sin filas":     func(m *mundo) { m.ultima = 0 },
	} {
		m := nuevoMundo()
		m.comps, m.ultima, m.copia = m.comps[:1], 1, []byte(`[{"secuencia":1,"tipo":"CIERRE","huellas":{"configuracion":"x"}}]`)
		cambiar(m)
		if res, id, err := servicio(m).Verificar(ctx, "p1", integridad.OrigenManual, auditoria.Entrada{}); err != nil || id != nil || res[0].Publicada != nil {
			t.Errorf("%s: %+v %v %v", nombre, res, id, err)
		}
	}
	m = nuevoMundo()
	m.comps = m.comps[:1]
	s := servicio(m)
	s.Publico = nil
	if _, id, err := s.Verificar(ctx, "p1", integridad.OrigenManual, auditoria.Entrada{}); err != nil || id != nil {
		t.Fatalf("sin copia pública: %v %v", id, err)
	}
}

// RN-052: en corrección no se verifican los elementos desbloqueados.
func TestVerificarEnCorreccion(t *testing.T) {
	m := nuevoMundo()
	m.p.Estado = proceso.EnCorreccion
	m.desbloq[proceso.ElementoOferta] = true
	res, id, err := servicio(m).Verificar(ctx, "p1", integridad.OrigenManual, auditoria.Entrada{})
	if err != nil || id != nil || len(res) != 1 {
		t.Fatalf("%v %v %v", res, id, err)
	}
	m.fallas["Desbloqueado"] = true
	if _, _, err := servicio(m).Verificar(ctx, "p1", "x", auditoria.Entrada{}); err == nil {
		t.Fatal("la falla debía propagarse")
	}
}

func TestVerificarPropagaFallas(t *testing.T) {
	for _, metodo := range []string{"Proceso", "Recalcular", "Ultima", "BloquearProc", "UltimoCierre", "Canonico", "Hay",
		"Dependientes", "Snapshot", "Insertar", "Comprometer", "Avisar", "Cola", "Auditar"} {
		m := nuevoMundo()
		m.adjs, m.ultima = true, 1
		m.fallas[metodo] = true
		if _, _, err := servicio(m).Verificar(ctx, "p1", "x", auditoria.Entrada{}); !errors.Is(err, errFalla) {
			t.Errorf("%s: %v", metodo, err)
		}
	}
	m := nuevoMundo()
	m.p.Estado = proceso.IntegridadComprometida
	m.fallas["UltimoDe"] = true
	if _, err := servicio(m).AbrirIncidente(ctx, "p1", "x", nil, auditoria.Entrada{}); !errors.Is(err, errFalla) {
		t.Error("UltimoDe")
	}
}

// abierto deja un incidente abierto sobre la oferta.
func abierto(t *testing.T, m *mundo) string {
	t.Helper()
	_, id, err := servicio(m).Verificar(ctx, "p1", integridad.OrigenManual, auditoria.Entrada{})
	if err != nil || id == nil {
		t.Fatal(err)
	}
	m.auditorias, m.filas = nil, nil
	return *id
}

var aprobador = auditoria.Entrada{Usuario: "apr", Rol: "aprobador_digep"}

// FR-075, RN-046: se restaura desde el snapshot y, si no sirve, desde el archivo original.
func TestRestaurar(t *testing.T) {
	m := nuevoMundo()
	id := abierto(t, m)
	inc, err := servicio(m).Restaurar(ctx, id, aprobador)
	if err != nil || inc.Estado != integridad.Restaurado || *inc.FuenteRestauracion != integridad.FuenteSnapshot ||
		m.p.Estado != proceso.ListoParaConvocar || m.auditorias[0].Resultado != auditoria.Permitido {
		t.Fatalf("%+v %v", inc, err)
	}
	if _, err := servicio(m).Restaurar(ctx, id, aprobador); codigo(err) != "INCIDENTE_NO_ABIERTO" {
		t.Fatalf("ya restaurado: %v", err)
	}
	m = nuevoMundo()
	id = abierto(t, m)
	m.snapRoto = true
	m.archivo[proceso.ElementoOferta] = congelado
	if inc, err := servicio(m).Restaurar(ctx, id, aprobador); err != nil || *inc.FuenteRestauracion != integridad.FuenteArchivoOriginal {
		t.Fatalf("archivo original: %+v %v", inc, err)
	}
}

// FR-077: con adjudicaciones o sin fuente válida, el incidente espera una resolución y responde 409.
func TestRestaurarDejaEsperando(t *testing.T) {
	m := nuevoMundo()
	id := abierto(t, m)
	m.adjs = true
	if _, err := servicio(m).Restaurar(ctx, id, aprobador); codigo(err) != "HAY_ADJUDICACIONES" ||
		m.incidentes[id].Estado != integridad.EsperandoResolucion || m.auditorias[0].Resultado != auditoria.Rechazado {
		t.Fatalf("adjudicaciones: %v", err)
	}
	m = nuevoMundo()
	id = abierto(t, m)
	m.snapRoto = true
	m.archivo[proceso.ElementoOferta] = "OTRO TEXTO"
	if _, err := servicio(m).Restaurar(ctx, id, aprobador); codigo(err) != "SIN_FUENTE_VALIDA" {
		t.Fatalf("sin fuente: %v", err)
	}
	m = nuevoMundo()
	id = abierto(t, m)
	m.snapRoto = true
	if _, err := servicio(m).Restaurar(ctx, id, aprobador); codigo(err) != "SIN_FUENTE_VALIDA" {
		t.Fatalf("sin archivo: %v", err)
	}
	m = nuevoMundo()
	id = abierto(t, m)
	m.snapRoto, m.errArchivo = true, errFalla
	if _, err := servicio(m).Restaurar(ctx, id, aprobador); !errors.Is(err, errFalla) {
		t.Fatalf("un error de la base no equivale a no tener fuente: %v", err)
	}
	if _, err := servicio(m).Restaurar(ctx, "no-existe", aprobador); codigo(err) != "NO_ENCONTRADO" {
		t.Fatalf("no existe: %v", err)
	}
}

func TestRestaurarPropagaFallas(t *testing.T) {
	for _, metodo := range []string{"BloquearInc", "BloquearProc", "Hay", "UltimoCierre", "Restaurar", "Snapshot",
		"InsertarHuella", "Volver", "MarcarRestaurado", "Auditar", "Obtener"} {
		m := nuevoMundo()
		id := abierto(t, m)
		m.fallas[metodo] = true
		if _, err := servicio(m).Restaurar(ctx, id, aprobador); !errors.Is(err, errFalla) {
			t.Errorf("%s: %v", metodo, err)
		}
	}
	m := nuevoMundo()
	id := abierto(t, m)
	m.adjs, m.fallas["Esperar"] = true, true
	if _, err := servicio(m).Restaurar(ctx, id, aprobador); !errors.Is(err, errFalla) {
		t.Errorf("Esperar: %v", err)
	}
	m = nuevoMundo()
	id = abierto(t, m)
	delete(m.incidentes, id)
	m.incidentes[id] = nil
	if _, err := servicio(m).Restaurar(ctx, id, aprobador); codigo(err) != "NO_ENCONTRADO" {
		t.Errorf("borrado: %v", err)
	}
}

// RN-047, FR-078: la resolución cierra el incidente, desbloquea el proceso y encola la fila.
func TestResolver(t *testing.T) {
	m := nuevoMundo()
	id := abierto(t, m)
	s := servicio(m)
	if _, err := s.Resolver(ctx, id, "R", "Se restauró", aprobador); codigo(err) != "DATOS_INVALIDOS" {
		t.Fatalf("datos: %v", err)
	}
	if _, err := s.Resolver(ctx, id, "RD 050-2026", "Se restauró", aprobador); codigo(err) != "INCIDENTE_NO_RESOLUBLE" {
		t.Fatalf("abierto: %v", err)
	}
	m.incidentes[id].Estado = integridad.EsperandoResolucion
	inc, err := s.Resolver(ctx, id, "RD 050-2026", "Se restauró", aprobador)
	if err != nil || inc.Estado != integridad.Resuelto || m.p.Estado != proceso.ListoParaConvocar ||
		len(m.filas) != 1 || m.filas[0].Tipo != publicacion.TipoIncidenteResuelto || !strings.Contains(string(m.filas[0].JSON), "RD 050-2026") {
		t.Fatalf("%+v %v filas %d", inc, err, len(m.filas))
	}
	// Proceso ya desbloqueado (restaurado) y sin firmante.
	m = nuevoMundo()
	id = abierto(t, m)
	m.incidentes[id].Estado = integridad.Restaurado
	m.p.Estado = proceso.ListoParaConvocar
	s = servicio(m)
	s.Firmante = nil
	if _, err := s.Resolver(ctx, id, "RD 051-2026", "Se restauró", aprobador); err != nil || len(m.filas) != 0 {
		t.Fatalf("sin firmante: %v %d", err, len(m.filas))
	}
	if _, err := s.Resolver(ctx, "no-existe", "RD 051-2026", "Se restauró", aprobador); codigo(err) != "NO_ENCONTRADO" {
		t.Fatalf("no existe: %v", err)
	}
}

func TestResolverPropagaFallas(t *testing.T) {
	for _, metodo := range []string{"BloquearInc", "BloquearProc", "Resolver", "Volver", "UltimoCierre", "Cola", "Auditar", "Obtener"} {
		m := nuevoMundo()
		id := abierto(t, m)
		m.incidentes[id].Estado = integridad.EsperandoResolucion
		m.fallas[metodo] = true
		if _, err := servicio(m).Resolver(ctx, id, "RD 050-2026", "Se restauró", aprobador); !errors.Is(err, errFalla) {
			t.Errorf("%s: %v", metodo, err)
		}
	}
}

// RN-044, FR-072: antes de un paso de no retorno, una alteración bloquea el paso con 409.
func TestVerificarAntesDe(t *testing.T) {
	m := nuevoMundo()
	err := servicio(m).VerificarAntesDe(ctx, "p1", integridad.PasoAbrirInscripcion)
	var r *proceso.Rechazo
	if !errors.As(err, &r) || r.Codigo != "INTEGRIDAD_COMPROMETIDA" || r.Extra["incidente_id"] == nil {
		t.Fatalf("alterado: %v", err)
	}
	if err := servicio(m).VerificarAntesDe(ctx, "p1", integridad.PasoAbrirInscripcion); codigo(err) != "INTEGRIDAD_COMPROMETIDA" {
		t.Fatalf("ya comprometido: %v", err)
	}
	m = nuevoMundo()
	m.comps = m.comps[:1]
	if err := servicio(m).VerificarAntesDe(ctx, "p1", integridad.PasoRecerrar); err != nil {
		t.Fatalf("íntegro: %v", err)
	}
	for _, metodo := range []string{"Proceso", "Recalcular"} {
		m := nuevoMundo()
		m.fallas[metodo] = true
		if err := servicio(m).VerificarAntesDe(ctx, "p1", "X"); !errors.Is(err, errFalla) {
			t.Errorf("%s: %v", metodo, err)
		}
	}
}

// R-22: solo la instancia con el turno verifica; un proceso que falla no detiene a los demás.
func TestVerificarTodos(t *testing.T) {
	m := nuevoMundo()
	s := servicio(m)
	if n, ok, err := s.VerificarTodos(ctx); n != 0 || ok || err != nil {
		t.Fatalf("sin turno: %d %v %v", n, ok, err)
	}
	m.turno, m.ids = true, []string{"p1"}
	if n, ok, err := s.VerificarTodos(ctx); n != 1 || !ok || err != nil || m.insertadas != 1 {
		t.Fatalf("con turno: %d %v %v", n, ok, err)
	}
	m.fallas["Proceso"] = true
	if err := s.TareaPeriodica(ctx); !errors.Is(err, errFalla) || !strings.Contains(err.Error(), "proceso p1") {
		t.Fatalf("falla de un proceso: %v", err)
	}
	m.fallas["Turno"] = true
	if _, _, err := s.VerificarTodos(ctx); !errors.Is(err, errFalla) {
		t.Fatal("falla del turno")
	}
}

func TestSinAdjudicaciones(t *testing.T) {
	var a SinAdjudicaciones
	hay, err := a.HayAdjudicaciones(ctx, "p")
	deps, err2 := a.DependientesDe(ctx, "p", nil)
	if hay || err != nil || deps != nil || err2 != nil {
		t.Fatal("SinAdjudicaciones")
	}
	if (&Servicio{}).adjudicaciones() == nil {
		t.Fatal("por defecto")
	}
}

func TestConsultas(t *testing.T) {
	m := nuevoMundo()
	id := abierto(t, m)
	s := servicio(m)
	if i, err := s.Incidente(ctx, id); err != nil || i.ID != id {
		t.Fatalf("incidente: %v %v", i, err)
	}
	if is, err := s.Incidentes(ctx, "p1"); err != nil || len(is) != 1 {
		t.Fatalf("incidentes: %v %v", is, err)
	}
	if as, err := s.Avisos(ctx, "u", nil, true); err != nil || as == nil {
		t.Fatalf("avisos nunca nil: %v %v", as, err)
	}
	if err := s.MarcarLeido(ctx, "a", "u", nil); err != nil {
		t.Fatal(err)
	}
	m.fallas["Proceso"] = true
	if _, err := s.Incidentes(ctx, "p1"); !errors.Is(err, errFalla) {
		t.Fatalf("sin proceso: %v", err)
	}
	m.fallas["Avisos"] = true
	if as, err := s.Avisos(ctx, "u", nil, true); !errors.Is(err, errFalla) || as != nil {
		t.Fatalf("falla de avisos: %v %v", as, err)
	}
}
