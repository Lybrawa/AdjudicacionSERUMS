package casosdeuso

import (
	"context"
	"errors"
	"strings"
	"testing"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	cargacu "serums/backend/internal/carga/casosdeuso"
	"serums/backend/internal/padron"
	"serums/backend/internal/proceso"
)

// Los casos de uso del padrón se prueban con dobles en memoria, sin base de datos (ADR 0001).

const (
	idProceso = "6f1d2c3b-4a59-4d3b-9a43-6c2f2b9d1e01"
	idVersion = "7a2e3d4c-5b6a-4e4c-8b54-7d3a3c0e2f02"
)

var errBase = errors.New("falla de la base")

type padronMem struct {
	enCurso     *padron.Version
	autorA      string
	postulantes map[string][]padron.Postulante
	version     *padron.Version
	vigente     *padron.Version
	versiones   []*padron.Version
	diferencias []padron.Diferencia
	guardoDifs  bool
	reemplazo   bool
	decision    string
	falla       map[string]error
}

func (p *padronMem) err(op string) error { return p.falla[op] }

func (p *padronMem) EnCurso(context.Context, string) (*padron.Version, string, error) {
	return p.enCurso, p.autorA, p.err("EnCurso")
}
func (p *padronMem) InsertarPostulantes(_ context.Context, id string, ps []padron.Postulante) error {
	p.postulantes[id] = ps
	return p.err("Insertar")
}
func (p *padronMem) Postulantes(_ context.Context, id string) ([]padron.Postulante, error) {
	return p.postulantes[id], p.err("Postulantes")
}
func (p *padronMem) CrearVersion(_ context.Context, procesoID, origen, cargaA string, _ *string) (*padron.Version, error) {
	return &padron.Version{ID: idVersion, ProcesoID: procesoID, Numero: 1, Estado: padron.EsperandoSegundaCarga,
		Origen: origen, CargaAID: cargaA}, p.err("Crear")
}
func (p *padronMem) GuardarDiferencias(context.Context, string, string, string) error {
	p.guardoDifs = true
	return p.err("Diferencias")
}
func (p *padronMem) CompletarConB(_ context.Context, _ string, cargaB string, coinciden bool) (*padron.Version, error) {
	v := *p.enCurso
	v.CargaBID, v.Coinciden, v.Estado = &cargaB, &coinciden, padron.PendienteAprobacion
	return &v, p.err("CompletarConB")
}
func (p *padronMem) Version(context.Context, string, string, bool) (*padron.Version, error) {
	return p.version, p.err("Version")
}
func (p *padronMem) Vigente(context.Context, string) (*padron.Version, error) {
	return p.vigente, p.err("Vigente")
}
func (p *padronMem) Versiones(context.Context, string) ([]*padron.Version, error) {
	return p.versiones, p.err("Versiones")
}
func (p *padronMem) Completar(_ context.Context, v *padron.Version) error {
	v.Totales = padron.TotalesDe(p.postulantes[v.CargaAID])
	return p.err("Completar")
}
func (p *padronMem) ReemplazarAprobado(context.Context, string) error {
	p.reemplazo = true
	return p.err("Reemplazar")
}
func (p *padronMem) Decidir(_ context.Context, _ string, estado, usuario string, motivo *string) (*padron.Version, error) {
	p.decision = estado
	v := *p.version
	v.Estado, v.DecididoPor, v.MotivoRechazo = estado, &usuario, motivo
	return &v, p.err("Decidir")
}
func (p *padronMem) Diferencias(context.Context, *padron.Version, int, int) ([]padron.Diferencia, int, error) {
	return p.diferencias, len(p.diferencias), p.err("ListarDiferencias")
}
func (p *padronMem) Profesiones(context.Context) (map[string]string, error) {
	return map[string]string{"MEDICINA": "Medicina Humana", "ENFERMERIA": "Enfermería"}, p.err("Profesiones")
}

