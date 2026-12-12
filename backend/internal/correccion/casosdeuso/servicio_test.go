package casosdeuso

import (
	"context"
	"errors"
	"testing"
	"time"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/correccion"
	"serums/backend/internal/proceso"
)

// Los casos de uso de la corrección se prueban con dobles en memoria, sin base de datos (ADR 0001).

const (
	idProceso    = "6f1d2c3b-4a59-4d3b-9a43-6c2f2b9d1e01"
	idResolucion = "res-1"
	idReapertura = "reap-1"
)

var errBase = errors.New("falla de la base")

var pdf = &correccion.Documento{Nombre: "r.pdf", Contenido: []byte("%PDF-1.7"), Tamano: 8}

// mem implementa todos los puertos; falla[op] hace fallar la operación op.
type mem struct {
	p          *proceso.Proceso
	res        *correccion.Resolucion
	usada      bool
	duplicada  bool
	doc        *DocumentoGuardado
	x          *correccion.Reapertura
	ocupada    [2]bool
	confirmada *correccion.Reapertura
	huellas    []proceso.HuellaGuardada
	vigentes   map[proceso.Elemento]string
	canon      map[string]string
	snapshot   string
	informe    []correccion.CambioDetallado
	restaurado []proceso.Elemento
	estados    []string
	auditadas  []string
	falla      map[string]error
}

func (m *mem) err(op string) error { return m.falla[op] }

func (m *mem) Ejecutar(_ context.Context, fn func(Repositorios) error) error {
	return fn(Repositorios{Resoluciones: resoluciones{m}, Reaperturas: reaperturas{m}, Procesos: procesos{m},
		Elementos: elementos{m}, Auditoria: m})
}

func (m *mem) Registrar(_ context.Context, e auditoria.Entrada) error {
	m.auditadas = append(m.auditadas, e.Accion)
	return m.err("Auditar")
}

type resoluciones struct{ *mem }

func (r resoluciones) Obtener(context.Context, string) (*correccion.Resolucion, error) {
	return r.res, r.err("ObtenerResolucion")
}
func (r resoluciones) Listar(context.Context, string) ([]*correccion.Resolucion, error) {
	return nil, r.err("ListarResoluciones")
}
func (r resoluciones) Alcance(context.Context, string) ([]proceso.Cambio, error) {
	if r.res == nil {
		return nil, r.err("Alcance")
	}
	return r.res.Alcance, r.err("Alcance")
}
func (r resoluciones) Insertar(context.Context, string, correccion.EntradaResolucion, *correccion.Documento, string, string) (string, error) {
	if r.duplicada {
		return "", ErrDuplicada
	}
	return idResolucion, r.err("InsertarResolucion")
}
func (r resoluciones) Bloquear(context.Context, string) (bool, error) {
	return r.usada, r.err("BloquearResolucion")
}
func (r resoluciones) Actualizar(context.Context, string, correccion.EntradaResolucion) error {
	if r.duplicada {
		return ErrDuplicada
	}
	return r.err("Actualizar")
}
func (r resoluciones) CambiarDocumento(context.Context, string, *correccion.Documento, string) error {
	return r.err("CambiarDocumento")
}
func (r resoluciones) ReemplazarAlcance(context.Context, string, []proceso.Cambio) error {
	return r.err("ReemplazarAlcance")
}
func (r resoluciones) Documento(context.Context, string) (*DocumentoGuardado, error) {
	return r.doc, r.err("Documento")
}

type reaperturas struct{ *mem }

