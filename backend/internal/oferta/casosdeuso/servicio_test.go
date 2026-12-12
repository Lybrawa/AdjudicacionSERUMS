package casosdeuso

import (
	"context"
	"errors"
	"strings"
	"testing"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/oferta"
	"serums/backend/internal/proceso"
)

// Los casos de uso de la oferta se prueban con dobles en memoria, sin base de datos (ADR 0001).

const (
	idProceso = "6f1d2c3b-4a59-4d3b-9a43-6c2f2b9d1e01"
	idVersion = "7a2e3d4c-5b6a-4e4c-8b54-7d3a3c0e2f02"
)

var errBase = errors.New("falla de la base")

type ofertaMem struct {
	version    *oferta.Version
	vigente    *oferta.Version
	versiones  []*oferta.Version
	insertada  *NuevaVersion
	plazas     []oferta.Plaza
	parciales  []oferta.Plaza
	fuera      []string
	filtro     string
	conTotales int
	falla      map[string]error
}

func (o *ofertaMem) Version(context.Context, string, string, bool) (*oferta.Version, error) {
	return o.version, o.falla["Version"]
}
func (o *ofertaMem) Vigente(context.Context, string, string) (*oferta.Version, error) {
	return o.vigente, o.falla["Vigente"]
}
func (o *ofertaMem) Versiones(context.Context, string, string) ([]*oferta.Version, error) {
	return o.versiones, o.falla["Versiones"]
}
func (o *ofertaMem) Totales(_ context.Context, vs []*oferta.Version) error {
	o.conTotales += len(vs)
	return o.falla["Totales"]
}
func (o *ofertaMem) Insertar(_ context.Context, nv NuevaVersion, plazas []oferta.Plaza) (*oferta.Version, error) {
	o.insertada, o.plazas = &nv, plazas
	return &oferta.Version{ID: idVersion, Numero: 3, Ambito: nv.Ambito, Estado: oferta.EstadoBorrador,
		Totales: oferta.TotalesDePlazas(plazas)}, o.falla["Insertar"]
}
func (o *ofertaMem) Aprobar(_ context.Context, _ string, usuario, resolucion string) (*oferta.Version, error) {
	v := *o.version
	v.Estado, v.AprobadoPor, v.Resolucion = oferta.EstadoAprobada, &usuario, &resolucion
	return &v, o.falla["Aprobar"]
}
func (o *ofertaMem) Devolver(_ context.Context, _ string, obs string) (*oferta.Version, error) {
	v := *o.version
	v.Estado, v.Observaciones = oferta.EstadoDevuelta, &obs
	return &v, o.falla["Devolver"]
}
func (o *ofertaMem) Plazas(_ context.Context, _, _, institucion string, _, _ int) ([]oferta.PlazaDetalle, int, error) {
	o.filtro = institucion
	return []oferta.PlazaDetalle{{InstitucionID: institucion}}, 1, o.falla["Plazas"]
}
func (o *ofertaMem) Avance(context.Context, string) ([]oferta.AvanceInstitucion, error) {
	return []oferta.AvanceInstitucion{{InstitucionID: "ESSALUD"}}, o.falla["Avance"]
}
func (o *ofertaMem) PlazasParciales(context.Context, string) ([]oferta.Plaza, error) {
	return o.parciales, o.falla["Parciales"]
}
func (o *ofertaMem) InstitucionesFuera(context.Context, []string) ([]string, error) {
	return o.fuera, o.falla["Fuera"]
}
func (o *ofertaMem) Catalogo(context.Context) (*oferta.Catalogo, error) {
	c := oferta.NuevoCatalogo()
	c.AgregarInstitucion("DIRESA-AYACUCHO")
	c.AgregarInstitucion("ESSALUD")
	c.AgregarUbigeo("050101", "AYACUCHO", "HUAMANGA", "AYACUCHO")
	c.AgregarEstablecimiento("00003372", "050101", "DIRESA-AYACUCHO")
	c.AgregarProfesion("MEDICINA", "Medicina Humana")
	return c, o.falla["Catalogo"]
}

type procesosMem struct {
	p          *proceso.Proceso
	admitidas  []string
	reapertura *string
	falla      map[string]error
}