type procesosMem struct {
	p          *proceso.Proceso
	admitidas  []string
	notaMax    string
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
func (p *procesosMem) RangoNotas(context.Context, string) (string, string, error) {
	return "0", p.notaMax, p.falla["Rango"]
}

type cargasMem struct {
	registradas []*carga.Carga
	errores     []carga.ErrorFila
	autores     int
	estados     map[string]string
	falla       map[string]error
}

func (c *cargasMem) Registrar(_ context.Context, k *carga.Carga, errores []carga.ErrorFila) error {
	k.ID = "carga-" + string(rune('a'+len(c.registradas)))
	c.registradas = append(c.registradas, k)
	c.errores = errores
	return c.falla["Registrar"]
}
func (c *cargasMem) CuantasDe(context.Context, []string, string) (int, error) {
	return c.autores, c.falla["Cuantas"]
}
func (c *cargasMem) FijarEstado(_ context.Context, ids []string, estado, _ string) error {
	for _, id := range ids {
		c.estados[id] = estado
	}
	return c.falla["Fijar"]
}
func (c *cargasMem) Ficha(_ context.Context, id string, _ carga.Quien) (*cargacu.CargaJSON, error) {
	return &cargacu.CargaJSON{ID: id}, c.falla["Ficha"]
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
	padron   *padronMem
	procesos *procesosMem
	cargas   *cargasMem
	auditor  *auditorMem
	ut       *utMem
	s        *Servicio
}

func nuevoEntorno() *entorno {
	e := &entorno{
		padron:   &padronMem{postulantes: map[string][]padron.Postulante{}, falla: map[string]error{}},
		procesos: &procesosMem{p: &proceso.Proceso{ID: idProceso, Anio: 2026, Periodo: "II", Estado: "EN_PREPARACION", Version: 4}, admitidas: []string{"MEDICINA", "ENFERMERIA"}, notaMax: "20", falla: map[string]error{}},
		cargas:   &cargasMem{estados: map[string]string{}, falla: map[string]error{}},
		auditor:  &auditorMem{},
	}
	e.ut = &utMem{r: Repositorios{Padron: e.padron, Procesos: e.procesos, Cargas: e.cargas, Auditoria: e.auditor}}
	e.s = &Servicio{UT: e.ut}
	return e
}

const encabezado = "proceso,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion,nota,nacio_en_extranjero\n"

func archivo(filas ...string) []byte {
	return []byte(encabezado + strings.Join(filas, "\n") + "\n")
}

const filaValida = "2026-II,DNI,90000001,QUISPE,HUAMAN,ANA,MEDICINA,14.25,NO"

func entrada(contenido []byte) Entrada {
	return Entrada{ProcesoID: idProceso, VersionVista: 4, NombreArchivo: "padron.csv", Contenido: contenido,
		Tamano: int64(len(contenido)), Auditoria: auditoria.Entrada{Usuario: "admin-a"}}
}

func codigoDe(t *testing.T, err error) string {
	t.Helper()
	r, ok := proceso.ComoRechazo(err)
	if !ok {
		t.Fatalf("se esperaba un rechazo, llegó %v", err)
	}
	return r.Codigo
}

func TestPrimeraCargaCreaLaVersion(t *testing.T) {
	e := nuevoEntorno()
	res, err := e.s.Cargar(context.Background(), entrada(archivo(filaValida)))
	if err != nil {
		t.Fatal(err)
	}
	vj := res.PadronVersion.(*VersionJSON)
	if !res.Aceptada() || vj.Estado != padron.EsperandoSegundaCarga || vj.Origen != "NORMAL" || vj.CargaA.ID != res.CargaID {
		t.Fatalf("resultado: %+v %+v", res, vj)
	}
	if vj.CargaB != nil || res.Totales.(padron.Totales).Total != 1 || e.procesos.p.Version != 5 {
		t.Fatalf("versión: %+v", vj)
	}
	if n := len(e.auditor.entradas); n != 1 || e.auditor.entradas[0].Resultado != auditoria.Permitido {
		t.Fatalf("auditoría: %+v", e.auditor.entradas)
	}
}

func TestSegundaCargaCompara(t *testing.T) {
	for _, c := range []struct {
		fila      string
		coinciden bool
	}{{filaValida, true}, {strings.Replace(filaValida, "14.25", "15.00", 1), false}} {
		e := nuevoEntorno()
		e.padron.enCurso = &padron.Version{ID: idVersion, Estado: padron.EsperandoSegundaCarga, CargaAID: "previa"}
		e.padron.autorA = "admin-b"
		e.padron.postulantes["previa"] = []padron.Postulante{{FilaOrigen: 1, TipoDocumento: "DNI", NumeroDocumento: "90000001",
			ApellidoPaterno: "QUISPE", ApellidoMaterno: "HUAMAN", Nombres: "ANA", Profesion: "MEDICINA", Nota: "14.25"}}
		res, err := e.s.Cargar(context.Background(), entrada(archivo(c.fila)))
		if err != nil {
			t.Fatal(err)
		}
		vj := res.PadronVersion.(*VersionJSON)
		if vj.Estado != padron.PendienteAprobacion || *vj.Coinciden != c.coinciden || e.padron.guardoDifs == c.coinciden || vj.CargaB == nil {
			t.Errorf("%s: %+v (diferencias guardadas %v)", c.fila, vj.Version, e.padron.guardoDifs)
		}
	}
}

func TestCargaEnCorreccionUsaLaReapertura(t *testing.T) {
	e := nuevoEntorno()
	reap := "reapertura-1"
	e.procesos.p.Estado, e.procesos.reapertura = proceso.EnCorreccion, &reap
	res, err := e.s.Cargar(context.Background(), entrada(archivo(filaValida)))
	if err != nil {
		t.Fatal(err)
	}
	if res.PadronVersion.(*VersionJSON).Origen != "CORRECCION" || e.cargas.registradas[0].ReaperturaID != reap {
		t.Fatalf("corrección: %+v", e.cargas.registradas[0])
	}
}

func TestRechazosDelControlSeRegistran(t *testing.T) {
	casos := []struct {
		nombre    string
		preparar  func(*entorno, *Entrada)
		codigo    string
		registrar bool
	}{
		{"versión vista", func(_ *entorno, in *Entrada) { in.VersionVista = 3 }, "VERSION_DESACTUALIZADA", true},
		{"en revisión", func(e *entorno, _ *Entrada) {
			e.padron.enCurso = &padron.Version{Estado: padron.PendienteAprobacion}
		}, "PADRON_EN_REVISION", true},
		{"misma persona", func(e *entorno, _ *Entrada) {
			e.padron.enCurso, e.padron.autorA = &padron.Version{Estado: padron.EsperandoSegundaCarga}, "admin-a"
		}, "MISMA_PERSONA_DOBLE_CARGA", true},
		{"sin configuración", func(e *entorno, _ *Entrada) { e.procesos.admitidas = nil }, "CONFIGURACION_INCOMPLETA", true},
		{"muy grande", func(_ *entorno, in *Entrada) { in.Contenido = nil }, "ARCHIVO_DEMASIADO_GRANDE", true},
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
		codigo   string
		estado   string
	}{
		{"infectado", func(e *entorno, _ *Entrada) {
			e.s.Antivirus = escanerFijo{antivirus.Resultado{Infectado: true, Firma: "Eicar"}}
		}, "ARCHIVO_INFECTADO", carga.EstadoRechazada},
		{"huella", func(_ *entorno, in *Entrada) { in.SHA256Declarado = strings.Repeat("A", 64) }, "HASH_NO_COINCIDE", carga.EstadoRechazada},
		{"encabezados", func(_ *entorno, in *Entrada) { in.Contenido = []byte("a,b\n1,2\n") }, "COLUMNAS_INCORRECTAS", carga.EstadoRechazada},
		{"validación", func(_ *entorno, in *Entrada) {
			in.Contenido = archivo(strings.Replace(filaValida, "MEDICINA", "ODONTOLOGIA", 1))
		}, "", carga.EstadoConErrores},
	}
	for _, c := range casos {
		e := nuevoEntorno()
		in := entrada(archivo(filaValida))
		c.preparar(e, &in)
		res, err := e.s.Cargar(context.Background(), in)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if res.Aceptada() || res.Estado != c.estado || (c.codigo != "" && e.cargas.errores[0].Codigo != c.codigo) {
			t.Errorf("%s: %+v %+v", c.nombre, res, e.cargas.errores)
		}
		if len(e.auditor.entradas) != 1 || e.auditor.entradas[0].Resultado != auditoria.Rechazado {
			t.Errorf("%s: auditoría %+v", c.nombre, e.auditor.entradas)
		}
	}
}

func TestCargarPropagaFallas(t *testing.T) {
	fallas := []func(*entorno){
		func(e *entorno) { e.padron.falla["EnCurso"] = errBase },
		func(e *entorno) { e.procesos.falla["Admitidas"] = errBase },
		func(e *entorno) { e.procesos.falla["Rango"] = errBase },
		func(e *entorno) { e.padron.falla["Profesiones"] = errBase },
		func(e *entorno) { e.padron.falla["Insertar"] = errBase },
		func(e *entorno) { e.padron.falla["Crear"] = errBase },
		func(e *entorno) { e.procesos.falla["Incrementar"] = errBase },
		func(e *entorno) { e.padron.falla["Completar"] = errBase },
		func(e *entorno) { e.cargas.falla["Ficha"] = errBase },
		func(e *entorno) { e.auditor.falla = errBase },
		func(e *entorno) { e.cargas.falla["Registrar"] = errBase },
		func(e *entorno) { e.ut.falla = errBase },
	}
	for i, f := range fallas {
		e := nuevoEntorno()
		f(e)
		if _, err := e.s.Cargar(context.Background(), entrada(archivo(filaValida))); !errors.Is(err, errBase) {
			t.Errorf("falla %d: %v", i, err)
		}
	}
	// Con errores de contenido, la falla al registrar también se propaga.
	e := nuevoEntorno()
	e.cargas.falla["Registrar"] = errBase
	in := entrada([]byte("a,b\n"))
	if _, err := e.s.Cargar(context.Background(), in); !errors.Is(err, errBase) {
		t.Errorf("registro con errores: %v", err)
	}
	// La falla al registrar la carga rechazada reemplaza al rechazo.
	e = nuevoEntorno()
	e.cargas.falla["Registrar"] = errBase
	in = entrada(archivo(filaValida))
	in.VersionVista = 1
	if _, err := e.s.Cargar(context.Background(), in); !errors.Is(err, errBase) {
		t.Errorf("registro del rechazo: %v", err)
	}
	// Fallas al comparar la segunda carga.
	for _, op := range []string{"Postulantes", "Diferencias", "CompletarConB", "Reapertura"} {
		e := nuevoEntorno()
		e.padron.enCurso, e.padron.autorA = &padron.Version{ID: idVersion, Estado: padron.EsperandoSegundaCarga, CargaAID: "previa"}, "admin-b"
		e.padron.falla[op] = errBase
		if op == "Reapertura" {
			e.procesos.p.Estado = proceso.EnCorreccion
			e.procesos.falla[op] = errBase
		}
		if _, err := e.s.Cargar(context.Background(), entrada(archivo(filaValida))); !errors.Is(err, errBase) {
			t.Errorf("%s: %v", op, err)
		}
	}
}

func pendiente(coinciden bool) *padron.Version {
	b := "carga-b"
	return &padron.Version{ID: idVersion, Numero: 2, Estado: padron.PendienteAprobacion, CargaAID: "carga-a", CargaBID: &b, Coinciden: &coinciden}
}

func TestAprobar(t *testing.T) {
	e := nuevoEntorno()
	e.padron.version = pendiente(true)
	vj, err := e.s.Aprobar(context.Background(), idProceso, idVersion, auditoria.Entrada{Usuario: "aprobador"}, carga.Quien{})
	if err != nil {
		t.Fatal(err)
	}
	if vj.Estado != padron.Aprobado || !e.padron.reemplazo || e.cargas.estados["carga-b"] != carga.EstadoAprobada || vj.CargaB.ID != "carga-b" {
		t.Fatalf("aprobación: %+v %v", vj.Version, e.cargas.estados)
	}
	if a := e.auditor.entradas[0]; a.Accion != padron.AccionAprobar || a.Detalle["numero"] != 2 {
		t.Fatalf("auditoría: %+v", a)
	}

	e = nuevoEntorno()
	e.padron.version, e.cargas.autores = pendiente(true), 1
	if _, err := e.s.Aprobar(context.Background(), idProceso, idVersion, auditoria.Entrada{}, carga.Quien{}); codigoDe(t, err) != "AUTOR_NO_PUEDE_APROBAR" {
		t.Errorf("autor: %v", err)
	}
	e = nuevoEntorno()
	e.padron.version = pendiente(false)
	if _, err := e.s.Aprobar(context.Background(), idProceso, idVersion, auditoria.Entrada{}, carga.Quien{}); codigoDe(t, err) != "CARGAS_NO_COINCIDEN" {
		t.Errorf("no coinciden: %v", err)
	}
	e = nuevoEntorno()
	e.padron.version = &padron.Version{Estado: padron.Aprobado}
	if _, err := e.s.Aprobar(context.Background(), idProceso, idVersion, auditoria.Entrada{}, carga.Quien{}); codigoDe(t, err) != "VERSION_NO_PENDIENTE" {
		t.Errorf("no pendiente: %v", err)
	}
	e = nuevoEntorno()
	if _, err := e.s.Aprobar(context.Background(), idProceso, idVersion, auditoria.Entrada{}, carga.Quien{}); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("inexistente: %v", err)
	}
	if _, err := e.s.Aprobar(context.Background(), idProceso, "x", auditoria.Entrada{}, carga.Quien{}); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("id inválido: %v", err)
	}
}

