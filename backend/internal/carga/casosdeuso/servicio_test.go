package casosdeuso

import (
	"context"
	"errors"
	"testing"

	"serums/backend/internal/acceso"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/proceso"
)

// Los casos de uso se prueban con dobles en memoria, sin base de datos (ADR 0001).

const idCarga = "0b0f3c4e-7a59-4d3b-9a43-6c2f2b9d1e01"

type repoMemoria struct {
	cargas     []CargaJSON
	almacenado map[string]*carga.Almacenado
	errores    []carga.ErrorFila
	pendientes []Pendiente
	fijados    map[string]string
	filtro     Filtro
	falla      error
}

func (r *repoMemoria) Listar(_ context.Context, f Filtro) ([]CargaJSON, int, error) {
	r.filtro = f
	return r.cargas, len(r.cargas), r.falla
}
func (r *repoMemoria) Almacenado(_ context.Context, id string) (*carga.Almacenado, error) {
	return r.almacenado[id], r.falla
}
func (r *repoMemoria) Institucion(_ context.Context, id string) (*string, bool, error) {
	a, ok := r.almacenado[id]
	if !ok {
		return nil, false, r.falla
	}
	return a.InstitucionID, true, r.falla
}
func (r *repoMemoria) Errores(context.Context, string) ([]carga.ErrorFila, error) {
	return r.errores, r.falla
}
func (r *repoMemoria) PendientesDeAnalisis(context.Context, int) ([]Pendiente, error) {
	return r.pendientes, r.falla
}
func (r *repoMemoria) FijarAnalisis(_ context.Context, id, estado string) error {
	r.fijados[id] = estado
	return nil
}

type auditorMemoria struct{ entradas []auditoria.Entrada }

func (a *auditorMemoria) Registrar(_ context.Context, e auditoria.Entrada) error {
	a.entradas = append(a.entradas, e)
	return nil
}

// utMemoria descarta lo registrado en la auditoría si fn falla, como una transacción.
type utMemoria struct {
	repo *repoMemoria
	aud  *auditorMemoria
}

func (u utMemoria) Ejecutar(_ context.Context, fn func(Repositorios) error) error {
	tx := &auditorMemoria{}
	if err := fn(Repositorios{Cargas: u.repo, Auditoria: tx}); err != nil {
		return err
	}
	u.aud.entradas = append(u.aud.entradas, tx.entradas...)
	return nil
}

type cifradorIdentidad struct{ falla error }

func (c cifradorIdentidad) Descifrar(b []byte) ([]byte, error) { return b, c.falla }

type escanerFijo struct {
	r   antivirus.Resultado
	err error
}

func (e escanerFijo) Analizar(context.Context, []byte) (antivirus.Resultado, error) {
	return e.r, e.err
}

func nuevo(repo *repoMemoria) (*Servicio, *auditorMemoria) {
	aud := &auditorMemoria{}
	if repo.fijados == nil {
		repo.fijados = map[string]string{}
	}
	return &Servicio{UT: utMemoria{repo, aud}, Cifrador: cifradorIdentidad{}}, aud
}

func codigo(t *testing.T, err error) string {
	t.Helper()
	r, ok := proceso.ComoRechazo(err)
	if !ok {
		t.Fatalf("se esperaba un rechazo, llegó %v", err)
	}
	return r.Codigo
}

var (
	aprobador   = carga.Quien{Usuario: "a", Roles: []string{acceso.RolAprobador}}
	institucion = carga.Quien{Usuario: "i", Roles: []string{acceso.RolInstitucion}, InstitucionID: "INST-1"}
)

// FR-046, R-11
func TestListarAcotaALaInstitucionYCalculaDescarga(t *testing.T) {
	inst := "INST-1"
	repo := &repoMemoria{cargas: []CargaJSON{{Tipo: "OFERTA", InstitucionID: &inst}, {Tipo: "PADRON"}}}
	s, _ := nuevo(repo)
	cargas, total, err := s.Listar(context.Background(), Filtro{ProcesoID: "p", Acotada: false}, institucion)
	if err != nil || total != 2 {
		t.Fatal(err, total)
	}
	if !repo.filtro.Acotada || repo.filtro.Institucion != "INST-1" {
		t.Fatalf("no acotó el filtro: %+v", repo.filtro)
	}
	if !cargas[0].PuedeDescargar || cargas[1].PuedeDescargar {
		t.Fatalf("permisos de descarga mal calculados: %+v", cargas)
	}
	if _, _, err := s.Listar(context.Background(), Filtro{}, aprobador); err != nil || repo.filtro.Acotada {
		t.Fatalf("un aprobador no se acota: %+v %v", repo.filtro, err)
	}
}