func (p *procesosMem) Bloquear(context.Context, string) (*proceso.Proceso, error) {
	return p.p, p.falla["Bloquear"]
}
func (p *procesosMem) ExigirModificable(context.Context, *proceso.Proceso) error {
	return p.falla["Modificable"]
}
func (p *procesosMem) ReaperturaActiva(context.Context, string) (*string, error) {
	return p.reapertura, p.falla["Reapertura"]
}
func (p *procesosMem) IncrementarVersion(_ context.Context, pr *proceso.Proceso) error {
	pr.Version++
	return p.falla["Incrementar"]
}
func (p *procesosMem) ProfesionesAdmitidas(context.Context, string) ([]string, error) {
	return p.admitidas, p.falla["Admitidas"]
}

type cargasMem struct {
	registradas []*carga.Carga
	errores     []carga.ErrorFila
	aprobada    string
	falla       map[string]error
}

func (c *cargasMem) Registrar(_ context.Context, k *carga.Carga, errores []carga.ErrorFila) error {
	k.ID = "carga-1"
	c.registradas, c.errores = append(c.registradas, k), errores
	return c.falla["Registrar"]
}
func (c *cargasMem) Aprobar(_ context.Context, id string) error {
	c.aprobada = id
	return c.falla["Aprobar"]
}

type auditorMem struct {
	entradas []auditoria.Entrada
	falla    error
}

func (a *auditorMem) Registrar(_ context.Context, e auditoria.Entrada) error {
	a.entradas = append(a.entradas, e)
	return a.falla
}

type utMem struct {
	r     Repositorios
	falla error
}

func (u *utMem) Ejecutar(_ context.Context, fn func(Repositorios) error) error {
	if u.falla != nil {
		return u.falla
	}
	return fn(u.r)
}

type entorno struct {
	oferta   *ofertaMem
	procesos *procesosMem
	cargas   *cargasMem
	auditor  *auditorMem
	ut       *utMem
	s        *Servicio
}

func nuevoEntorno() *entorno {
	e := &entorno{
		oferta: &ofertaMem{falla: map[string]error{}},
		procesos: &procesosMem{p: &proceso.Proceso{ID: idProceso, Anio: 2026, Periodo: "II", Estado: "EN_PREPARACION", Version: 4},
			admitidas: []string{"MEDICINA"}, falla: map[string]error{}},
		cargas:  &cargasMem{falla: map[string]error{}},
		auditor: &auditorMem{},
	}
	e.ut = &utMem{r: Repositorios{Oferta: e.oferta, Procesos: e.procesos, Cargas: e.cargas, Auditoria: e.auditor}}
	e.s = &Servicio{UT: e.ut}
	return e
}

const filaValida = "2026-II,DIRESA-AYACUCHO,00003372,P.S. Ejemplo,AYACUCHO,HUAMANGA,AYACUCHO,MEDICINA,REMUNERADA,GD-3,2"

func archivo(filas ...string) []byte {
	return []byte(strings.Join(oferta.Columnas, ",") + "\n" + strings.Join(filas, "\n") + "\n")
}

func entrada(contenido []byte) Entrada {
	return Entrada{ProcesoID: idProceso, VersionVista: 4, NombreArchivo: "oferta.csv", Contenido: contenido,
		Tamano: int64(len(contenido)), Auditoria: auditoria.Entrada{Usuario: "admin"}}
}

func codigoDe(t *testing.T, err error) string {
	t.Helper()
	r, ok := proceso.ComoRechazo(err)
	if !ok {
		t.Fatalf("se esperaba un rechazo, llegó %v", err)
	}
	return r.Codigo
}

func TestCargarCreaLaVersionBorrador(t *testing.T) {
	e := nuevoEntorno()
	res, err := e.s.Cargar(context.Background(), entrada(archivo(filaValida)))
	if err != nil {
		t.Fatal(err)
	}
	if !res.Aceptada() || *res.VersionID != idVersion || res.Totales.(*oferta.Totales).Total != 2 {
		t.Fatalf("resultado: %+v", res)
	}
	if nv := e.oferta.insertada; nv.Ambito != oferta.AmbitoNacional || nv.Origen != "NORMAL" || nv.CargaID != "carga-1" || len(e.oferta.plazas) != 1 {
		t.Fatalf("versión nueva: %+v", nv)
	}
	if e.procesos.p.Version != 5 || e.auditor.entradas[0].Resultado != auditoria.Permitido || e.auditor.entradas[0].Accion != oferta.AccionCargar {
		t.Fatalf("auditoría: %+v", e.auditor.entradas)
	}
}