func (r reaperturas) Obtener(context.Context, string, bool) (*correccion.Reapertura, error) {
	return r.x, r.err("ObtenerReapertura")
}
func (r reaperturas) Listar(context.Context, string) ([]*correccion.Reapertura, error) {
	var xs []*correccion.Reapertura
	if r.x != nil {
		xs = append(xs, r.x)
	}
	return xs, r.err("ListarReaperturas")
}
func (r reaperturas) Ocupacion(context.Context, string, string) (bool, bool, error) {
	return r.ocupada[0], r.ocupada[1], r.err("Ocupacion")
}
func (r reaperturas) Insertar(context.Context, string, string, string) (string, error) {
	return idReapertura, r.err("InsertarReapertura")
}
func (r reaperturas) Confirmar(context.Context, string, string) error { return r.err("Confirmar") }
func (r reaperturas) Rechazar(context.Context, string, string, string) error {
	return r.err("Rechazar")
}
func (r reaperturas) Cancelar(context.Context, string, string, string, *correccion.Documento) error {
	return r.err("Cancelar")
}
func (r reaperturas) Confirmada(context.Context, string) (*correccion.Reapertura, error) {
	return r.confirmada, r.err("Confirmada")
}
func (r reaperturas) GuardarInforme(_ context.Context, _ string, cs []correccion.CambioDetallado) error {
	r.informe = cs
	return r.err("GuardarInforme")
}
func (r reaperturas) Cerrar(context.Context, string) error { return r.err("Cerrar") }
func (r reaperturas) InformeGuardado(context.Context, string) ([]correccion.CambioDetallado, error) {
	return r.informe, r.err("InformeGuardado")
}
func (r reaperturas) DescartarCorreccion(context.Context, string, string, string) error {
	return r.err("Descartar")
}

type procesos struct{ *mem }

func (r procesos) Bloquear(_ context.Context, _ string, vista int) (*proceso.Proceso, error) {
	if err := r.err("BloquearProceso"); err != nil {
		return nil, err
	}
	if vista > 0 && vista != r.p.Version {
		return nil, proceso.ExigirVersionVista(vista, r.p.Version)
	}
	return r.p, nil
}
func (r procesos) Obtener(context.Context, string) (*proceso.Proceso, error) {
	return r.p, r.err("ObtenerProceso")
}
func (r procesos) CambiarEstado(_ context.Context, _ string, estado string) error {
	r.estados = append(r.estados, estado)
	return r.err("CambiarEstado")
}
func (r procesos) Huellas(context.Context, string) ([]proceso.HuellaGuardada, error) {
	return r.huellas, r.err("Huellas")
}
func (r procesos) Snapshot(context.Context, string, proceso.HuellaGuardada) (string, error) {
	return r.snapshot, r.err("Snapshot")
}

type elementos struct{ *mem }

func (r elementos) Vigente(_ context.Context, e proceso.Elemento, _ string) (string, error) {
	return r.vigentes[e], r.err("Vigente")
}
func (r elementos) Canonico(_ context.Context, _ proceso.Elemento, versionID string) (string, error) {
	return r.canon[versionID], r.err("Canonico")
}
func (r elementos) Restaurar(_ context.Context, e proceso.Elemento, _ *proceso.Proceso, _, _, _ string) error {
	r.restaurado = append(r.restaurado, e)
	return r.err("Restaurar")
}

const lineaRegla = "nota_minima|11|RM-1\n"

func nuevo() (*mem, *Servicio) {
	alcance := []proceso.Cambio{{Elemento: proceso.ElementoConfiguracion, Clave: "regla:nota_minima", Accion: "MODIFICAR"}}
	m := &mem{
		p:   &proceso.Proceso{ID: idProceso, Estado: proceso.ListoParaConvocar, Version: 5},
		res: &correccion.Resolucion{ID: idResolucion, ProcesoID: idProceso, EntradaResolucion: correccion.EntradaResolucion{Numero: "RD-001", Alcance: alcance}},
		x:   &correccion.Reapertura{ID: idReapertura, ProcesoID: idProceso, ResolucionID: idResolucion, Estado: correccion.Solicitada, SolicitadaPor: "ana", SolicitadaEn: time.Now()},
		huellas: []proceso.HuellaGuardada{{Cierre: 1, Elemento: proceso.ElementoConfiguracion, VersionID: "v1",
			Valor: proceso.Huella(lineaRegla)}},
		vigentes: map[proceso.Elemento]string{proceso.ElementoConfiguracion: "v1"},
		canon:    map[string]string{"v1": lineaRegla, "v2": "nota_minima|12|RM-1\n"},
		snapshot: lineaRegla,
		falla:    map[string]error{},
	}
	return m, &Servicio{UT: m, Antivirus: &antivirus.Simulado{}}
}