func TestDecidirPropagaFallas(t *testing.T) {
	fallas := []func(*entorno){
		func(e *entorno) { e.procesos.falla["Bloquear"] = errBase },
		func(e *entorno) { e.procesos.falla["Modificable"] = errBase },
		func(e *entorno) { e.padron.falla["Version"] = errBase },
		func(e *entorno) { e.cargas.falla["Cuantas"] = errBase },
		func(e *entorno) { e.padron.falla["Reemplazar"] = errBase },
		func(e *entorno) { e.padron.falla["Decidir"] = errBase },
		func(e *entorno) { e.cargas.falla["Fijar"] = errBase },
		func(e *entorno) { e.procesos.falla["Incrementar"] = errBase },
		func(e *entorno) { e.padron.falla["Completar"] = errBase },
	}
	for i, f := range fallas {
		e := nuevoEntorno()
		e.padron.version = pendiente(true)
		f(e)
		if _, err := e.s.Aprobar(context.Background(), idProceso, idVersion, auditoria.Entrada{}, carga.Quien{}); !errors.Is(err, errBase) {
			t.Errorf("falla %d: %v", i, err)
		}
	}
	e := nuevoEntorno()
	e.padron.version = pendiente(true)
	e.padron.falla["Decidir"] = errBase
	if _, err := e.s.Rechazar(context.Background(), idProceso, idVersion, "Motivo largo", auditoria.Entrada{}, carga.Quien{}); !errors.Is(err, errBase) {
		t.Errorf("rechazar: %v", err)
	}
}