func TestCargaDeInstitucionEnCorreccion(t *testing.T) {
	e := nuevoEntorno()
	reap := "reapertura-1"
	e.procesos.p.Estado, e.procesos.reapertura = proceso.EnCorreccion, &reap
	in := entrada(archivo(filaValida))
	in.Institucion = "DIRESA-AYACUCHO"
	llamado := false
	GanchoAntesDeInsertar = func() { llamado = true }
	t.Cleanup(func() { GanchoAntesDeInsertar = nil })
	if _, err := e.s.Cargar(context.Background(), in); err != nil {
		t.Fatal(err)
	}
	if nv := e.oferta.insertada; nv.Ambito != "DIRESA-AYACUCHO" || nv.Origen != "CORRECCION" || *nv.Reapertura != reap || !llamado {
		t.Fatalf("carga parcial: %+v %v", nv, llamado)
	}
	if e.cargas.registradas[0].ReaperturaID != reap || e.cargas.registradas[0].InstitucionID != "DIRESA-AYACUCHO" {
		t.Fatalf("carga: %+v", e.cargas.registradas[0])
	}
	// Una fila de otra institución se marca INSTITUCION_AJENA (RN-008).
	e = nuevoEntorno()
	in.Contenido = archivo(strings.Replace(filaValida, "DIRESA-AYACUCHO", "ESSALUD", 1))
	res, err := e.s.Cargar(context.Background(), in)
	if err != nil || res.Aceptada() {
		t.Fatalf("institución ajena: %+v %v", res, err)
	}
	ajena := false
	for _, x := range e.cargas.errores {
		ajena = ajena || x.Codigo == "INSTITUCION_AJENA"
	}
	if !ajena {
		t.Errorf("errores: %+v", e.cargas.errores)
	}
}

func TestRechazosDelControl(t *testing.T) {
	casos := []struct {
		nombre    string
		preparar  func(*entorno, *Entrada)
		codigo    string
		registrar bool
	}{
		{"versión vista", func(_ *entorno, in *Entrada) { in.VersionVista = 3 }, "VERSION_DESACTUALIZADA", true},
		{"sin profesiones", func(e *entorno, _ *Entrada) { e.procesos.admitidas = nil }, "CONFIGURACION_INCOMPLETA", true},
		{"muy grande", func(_ *entorno, in *Entrada) { in.Contenido = nil }, "ARCHIVO_DEMASIADO_GRANDE", true},
		{"no modificable", func(e *entorno, _ *Entrada) {
			e.procesos.falla["Modificable"] = proceso.Conflicto("ELEMENTO_CONGELADO", "congelado")
		}, "ELEMENTO_CONGELADO", true},
		{"proceso inexistente", func(e *entorno, _ *Entrada) {
			e.procesos.falla["Bloquear"] = proceso.NoEncontrado("NO_ENCONTRADO", "no existe")
		}, "NO_ENCONTRADO", false},
	}
	for _, c := range casos {
		e := nuevoEntorno()
		in := entrada(archivo(filaValida))
		c.preparar(e, &in)
		_, err := e.s.Cargar(context.Background(), in)
		if got := codigoDe(t, err); got != c.codigo {
			t.Errorf("%s: código %q", c.nombre, got)
		}
		if registro := len(e.cargas.registradas) == 1; registro != c.registrar {
			t.Errorf("%s: carga registrada %v", c.nombre, registro)
		} else if registro && e.cargas.registradas[0].Estado != carga.EstadoRechazada {
			t.Errorf("%s: estado %q", c.nombre, e.cargas.registradas[0].Estado)
		}
	}
}

type escanerFijo struct{ r antivirus.Resultado }

func (e escanerFijo) Analizar(context.Context, []byte) (antivirus.Resultado, error) { return e.r, nil }

func TestRechazosDelContenido(t *testing.T) {
	casos := []struct {
		nombre   string
		preparar func(*entorno, *Entrada)
		estado   string
	}{
		{"infectado", func(e *entorno, _ *Entrada) {
			e.s.Antivirus = escanerFijo{antivirus.Resultado{Infectado: true, Firma: "Eicar"}}
		}, carga.EstadoRechazada},
		{"encabezados", func(_ *entorno, in *Entrada) { in.Contenido = []byte("a,b\n1,2\n") }, carga.EstadoRechazada},
		{"validación", func(_ *entorno, in *Entrada) {
			in.Contenido = archivo(strings.Replace(filaValida, "REMUNERADA", "OTRA", 1))
		}, carga.EstadoConErrores},
	}
	for _, c := range casos {
		e := nuevoEntorno()
		in := entrada(archivo(filaValida))
		c.preparar(e, &in)
		res, err := e.s.Cargar(context.Background(), in)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if res.Aceptada() || res.Estado != c.estado || e.oferta.insertada != nil {
			t.Errorf("%s: %+v", c.nombre, res)
		}
		if len(e.auditor.entradas) != 1 || e.auditor.entradas[0].Resultado != auditoria.Rechazado {
			t.Errorf("%s: auditoría %+v", c.nombre, e.auditor.entradas)
		}
	}
}