// RN-039, RN-041, FR-083
func TestDescargar(t *testing.T) {
	inst := "INST-1"
	repo := &repoMemoria{almacenado: map[string]*carga.Almacenado{
		idCarga: {Tipo: "PADRON", ProcesoID: "p", InstitucionID: &inst, Nombre: "padron.csv", Cifrado: []byte("datos"),
			Analisis: carga.AnalisisLimpio},
	}}
	s, aud := nuevo(repo)
	ctx := context.Background()

	e := auditoria.Entrada{}
	a, err := s.Descargar(ctx, idCarga, aprobador, &e)
	if err != nil || string(a.Contenido) != "datos" || a.Nombre != "padron.csv" {
		t.Fatal(a, err)
	}
	if len(aud.entradas) != 1 || aud.entradas[0].Accion != carga.AccionDescargar || aud.entradas[0].ElementoID != idCarga {
		t.Fatalf("la descarga no se auditó: %+v", aud.entradas)
	}

	e = auditoria.Entrada{}
	if _, err := s.Descargar(ctx, idCarga, institucion, &e); codigo(t, err) != "PERMISO_DENEGADO" {
		t.Fatal(err)
	}
	if e.ElementoID != idCarga || len(aud.entradas) != 1 {
		t.Fatal("el rechazo debe completar la entrada sin auditar en la transacción revertida")
	}
	if _, err := s.Descargar(ctx, "no-uuid", aprobador, &e); codigo(t, err) != "NO_ENCONTRADO" {
		t.Fatal(err)
	}
	if _, err := s.Descargar(ctx, "0b0f3c4e-7a59-4d3b-9a43-6c2f2b9d1e02", aprobador, &e); codigo(t, err) != "NO_ENCONTRADO" {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{carga.AnalisisInfectado, "ARCHIVO_INFECTADO"}, {carga.AnalisisPendiente, "ARCHIVO_SIN_ANALIZAR"}} {
		repo.almacenado[idCarga].Analisis = c[0]
		if _, err := s.Descargar(ctx, idCarga, aprobador, &e); codigo(t, err) != c[1] {
			t.Fatal(c[0], err)
		}
	}
	repo.almacenado[idCarga].Analisis, repo.almacenado[idCarga].Cifrado = carga.AnalisisPendiente, nil
	if _, err := s.Descargar(ctx, idCarga, aprobador, &e); codigo(t, err) != "NO_ENCONTRADO" {
		t.Fatal(err)
	}

	repo.almacenado[idCarga].Cifrado, repo.almacenado[idCarga].Analisis = []byte("x"), carga.AnalisisLimpio
	s.Cifrador = cifradorIdentidad{falla: errors.New("clave")}
	if _, err := s.Descargar(ctx, idCarga, aprobador, &e); err == nil {
		t.Fatal("se esperaba el error del cifrador")
	}
	repo.falla = errors.New("base caída")
	if _, err := s.Descargar(ctx, idCarga, aprobador, &e); !errors.Is(err, repo.falla) {
		t.Fatal(err)
	}
}