func tipo(t *testing.T, err error, codigo string) {
	t.Helper()
	r, ok := proceso.ComoRechazo(err)
	if !ok || r.Codigo != codigo {
		t.Fatalf("quiero %s, obtuve %v", codigo, err)
	}
}

func fallas(t *testing.T, m *mem, ops []string, prep func(), fn func() error) {
	t.Helper()
	for _, op := range ops {
		prep()
		m.falla = map[string]error{op: errBase}
		if err := fn(); !errors.Is(err, errBase) {
			t.Errorf("con %s: %v", op, err)
		}
	}
	m.falla = map[string]error{}
}

func entrada() correccion.EntradaResolucion {
	return correccion.EntradaResolucion{Numero: "RD-001", Fecha: "2026-11-30", Tipo: "RECTIFICACION", Motivo: "Error de digitación",
		Alcance: []proceso.Cambio{{Elemento: proceso.ElementoConfiguracion, Clave: "regla:nota_minima", Accion: "MODIFICAR"}}}
}

func TestResoluciones(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo()
	if _, err := s.Registrar(ctx, idProceso, correccion.EntradaResolucion{}, pdf, auditoria.Entrada{}); err == nil {
		t.Fatal("entrada inválida aceptada")
	}
	if _, err := s.Registrar(ctx, idProceso, entrada(), nil, auditoria.Entrada{}); err == nil {
		t.Fatal("sin documento aceptado")
	}
	if r, err := s.Registrar(ctx, idProceso, entrada(), pdf, auditoria.Entrada{}); err != nil || r.ID != idResolucion {
		t.Fatalf("registrar: %v %v", r, err)
	}
	m.duplicada = true
	_, err := s.Registrar(ctx, idProceso, entrada(), pdf, auditoria.Entrada{})
	tipo(t, err, "RESOLUCION_DUPLICADA")
	_, err = s.Actualizar(ctx, idResolucion, entrada(), nil, auditoria.Entrada{})
	tipo(t, err, "RESOLUCION_DUPLICADA")
	m.duplicada = false
	fallas(t, m, []string{"BloquearProceso", "InsertarResolucion", "Auditar", "ObtenerResolucion"}, func() {}, func() error {
		_, err := s.Registrar(ctx, idProceso, entrada(), pdf, auditoria.Entrada{})
		return err
	})

	if r, err := s.Actualizar(ctx, idResolucion, entrada(), pdf, auditoria.Entrada{}); err != nil || r == nil {
		t.Fatalf("actualizar: %v", err)
	}
	if _, err := s.Actualizar(ctx, idResolucion, correccion.EntradaResolucion{}, nil, auditoria.Entrada{}); err == nil {
		t.Fatal("actualizar inválida aceptada")
	}
	if _, err := s.Actualizar(ctx, idResolucion, entrada(), &correccion.Documento{Tamano: 1, Contenido: []byte("x")}, auditoria.Entrada{}); err == nil {
		t.Fatal("documento no PDF aceptado")
	}
	m.usada = true
	_, err = s.Actualizar(ctx, idResolucion, entrada(), nil, auditoria.Entrada{})
	tipo(t, err, "RESOLUCION_INMUTABLE")
	m.usada, m.res.Inmutable = false, true
	_, err = s.Actualizar(ctx, idResolucion, entrada(), nil, auditoria.Entrada{})
	tipo(t, err, "RESOLUCION_INMUTABLE")
	m.res.Inmutable = false
	fallas(t, m, []string{"ObtenerResolucion", "BloquearResolucion", "Actualizar", "CambiarDocumento", "ReemplazarAlcance", "Auditar"}, func() {}, func() error {
		_, err := s.Actualizar(ctx, idResolucion, entrada(), pdf, auditoria.Entrada{})
		return err
	})

	if rs, err := s.ListarResoluciones(ctx, idProceso); err != nil || rs == nil {
		t.Fatalf("listar: %v %v", rs, err)
	}
	fallas(t, m, []string{"ObtenerProceso", "ListarResoluciones"}, func() {}, func() error {
		_, err := s.ListarResoluciones(ctx, idProceso)
		return err
	})
	m.res = nil
	_, err = s.ObtenerResolucion(ctx, idResolucion)
	tipo(t, err, "NO_ENCONTRADO")
}

