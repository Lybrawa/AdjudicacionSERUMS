package casosdeuso

import (
	"context"
	"errors"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/proceso"
)

// Los casos de uso del proceso se prueban con dobles en memoria, sin base de datos (ADR 0001).

const idProceso = "6f1d2c3b-4a59-4d3b-9a43-6c2f2b9d1e01"

var errBase = errors.New("falla de la base")

// mem implementa todos los puertos; falla[op] hace fallar la operación op.
type mem struct {
	p            *proceso.Proceso
	duplicado    bool
	numero       int
	vigente      *proceso.Configuracion
	cat          proceso.Catalogo
	aprobado     bool
	incoherentes []string
	reapertura   *string
	huellas      []proceso.HuellaGuardada
	insertada    *proceso.Configuracion
	publico      bool
	auditadas    []string
	falla        map[string]error
}

func (m *mem) err(op string) error { return m.falla[op] }

func (m *mem) Insertar(_ context.Context, anio int, periodo, usuario string) (*proceso.Proceso, error) {
	if m.duplicado {
		return nil, ErrDuplicado
	}
	return &proceso.Proceso{ID: idProceso, Anio: anio, Periodo: periodo, Estado: proceso.EnPreparacion, CreadoPor: usuario}, m.err("Insertar")
}
func (m *mem) Obtener(context.Context, string) (*proceso.Proceso, error) {
	return m.p, m.err("Obtener")
}
func (m *mem) Listar(context.Context) ([]*proceso.Proceso, error) {
	return []*proceso.Proceso{m.p}, m.err("Listar")
}
func (m *mem) ClavesRegla(context.Context) ([]proceso.ClaveRegla, error) {
	return []proceso.ClaveRegla{{Clave: "X"}}, m.err("ClavesRegla")
}
func (m *mem) Hitos(context.Context) ([]proceso.HitoCatalogo, error) {
	return []proceso.HitoCatalogo{{Codigo: "H"}}, m.err("Hitos")
}
func (m *mem) Huellas(context.Context, string) ([]proceso.HuellaGuardada, error) {
	return []proceso.HuellaGuardada{{Valor: "h"}}, m.err("Huellas")
}
func (m *mem) Bloquear(context.Context, string) (*proceso.Proceso, error) {
	return m.p, m.err("Bloquear")
}
func (m *mem) ExigirModificable(_ context.Context, p *proceso.Proceso, e proceso.Elemento) error {
	if err := m.err("Modificable"); err != nil {
		return err
	}
	return proceso.ExigirModificableSegun(p, e, func() (bool, error) { return true, nil })
}
func (m *mem) ReaperturaActiva(context.Context, string) (*string, error) {
	return m.reapertura, m.err("Reapertura")
}
func (m *mem) Catalogo(context.Context) (proceso.Catalogo, error) { return m.cat, m.err("Catalogo") }
func (m *mem) NumeroVigente(context.Context, string) (int, error) { return m.numero, m.err("Numero") }
func (m *mem) InsertarVersion(_ context.Context, _ string, c *proceso.Configuracion, _ *string) error {
	c.ID, m.insertada = "conf-1", c
	return m.err("InsertarVersion")
}
func (m *mem) IncrementarVersion(_ context.Context, p *proceso.Proceso) error {
	p.Version++
	return m.err("Incrementar")
}
func (m *mem) Vigente(context.Context, string) (*proceso.Configuracion, error) {
	return m.vigente, m.err("Vigente")
}
func (m *mem) Versiones(context.Context, string) ([]*proceso.Configuracion, error) {
	var vs []*proceso.Configuracion
	if m.vigente != nil {
		vs = append(vs, m.vigente)
	}
	return vs, m.err("Versiones")
}
func (m *mem) SiguienteCierre(context.Context, string) (int, error) { return 1, m.err("Siguiente") }
func (m *mem) GuardarHuella(_ context.Context, _ string, h *proceso.HuellaGuardada, _ string) error {
	m.huellas = append(m.huellas, *h)
	return m.err("Huella")
}
func (m *mem) MarcarListo(_ context.Context, p *proceso.Proceso) error {
	p.Estado = proceso.ListoParaConvocar
	return m.err("Marcar")
}
func (m *mem) Aprobado(context.Context, proceso.Elemento, string) (bool, error) {
	return m.aprobado, m.err("Aprobado")
}
func (m *mem) Incoherencias(context.Context, string) ([]string, error) {
	return m.incoherentes, m.err("Incoherencias")
}
func (m *mem) Canonico(_ context.Context, e proceso.Elemento, _ string) (string, error) {
	return "canon-" + string(e), m.err("Canonico")
}
func (m *mem) Recerrar(context.Context, *proceso.Proceso) (string, string, error) {
	return "reap-1", "RD-001", m.err("Recerrar")
}
func (m *mem) Publicar(context.Context, *proceso.Proceso, proceso.CierreInfo, []proceso.HuellaGuardada) error {
	m.publico = true
	return m.err("Publicar")
}
func (m *mem) Registrar(_ context.Context, e auditoria.Entrada) error {
	m.auditadas = append(m.auditadas, e.Accion)
	return m.err("Auditar")
}