// FR-037, R-11
func TestReporteErrores(t *testing.T) {
	otra := "INST-2"
	fila := 3
	repo := &repoMemoria{almacenado: map[string]*carga.Almacenado{idCarga: {InstitucionID: &otra}},
		errores: []carga.ErrorFila{{Fila: &fila, Codigo: "CAMPO_VACIO"}}}
	s, _ := nuevo(repo)
	ctx := context.Background()
	errs, err := s.ReporteErrores(ctx, idCarga, aprobador)
	if err != nil || len(errs) != 1 {
		t.Fatal(errs, err)
	}
	if _, err := s.ReporteErrores(ctx, idCarga, institucion); codigo(t, err) != "PERMISO_DENEGADO" {
		t.Fatal(err)
	}
	if _, err := s.ReporteErrores(ctx, "x", aprobador); codigo(t, err) != "NO_ENCONTRADO" {
		t.Fatal(err)
	}
	if _, err := s.ReporteErrores(ctx, "0b0f3c4e-7a59-4d3b-9a43-6c2f2b9d1e02", aprobador); codigo(t, err) != "NO_ENCONTRADO" {
		t.Fatal(err)
	}
	repo.falla = errors.New("base caída")
	if _, err := s.ReporteErrores(ctx, idCarga, aprobador); !errors.Is(err, repo.falla) {
		t.Fatal(err)
	}
}

// FR-083, R-07
func TestAnalizarAntivirus(t *testing.T) {
	ctx := context.Background()
	if e, err := AnalizarAntivirus(ctx, nil, nil); e != carga.AnalisisPendiente || err != nil {
		t.Fatal(e, err)
	}
	if e, err := AnalizarAntivirus(ctx, escanerFijo{err: antivirus.ErrNoDisponible}, nil); e != carga.AnalisisPendiente || err != nil {
		t.Fatal(e, err)
	}
	if e, err := AnalizarAntivirus(ctx, escanerFijo{}, nil); e != carga.AnalisisLimpio || err != nil {
		t.Fatal(e, err)
	}
	e, err := AnalizarAntivirus(ctx, escanerFijo{r: antivirus.Resultado{Infectado: true, Firma: "Eicar"}}, nil)
	if e != carga.AnalisisInfectado || err == nil || err.Codigo != "ARCHIVO_INFECTADO" {
		t.Fatal(e, err)
	}
}

// T181
func TestReanalizar(t *testing.T) {
	ctx := context.Background()
	repo := &repoMemoria{pendientes: []Pendiente{{ID: "a", Cifrado: []byte("1")}, {ID: "b", Cifrado: []byte("2")}}}
	s, _ := nuevo(repo)
	if n, err := s.Reanalizar(ctx, 10); n != 0 || err != nil {
		t.Fatal("sin antivirus no se reanaliza", n, err)
	}
	s.Escaner = escanerFijo{r: antivirus.Resultado{Infectado: true, Firma: "X"}}
	if n, err := s.Reanalizar(ctx, 10); n != 2 || err != nil || repo.fijados["a"] != carga.AnalisisInfectado {
		t.Fatal(n, err, repo.fijados)
	}
	s.Escaner = escanerFijo{err: antivirus.ErrNoDisponible}
	if n, err := s.Reanalizar(ctx, 10); n != 0 || err != nil {
		t.Fatal("se detiene si el antivirus no responde", n, err)
	}
	s.Escaner = escanerFijo{err: errors.New("ilegible")}
	if _, err := s.Reanalizar(ctx, 10); err == nil {
		t.Fatal("se esperaba el error del antivirus")
	}
	s.Escaner = escanerFijo{}
	s.Cifrador = cifradorIdentidad{falla: errors.New("clave")}
	if _, err := s.Reanalizar(ctx, 10); err == nil {
		t.Fatal("se esperaba el error del cifrador")
	}
	repo.falla = errors.New("base caída")
	if _, err := s.Reanalizar(ctx, 10); !errors.Is(err, repo.falla) {
		t.Fatal(err)
	}
}

func TestResultadoConErrores(t *testing.T) {
	fila := 1
	errs := make([]carga.ErrorFila, MaxErroresRespuesta+5)
	errs[0] = carga.ErrorFila{Fila: &fila, Columna: "nota", Valor: "25", Codigo: "C", Motivo: "m"}
	r := ResultadoConErrores(&carga.Carga{ID: "k", Estado: carga.EstadoConErrores}, errs)
	if len(r.Errores) != MaxErroresRespuesta || *r.Errores[0].Columna != "nota" || r.Errores[1].Columna != nil ||
		*r.URLReporte != "/api/v1/cargas/k/reporte" || r.Aceptada() {
		t.Fatalf("%+v", r)
	}
}