func TestDescargarDocumento(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo()
	_, err := s.DescargarDocumento(ctx, idResolucion, auditoria.Entrada{})
	tipo(t, err, "NO_ENCONTRADO")
	for analisis, quiero := range map[string]string{antivirus.Infectado: "ARCHIVO_INFECTADO", antivirus.Pendiente: "ARCHIVO_SIN_ANALIZAR"} {
		m.doc = &DocumentoGuardado{Analisis: analisis}
		_, err := s.DescargarDocumento(ctx, idResolucion, auditoria.Entrada{})
		tipo(t, err, quiero)
	}
	m.doc = &DocumentoGuardado{Nombre: "r.pdf", Analisis: antivirus.Limpio, Contenido: []byte("%PDF")}
	if a, err := s.DescargarDocumento(ctx, idResolucion, auditoria.Entrada{}); err != nil || a.Nombre != "r.pdf" {
		t.Fatalf("descargar: %v %v", a, err)
	}
	fallas(t, m, []string{"Documento", "Auditar"}, func() {}, func() error {
		_, err := s.DescargarDocumento(ctx, idResolucion, auditoria.Entrada{})
		return err
	})
}

func TestSolicitar(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo()
	_, err := s.Solicitar(ctx, idProceso, " ", auditoria.Entrada{})
	tipo(t, err, "RESOLUCION_REQUERIDA")
	if x, err := s.Solicitar(ctx, idProceso, idResolucion, auditoria.Entrada{}); err != nil || x.ID != idReapertura {
		t.Fatalf("solicitar: %v %v", x, err)
	}
	m.ocupada = [2]bool{true, false}
	_, err = s.Solicitar(ctx, idProceso, idResolucion, auditoria.Entrada{})
	tipo(t, err, "RESOLUCION_YA_USADA")
	m.ocupada = [2]bool{}
	m.res.ProcesoID = "otro"
	_, err = s.Solicitar(ctx, idProceso, idResolucion, auditoria.Entrada{})
	tipo(t, err, "RESOLUCION_REQUERIDA")
	m.res.ProcesoID = idProceso
	fallas(t, m, []string{"BloquearProceso", "ObtenerResolucion", "Ocupacion", "InsertarReapertura", "Auditar", "ObtenerReapertura", "Alcance", "Huellas"}, func() {}, func() error {
		_, err := s.Solicitar(ctx, idProceso, idResolucion, auditoria.Entrada{})
		return err
	})
	m.x = nil
	_, err = s.Solicitar(ctx, idProceso, idResolucion, auditoria.Entrada{})
	tipo(t, err, "NO_ENCONTRADO")
}