func TestRechazar(t *testing.T) {
	e := nuevoEntorno()
	e.padron.version = pendiente(false)
	vj, err := e.s.Rechazar(context.Background(), idProceso, idVersion, "  Faltan registros ", auditoria.Entrada{Usuario: "aprobador"}, carga.Quien{})
	if err != nil {
		t.Fatal(err)
	}
	if vj.Estado != padron.NoAprobado || *vj.MotivoRechazo != "Faltan registros" || e.cargas.estados["carga-a"] != carga.EstadoNoAprobada {
		t.Fatalf("rechazo: %+v", vj.Version)
	}
	if e.auditor.entradas[0].Detalle["motivo"] != "Faltan registros" {
		t.Fatalf("auditoría: %+v", e.auditor.entradas[0])
	}
	if _, err := e.s.Rechazar(context.Background(), idProceso, idVersion, "no", auditoria.Entrada{}, carga.Quien{}); codigoDe(t, err) != "DATOS_INVALIDOS" {
		t.Errorf("motivo corto: %v", err)
	}
}

func TestConsultas(t *testing.T) {
	ctx := context.Background()
	e := nuevoEntorno()
	if _, err := e.s.Vigente(ctx, idProceso, carga.Quien{}); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("sin vigente: %v", err)
	}
	e.padron.vigente = pendiente(true)
	if vj, err := e.s.Vigente(ctx, idProceso, carga.Quien{}); err != nil || vj.CargaA.ID != "carga-a" {
		t.Errorf("vigente: %+v %v", vj, err)
	}
	e.padron.versiones = []*padron.Version{pendiente(true), {ID: "v1", CargaAID: "x"}}
	if vs, err := e.s.Versiones(ctx, idProceso, carga.Quien{}); err != nil || len(vs) != 2 || vs[1].CargaB != nil {
		t.Errorf("versiones: %+v %v", vs, err)
	}
	e.padron.falla["Vigente"], e.padron.falla["Versiones"] = errBase, errBase
	if _, err := e.s.Vigente(ctx, idProceso, carga.Quien{}); !errors.Is(err, errBase) {
		t.Errorf("vigente con falla: %v", err)
	}
	if _, err := e.s.Versiones(ctx, idProceso, carga.Quien{}); !errors.Is(err, errBase) {
		t.Errorf("versiones con falla: %v", err)
	}
	e = nuevoEntorno()
	e.padron.versiones = []*padron.Version{pendiente(true)}
	e.cargas.falla["Ficha"] = errBase
	if _, err := e.s.Versiones(ctx, idProceso, carga.Quien{}); !errors.Is(err, errBase) {
		t.Errorf("ficha con falla: %v", err)
	}
	e = nuevoEntorno()
	e.padron.versiones = []*padron.Version{pendiente(true)}
	e.cargas.falla["Ficha"] = nil
	fichaB := &fichaFallaB{cargasMem: e.cargas}
	e.ut.r.Cargas = fichaB
	if _, err := e.s.Versiones(ctx, idProceso, carga.Quien{}); !errors.Is(err, errBase) {
		t.Errorf("ficha B con falla: %v", err)
	}
}