// elementos separa Vigente de Elementos (choca de nombre con RepositorioProcesos.Vigente).
type elementos struct{ *mem }

func (e elementos) Vigente(_ context.Context, el proceso.Elemento, _ string) (string, error) {
	return "ver-" + string(el), e.err("ElementoVigente")
}

type ut struct{ *mem }

func (u ut) Ejecutar(_ context.Context, fn func(Repositorios) error) error {
	return fn(Repositorios{Procesos: u.mem, Elementos: elementos{u.mem}, Cierre: u.mem, Auditoria: u.mem})
}

func catalogo() proceso.Catalogo {
	return proceso.Catalogo{Claves: map[string]proceso.ClaveRegla{}, Profesiones: map[string]bool{}}
}

func nuevo(estado string) (*mem, *Servicio) {
	m := &mem{p: &proceso.Proceso{ID: idProceso, Anio: 2026, Periodo: "II", Estado: estado, Version: 3},
		cat: catalogo(), aprobado: true, vigente: &proceso.Configuracion{ID: "conf-0", Numero: 1}, falla: map[string]error{}}
	return m, &Servicio{UT: ut{m}}
}

func tipo(t *testing.T, err error, codigo string) {
	t.Helper()
	r, ok := proceso.ComoRechazo(err)
	if !ok || r.Codigo != codigo {
		t.Fatalf("quiero %s, obtuve %v", codigo, err)
	}
}

func TestCrear(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo(proceso.EnPreparacion)
	if _, err := s.Crear(ctx, 2019, "I", auditoria.Entrada{}); err == nil {
		t.Fatal("año fuera de rango aceptado")
	}
	if _, err := s.Crear(ctx, 2026, "III", auditoria.Entrada{}); err == nil {
		t.Fatal("periodo inválido aceptado")
	}
	p, err := s.Crear(ctx, 2026, "II", auditoria.Entrada{Usuario: "u"})
	if err != nil || p.Nombre() != "2026-II" || m.auditadas[0] != proceso.AccionCrear {
		t.Fatalf("crear: %v %v %v", p, err, m.auditadas)
	}
	m.duplicado = true
	_, err = s.Crear(ctx, 2026, "II", auditoria.Entrada{})
	tipo(t, err, "PROCESO_DUPLICADO")
	m.duplicado, m.falla["Insertar"] = false, errBase
	if _, err := s.Crear(ctx, 2026, "II", auditoria.Entrada{}); !errors.Is(err, errBase) {
		t.Fatalf("falla al insertar: %v", err)
	}
}

func TestObtenerConfiguracionYVersiones(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo(proceso.EnPreparacion)
	if p, err := s.Obtener(ctx, idProceso); err != nil || p.ID != idProceso {
		t.Fatalf("obtener: %v %v", p, err)
	}
	c, err := s.Configuracion(ctx, idProceso)
	if err != nil || c.Faltantes == nil && !c.Completa {
		t.Fatalf("configuración: %v %v", c, err)
	}
	if vs, err := s.Versiones(ctx, idProceso); err != nil || len(vs) != 1 {
		t.Fatalf("versiones: %v %v", vs, err)
	}
	m.vigente = nil
	_, err = s.Configuracion(ctx, idProceso)
	tipo(t, err, "NO_ENCONTRADO")
	for _, op := range []string{"Obtener", "Vigente", "Versiones"} {
		m.falla = map[string]error{op: errBase}
		if _, err := s.Configuracion(ctx, idProceso); op != "Versiones" && !errors.Is(err, errBase) {
			t.Errorf("Configuracion con %s: %v", op, err)
		}
		if _, err := s.Versiones(ctx, idProceso); op != "Vigente" && !errors.Is(err, errBase) {
			t.Errorf("Versiones con %s: %v", op, err)
		}
	}
}