func TestCargarPropagaFallas(t *testing.T) {
	fallas := []func(*entorno){
		func(e *entorno) { e.procesos.falla["Admitidas"] = errBase },
		func(e *entorno) { e.oferta.falla["Catalogo"] = errBase },
		func(e *entorno) { e.oferta.falla["Insertar"] = errBase },
		func(e *entorno) { e.procesos.falla["Incrementar"] = errBase },
		func(e *entorno) { e.auditor.falla = errBase },
		func(e *entorno) { e.cargas.falla["Registrar"] = errBase },
		func(e *entorno) { e.ut.falla = errBase },
		func(e *entorno) {
			e.procesos.p.Estado = proceso.EnCorreccion
			e.procesos.falla["Reapertura"] = errBase
		},
	}
	for i, f := range fallas {
		e := nuevoEntorno()
		f(e)
		if _, err := e.s.Cargar(context.Background(), entrada(archivo(filaValida))); !errors.Is(err, errBase) {
			t.Errorf("falla %d: %v", i, err)
		}
	}
	e := nuevoEntorno()
	e.cargas.falla["Registrar"] = errBase
	if _, err := e.s.Cargar(context.Background(), entrada([]byte("a,b\n"))); !errors.Is(err, errBase) {
		t.Errorf("registro con errores: %v", err)
	}
	e = nuevoEntorno()
	e.cargas.falla["Registrar"] = errBase
	in := entrada(archivo(filaValida))
	in.VersionVista = 1
	if _, err := e.s.Cargar(context.Background(), in); !errors.Is(err, errBase) {
		t.Errorf("registro del rechazo: %v", err)
	}
}

func borrador() *oferta.Version {
	c := "carga-7"
	return &oferta.Version{ID: idVersion, Numero: 2, Ambito: oferta.AmbitoNacional, Estado: oferta.EstadoBorrador,
		CreadoPor: "admin", CargaID: &c}
}

func TestAprobar(t *testing.T) {
	ctx := context.Background()
	e := nuevoEntorno()
	e.oferta.version = borrador()
	v, err := e.s.Aprobar(ctx, idProceso, idVersion, " RD 001-2026 ", auditoria.Entrada{Usuario: "aprobador"})
	if err != nil {
		t.Fatal(err)
	}
	if v.Estado != oferta.EstadoAprobada || *v.Resolucion != "RD 001-2026" || e.cargas.aprobada != "carga-7" || e.oferta.conTotales != 1 {
		t.Fatalf("aprobación: %+v", v)
	}
	if a := e.auditor.entradas[0]; a.Accion != oferta.AccionAprobar || a.Detalle["resolucion"] != "RD 001-2026" || a.Detalle["numero"] != 2 {
		t.Fatalf("auditoría: %+v", a)
	}
	// Una versión consolidada no tiene carga que aprobar.
	e = nuevoEntorno()
	e.oferta.version = borrador()
	e.oferta.version.CargaID = nil
	if _, err := e.s.Aprobar(ctx, idProceso, idVersion, "RD 002", auditoria.Entrada{Usuario: "aprobador"}); err != nil || e.cargas.aprobada != "" {
		t.Fatalf("consolidada: %v", err)
	}
	casos := []struct {
		nombre string
		prep   func(*entorno)
		res    string
		quiere string
	}{
		{"autor", func(e *entorno) { e.oferta.version = borrador() }, "RD 001", "AUTOR_NO_PUEDE_APROBAR"},
		{"resolución", func(e *entorno) { e.oferta.version = borrador() }, "RD", "DATOS_INVALIDOS"},
		{"no borrador", func(e *entorno) {
			e.oferta.version = borrador()
			e.oferta.version.Estado = oferta.EstadoAprobada
		}, "RD 001", "VERSION_NO_BORRADOR"},
		{"inexistente", func(*entorno) {}, "RD 001", "NO_ENCONTRADO"},
	}
	for _, c := range casos {
		e := nuevoEntorno()
		c.prep(e)
		if _, err := e.s.Aprobar(ctx, idProceso, idVersion, c.res, auditoria.Entrada{Usuario: "admin"}); codigoDe(t, err) != c.quiere {
			t.Errorf("%s: %v", c.nombre, err)
		}
	}
	if _, err := nuevoEntorno().s.Aprobar(ctx, idProceso, "x", "RD 001", auditoria.Entrada{}); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("id inválido: %v", err)
	}
}