func TestConfirmarYRechazar(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo()
	_, err := s.Confirmar(ctx, idReapertura, 5, auditoria.Entrada{Usuario: "ana"})
	tipo(t, err, "SOLICITANTE_NO_PUEDE_CONFIRMAR")
	_, err = s.Confirmar(ctx, idReapertura, 4, auditoria.Entrada{Usuario: "luis"})
	tipo(t, err, "VERSION_DESACTUALIZADA")
	m.p.Estado = proceso.EnPreparacion
	_, err = s.Confirmar(ctx, idReapertura, 5, auditoria.Entrada{Usuario: "luis"})
	tipo(t, err, "PROCESO_NO_REABRIBLE")
	m.p.Estado = proceso.ListoParaConvocar
	if _, err := s.Confirmar(ctx, idReapertura, 5, auditoria.Entrada{Usuario: "luis"}); err != nil || m.estados[0] != proceso.EnCorreccion {
		t.Fatalf("confirmar: %v %v", err, m.estados)
	}
	fallas(t, m, []string{"ObtenerReapertura", "BloquearProceso", "Confirmar", "CambiarEstado", "Auditar"}, func() {}, func() error {
		_, err := s.Confirmar(ctx, idReapertura, 5, auditoria.Entrada{Usuario: "luis"})
		return err
	})

	_, err = s.Rechazar(ctx, idReapertura, "no", auditoria.Entrada{})
	tipo(t, err, "DATOS_INVALIDOS")
	if _, err := s.Rechazar(ctx, idReapertura, "Falta sustento", auditoria.Entrada{Usuario: "luis"}); err != nil {
		t.Fatalf("rechazar: %v", err)
	}
	fallas(t, m, []string{"ObtenerReapertura", "Rechazar", "Auditar"}, func() {}, func() error {
		_, err := s.Rechazar(ctx, idReapertura, "Falta sustento", auditoria.Entrada{Usuario: "luis"})
		return err
	})
	m.x.Estado = correccion.Confirmada
	_, err = s.Rechazar(ctx, idReapertura, "Falta sustento", auditoria.Entrada{Usuario: "luis"})
	tipo(t, err, "ESTADO_NO_PERMITIDO")
	m.x = nil
	_, err = s.Rechazar(ctx, idReapertura, "Falta sustento", auditoria.Entrada{Usuario: "luis"})
	tipo(t, err, "NO_ENCONTRADO")
}

func TestCancelar(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo()
	enCorreccion := func() {
		m.x.Estado, m.p.Estado = correccion.Confirmada, proceso.EnCorreccion
		m.vigentes[proceso.ElementoConfiguracion], m.snapshot, m.restaurado = "v2", lineaRegla, nil
	}
	_, err := s.Cancelar(ctx, idReapertura, "no", pdf, auditoria.Entrada{})
	tipo(t, err, "DATOS_INVALIDOS")
	if _, err := s.Cancelar(ctx, idReapertura, "Se cancela la corrección", nil, auditoria.Entrada{}); err == nil {
		t.Fatal("sin documento aceptado")
	}
	_, err = s.Cancelar(ctx, idReapertura, "Se cancela la corrección", pdf, auditoria.Entrada{})
	tipo(t, err, "ESTADO_NO_PERMITIDO")
	m.x.Estado = correccion.Confirmada
	_, err = s.Cancelar(ctx, idReapertura, "Se cancela la corrección", pdf, auditoria.Entrada{})
	tipo(t, err, "ESTADO_NO_PERMITIDO")

	enCorreccion()
	if _, err := s.Cancelar(ctx, idReapertura, "Se cancela la corrección", pdf, auditoria.Entrada{}); err != nil ||
		len(m.restaurado) != 1 || m.estados[len(m.estados)-1] != proceso.ListoParaConvocar {
		t.Fatalf("cancelar: %v %v %v", err, m.restaurado, m.estados)
	}
	// Lo vigente ya es lo congelado: no se restaura nada.
	enCorreccion()
	m.vigentes[proceso.ElementoConfiguracion] = "v1"
	if _, err := s.Cancelar(ctx, idReapertura, "Se cancela la corrección", pdf, auditoria.Entrada{}); err != nil || len(m.restaurado) != 0 {
		t.Fatalf("sin cambios: %v %v", err, m.restaurado)
	}
	enCorreccion()
	m.snapshot = "alterado"
	_, err = s.Cancelar(ctx, idReapertura, "Se cancela la corrección", pdf, auditoria.Entrada{})
	tipo(t, err, "SIN_FUENTE_VALIDA")
	fallas(t, m, []string{"ObtenerReapertura", "BloquearProceso", "Huellas", "Vigente", "Snapshot", "Restaurar", "Descartar", "Cancelar", "CambiarEstado", "Auditar"}, enCorreccion, func() error {
		_, err := s.Cancelar(ctx, idReapertura, "Se cancela la corrección", pdf, auditoria.Entrada{})
		return err
	})
	m.x = nil
	_, err = s.Cancelar(ctx, idReapertura, "Se cancela la corrección", pdf, auditoria.Entrada{})
	tipo(t, err, "NO_ENCONTRADO")
}