func TestGuardarConfiguracion(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo(proceso.EnPreparacion)
	m.numero = 1
	_, err := s.GuardarConfiguracion(ctx, idProceso, proceso.ConfiguracionEntrada{}, 0, auditoria.Entrada{})
	tipo(t, err, "VERSION_DESACTUALIZADA")

	entrada := proceso.ConfiguracionEntrada{Motivo: "Ajuste"}
	c, err := s.GuardarConfiguracion(ctx, idProceso, entrada, 1, auditoria.Entrada{Usuario: "u"})
	if err != nil || c.Numero != 2 || c.Origen != "NORMAL" || c.Reglas == nil || c.Cronograma == nil || m.p.Version != 4 {
		t.Fatalf("guardar: %+v %v", c, err)
	}

	// Una entrada que no valida se rechaza sin insertar.
	m.insertada = nil
	mala := proceso.ConfiguracionEntrada{Motivo: "x", Reglas: []proceso.Regla{{Clave: "no_existe"}}}
	if _, err := s.GuardarConfiguracion(ctx, idProceso, mala, 1, auditoria.Entrada{}); err == nil || m.insertada != nil {
		t.Fatalf("entrada inválida aceptada: %v", err)
	}

	// En corrección guarda con origen CORRECCION y la reapertura activa.
	m.p.Estado = proceso.EnCorreccion
	rid := "reap-1"
	m.reapertura = &rid
	if c, err := s.GuardarConfiguracion(ctx, idProceso, entrada, 1, auditoria.Entrada{}); err != nil || c.Origen != "CORRECCION" {
		t.Fatalf("en corrección: %+v %v", c, err)
	}

	for _, op := range []string{"Bloquear", "Modificable", "Catalogo", "Reapertura", "Numero", "InsertarVersion", "Incrementar", "Auditar"} {
		m.falla = map[string]error{op: errBase}
		if _, err := s.GuardarConfiguracion(ctx, idProceso, entrada, 1, auditoria.Entrada{}); !errors.Is(err, errBase) {
			t.Errorf("con %s: %v", op, err)
		}
	}
}

func TestPreparacion(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo(proceso.EnPreparacion)
	m.vigente, m.aprobado, m.incoherentes = nil, false, []string{"incoherente"}
	f, err := s.Preparacion(ctx, idProceso)
	if err != nil || len(f) != 4 {
		t.Fatalf("preparación: %v %v", f, err)
	}
	m.vigente, m.aprobado, m.incoherentes = &proceso.Configuracion{}, true, nil
	for _, op := range []string{"Obtener", "Vigente", "Catalogo", "Aprobado", "Incoherencias"} {
		m.falla = map[string]error{op: errBase}
		if _, err := s.Preparacion(ctx, idProceso); !errors.Is(err, errBase) {
			t.Errorf("con %s: %v", op, err)
		}
	}
}

func TestMarcarListo(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo(proceso.EnPreparacion)
	_, _, err := s.MarcarListo(ctx, idProceso, 2, auditoria.Entrada{})
	tipo(t, err, "VERSION_DESACTUALIZADA")

	m.incoherentes = []string{"x"}
	_, _, err = s.MarcarListo(ctx, idProceso, 3, auditoria.Entrada{})
	tipo(t, err, "INCOHERENTE_CON_CONFIGURACION")
	m.incoherentes, m.aprobado = nil, false
	_, _, err = s.MarcarListo(ctx, idProceso, 3, auditoria.Entrada{})
	tipo(t, err, "PROCESO_INCOMPLETO")
	m.aprobado = true

	p, hs, err := s.MarcarListo(ctx, idProceso, 3, auditoria.Entrada{Usuario: "u"})
	if err != nil || p.Estado != proceso.ListoParaConvocar || len(hs) != 3 || !m.publico || hs[0].VersionID != "ver-CONFIGURACION" {
		t.Fatalf("marcar listo: %v %v %v", p, hs, err)
	}
	_, _, err = s.MarcarListo(ctx, idProceso, 3, auditoria.Entrada{})
	tipo(t, err, "PROCESO_CONGELADO")

	// En corrección se cierra con la reapertura y la resolución.
	m.p.Estado, m.huellas = proceso.EnCorreccion, nil
	if _, hs, err := s.MarcarListo(ctx, idProceso, 3, auditoria.Entrada{}); err != nil || *hs[0].ReaperturaID != "reap-1" {
		t.Fatalf("recierre: %v %v", hs, err)
	}

	for _, op := range []string{"Bloquear", "Incoherencias", "Vigente", "Siguiente", "Recerrar", "ElementoVigente", "Canonico", "Huella", "Marcar", "Publicar", "Auditar"} {
		m.p.Estado, m.falla = proceso.EnCorreccion, map[string]error{op: errBase}
		if _, _, err := s.MarcarListo(ctx, idProceso, 3, auditoria.Entrada{}); !errors.Is(err, errBase) {
			t.Errorf("con %s: %v", op, err)
		}
	}
}

func TestConsultasDeLectura(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo(proceso.EnPreparacion)
	if ps, err := s.Listar(ctx); err != nil || len(ps) != 1 {
		t.Fatalf("listar: %v %v", ps, err)
	}
	if cs, err := s.ClavesRegla(ctx); err != nil || cs[0].Clave != "X" {
		t.Fatalf("claves: %v %v", cs, err)
	}
	if hs, err := s.HitosCatalogo(ctx); err != nil || hs[0].Codigo != "H" {
		t.Fatalf("hitos: %v %v", hs, err)
	}
	if hs, err := s.Huellas(ctx, idProceso); err != nil || hs[0].Valor != "h" {
		t.Fatalf("huellas: %v %v", hs, err)
	}
	m.falla["Obtener"] = errBase
	if _, err := s.Huellas(ctx, idProceso); err != errBase {
		t.Fatalf("huellas sin proceso: %v", err)
	}
}