func TestDevolver(t *testing.T) {
	ctx := context.Background()
	e := nuevoEntorno()
	e.oferta.version = borrador()
	v, err := e.s.Devolver(ctx, idProceso, idVersion, "  Revise Ayacucho ", auditoria.Entrada{Usuario: "aprobador"})
	if err != nil {
		t.Fatal(err)
	}
	if v.Estado != oferta.EstadoDevuelta || *v.Observaciones != "Revise Ayacucho" || e.auditor.entradas[0].Accion != oferta.AccionDevolver {
		t.Fatalf("devolución: %+v", v)
	}
	if _, err := e.s.Devolver(ctx, idProceso, idVersion, "no", auditoria.Entrada{}); codigoDe(t, err) != "DATOS_INVALIDOS" {
		t.Errorf("observaciones cortas: %v", err)
	}
}

func TestDecidirPropagaFallas(t *testing.T) {
	fallas := []func(*entorno){
		func(e *entorno) { e.procesos.falla["Bloquear"] = errBase },
		func(e *entorno) { e.procesos.falla["Modificable"] = errBase },
		func(e *entorno) { e.oferta.falla["Version"] = errBase },
		func(e *entorno) { e.oferta.falla["Aprobar"] = errBase },
		func(e *entorno) { e.cargas.falla["Aprobar"] = errBase },
		func(e *entorno) { e.procesos.falla["Incrementar"] = errBase },
		func(e *entorno) { e.auditor.falla = errBase },
		func(e *entorno) { e.oferta.falla["Totales"] = errBase },
	}
	for i, f := range fallas {
		e := nuevoEntorno()
		e.oferta.version = borrador()
		f(e)
		if _, err := e.s.Aprobar(context.Background(), idProceso, idVersion, "RD 001", auditoria.Entrada{Usuario: "aprobador"}); !errors.Is(err, errBase) {
			t.Errorf("falla %d: %v", i, err)
		}
	}
	e := nuevoEntorno()
	e.oferta.version = borrador()
	e.oferta.falla["Devolver"] = errBase
	if _, err := e.s.Devolver(context.Background(), idProceso, idVersion, "Revise Ayacucho", auditoria.Entrada{}); !errors.Is(err, errBase) {
		t.Errorf("devolver: %v", err)
	}
}