func TestRecerrarEInforme(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo()
	_, _, err := Recerrar(ctx, Repositorios{Reaperturas: reaperturas{m}}, m.p)
	tipo(t, err, "ESTADO_NO_PERMITIDO")

	r := Repositorios{Resoluciones: resoluciones{m}, Reaperturas: reaperturas{m}, Procesos: procesos{m}, Elementos: elementos{m}}
	m.confirmada = &correccion.Reapertura{ID: idReapertura, ResolucionID: idResolucion, ResolucionNumero: "RD-001"}
	// Sin cambios no coincide con el alcance (falta el cambio autorizado).
	if _, _, err := Recerrar(ctx, r, m.p); err == nil {
		t.Fatal("cierre sin el cambio del alcance aceptado")
	}
	m.vigentes[proceso.ElementoConfiguracion] = "v2"
	if id, res, err := Recerrar(ctx, r, m.p); err != nil || id != idReapertura || res != "RD-001" || len(m.informe) != 1 {
		t.Fatalf("recerrar: %s %s %v %v", id, res, err, m.informe)
	}
	fallas(t, m, []string{"Confirmada", "Alcance", "Huellas", "Canonico", "Vigente", "GuardarInforme", "Cerrar"}, func() {}, func() error {
		_, _, err := Recerrar(ctx, r, m.p)
		return err
	})
	// Un elemento sin versión vigente se compara con vacío.
	m.vigentes[proceso.ElementoConfiguracion] = ""
	if _, err := calcularInforme(ctx, r, idProceso, nil); err != nil {
		t.Fatalf("sin vigente: %v", err)
	}
	m.vigentes[proceso.ElementoConfiguracion] = "v2"

	m.x.Estado = correccion.Confirmada
	if inf, err := s.InformeDe(ctx, idReapertura, true); err != nil || !inf.CoincideConAlcance {
		t.Fatalf("informe previo: %+v %v", inf, err)
	}
	m.x.Estado = correccion.Cerrada
	if inf, err := s.InformeDe(ctx, idReapertura, false); err != nil || len(inf.Cambios) != 1 {
		t.Fatalf("informe guardado: %+v %v", inf, err)
	}
	m.informe = nil
	if inf, err := s.InformeDe(ctx, idReapertura, false); err != nil || inf.Cambios == nil {
		t.Fatalf("informe vacío: %+v %v", inf, err)
	}
	m.x.Estado = correccion.Solicitada
	_, err = s.InformeDe(ctx, idReapertura, false)
	tipo(t, err, "ESTADO_NO_PERMITIDO")
	m.x.Estado = correccion.Confirmada
	fallas(t, m, []string{"ObtenerReapertura", "Alcance"}, func() {}, func() error {
		_, err := s.InformeDe(ctx, idReapertura, false)
		return err
	})
	m.x.Estado = correccion.Cerrada
	fallas(t, m, []string{"InformeGuardado"}, func() {}, func() error {
		_, err := s.InformeDe(ctx, idReapertura, false)
		return err
	})
}

func TestListarYObtenerReaperturas(t *testing.T) {
	ctx := context.Background()
	m, s := nuevo()
	if x, err := s.ObtenerReapertura(ctx, idReapertura); err != nil || x.ElementosDesbloqueados == nil {
		t.Fatalf("obtener: %v %v", x, err)
	}
	if xs, err := s.ListarReaperturas(ctx, idProceso); err != nil || len(xs) != 1 {
		t.Fatalf("listar: %v %v", xs, err)
	}
	fallas(t, m, []string{"ObtenerProceso", "ListarReaperturas", "Alcance"}, func() {}, func() error {
		_, err := s.ListarReaperturas(ctx, idProceso)
		return err
	})
	m.x = nil
	if xs, err := s.ListarReaperturas(ctx, idProceso); err != nil || xs == nil {
		t.Fatalf("listar vacío: %v %v", xs, err)
	}
}