// fichaFallaB falla solo al leer la ficha de la carga B.
type fichaFallaB struct{ *cargasMem }

func (f *fichaFallaB) Ficha(ctx context.Context, id string, q carga.Quien) (*cargacu.CargaJSON, error) {
	if id == "carga-b" {
		return nil, errBase
	}
	return f.cargasMem.Ficha(ctx, id, q)
}

func TestComparar(t *testing.T) {
	ctx := context.Background()
	e := nuevoEntorno()
	e.padron.version = pendiente(false)
	p := padron.Postulante{TipoDocumento: "DNI", NumeroDocumento: "90000001", Profesion: "MEDICINA", Nota: "14.25"}
	e.padron.postulantes["carga-a"] = []padron.Postulante{p}
	e.padron.diferencias = []padron.Diferencia{{NumeroDocumento: "90000001", Tipo: "SOLO_EN_A"}}
	c, err := e.s.Comparar(ctx, idProceso, idVersion, 1, 50, true)
	if err != nil {
		t.Fatal(err)
	}
	if c.Total != 1 || c.Diferencias[0].NumeroDocumento != "*****001" || c.HuellaA == "" || c.HuellaB == "" || c.HuellaA == c.HuellaB {
		t.Fatalf("comparación: %+v", c)
	}
	e.padron.version = &padron.Version{ID: idVersion, CargaAID: "carga-a"}
	e.padron.diferencias = []padron.Diferencia{{NumeroDocumento: "90000001"}}
	if c, err := e.s.Comparar(ctx, idProceso, idVersion, 1, 50, false); err != nil || c.HuellaB != "" || c.Diferencias[0].NumeroDocumento != "90000001" {
		t.Fatalf("sin carga B: %+v %v", c, err)
	}
	for _, op := range []string{"Version", "ListarDiferencias", "Postulantes"} {
		e := nuevoEntorno()
		e.padron.version = pendiente(true)
		e.padron.falla[op] = errBase
		if _, err := e.s.Comparar(ctx, idProceso, idVersion, 1, 50, false); !errors.Is(err, errBase) {
			t.Errorf("%s: %v", op, err)
		}
	}
	if _, err := nuevoEntorno().s.Comparar(ctx, idProceso, idVersion, 1, 50, false); codigoDe(t, err) != "NO_ENCONTRADO" {
		t.Errorf("inexistente: %v", err)
	}
}