func TestConsolidar(t *testing.T) {
	ctx := context.Background()
	e := nuevoEntorno()
	e.oferta.parciales = []oferta.Plaza{{InstitucionID: "DIRESA", Cantidad: 2}, {InstitucionID: "ESSALUD", Cantidad: 1}}
	e.oferta.fuera = []string{"MINSA"}
	c, err := e.s.Consolidar(ctx, idProceso, 4, auditoria.Entrada{Usuario: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	if c.Ambito != oferta.AmbitoNacional || c.Totales.Total != 3 || c.InstitucionesSinCarga[0] != "MINSA" || e.oferta.insertada.CargaID != "" {
		t.Fatalf("consolidada: %+v", c)
	}
	if a := e.auditor.entradas[0]; a.Accion != oferta.AccionConsolidar || a.Detalle["instituciones_sin_carga"] != 1 || a.Resultado != auditoria.Permitido {
		t.Fatalf("auditoría: %+v", a)
	}
	if _, err := nuevoEntorno().s.Consolidar(ctx, idProceso, 4, auditoria.Entrada{}); codigoDe(t, err) != "SIN_CARGAS_INSTITUCION" {
		t.Errorf("sin cargas: %v", err)
	}
	if _, err := nuevoEntorno().s.Consolidar(ctx, idProceso, 2, auditoria.Entrada{}); codigoDe(t, err) != "VERSION_DESACTUALIZADA" {
		t.Errorf("versión vista: %v", err)
	}
	reap := "reapertura-1"
	e = nuevoEntorno()
	e.procesos.p.Estado, e.procesos.reapertura = proceso.EnCorreccion, &reap
	e.oferta.parciales = []oferta.Plaza{{InstitucionID: "DIRESA"}}
	if _, err := e.s.Consolidar(ctx, idProceso, 4, auditoria.Entrada{}); err != nil || e.oferta.insertada.Origen != "CORRECCION" {
		t.Errorf("en corrección: %v %+v", err, e.oferta.insertada)
	}
	fallas := []func(*entorno){
		func(e *entorno) { e.oferta.falla["Parciales"] = errBase },
		func(e *entorno) { e.oferta.falla["Insertar"] = errBase },
		func(e *entorno) { e.oferta.falla["Fuera"] = errBase },
		func(e *entorno) { e.procesos.falla["Incrementar"] = errBase },
		func(e *entorno) { e.auditor.falla = errBase },
		func(e *entorno) {
			e.procesos.p.Estado = proceso.EnCorreccion
			e.procesos.falla["Reapertura"] = errBase
		},
	}
	for i, f := range fallas {
		e := nuevoEntorno()
		e.oferta.parciales = []oferta.Plaza{{InstitucionID: "DIRESA"}}
		f(e)
		if _, err := e.s.Consolidar(ctx, idProceso, 4, auditoria.Entrada{}); !errors.Is(err, errBase) {
			t.Errorf("falla %d: %v", i, err)
		}
	}
}

func TestConsultas(t *testing.T) {
	ctx := context.Background()
	e := nuevoEntorno()
	if _, err := e.s.Vigente(ctx, idProceso, oferta.AmbitoNacional); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("sin vigente: %v", err)
	}
	e.oferta.vigente = borrador()
	if v, err := e.s.Vigente(ctx, idProceso, oferta.AmbitoNacional); err != nil || v.ID != idVersion || e.oferta.conTotales != 1 {
		t.Errorf("vigente: %+v %v", v, err)
	}
	e.oferta.versiones = []*oferta.Version{borrador(), borrador()}
	if vs, err := e.s.Versiones(ctx, idProceso, oferta.AmbitoNacional); err != nil || len(vs) != 2 || e.oferta.conTotales != 3 {
		t.Errorf("versiones: %v", err)
	}
	if a, err := e.s.Avance(ctx, idProceso); err != nil || a[0].InstitucionID != "ESSALUD" {
		t.Errorf("avance: %+v %v", a, err)
	}
	e.oferta.falla["Vigente"], e.oferta.falla["Versiones"] = errBase, errBase
	if _, err := e.s.Vigente(ctx, idProceso, oferta.AmbitoNacional); !errors.Is(err, errBase) {
		t.Errorf("vigente con falla: %v", err)
	}
	if _, err := e.s.Versiones(ctx, idProceso, oferta.AmbitoNacional); !errors.Is(err, errBase) {
		t.Errorf("versiones con falla: %v", err)
	}
}

func TestPlazas(t *testing.T) {
	ctx := context.Background()
	e := nuevoEntorno()
	e.oferta.version = &oferta.Version{ID: idVersion, Ambito: "ESSALUD"}
	// Un rol interno filtra por la institución que pida.
	if ps, total, err := e.s.Plazas(ctx, idProceso, idVersion, FiltroPlazas{Institucion: "DIRESA", Pagina: 1, Tamano: 50}); err != nil || total != 1 || ps[0].InstitucionID != "DIRESA" {
		t.Errorf("rol interno: %+v %v", ps, err)
	}
	// Una institución ve solo lo suyo, aunque pida otra.
	if _, _, err := e.s.Plazas(ctx, idProceso, idVersion, FiltroPlazas{Institucion: "DIRESA", Propia: "ESSALUD", Pagina: 1, Tamano: 50}); err != nil || e.oferta.filtro != "ESSALUD" {
		t.Errorf("institución: %q %v", e.oferta.filtro, err)
	}
	// Y no sabe que existen las versiones de otra.
	if _, _, err := e.s.Plazas(ctx, idProceso, idVersion, FiltroPlazas{Propia: "DIRESA", Pagina: 1, Tamano: 50}); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("versión ajena: %v", err)
	}
	if _, _, err := nuevoEntorno().s.Plazas(ctx, idProceso, idVersion, FiltroPlazas{Pagina: 1, Tamano: 50}); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("inexistente: %v", err)
	}
}
