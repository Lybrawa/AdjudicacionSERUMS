package casosdeuso

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"strings"
	"testing"
	"time"

	"serums/backend/internal/proceso"
	"serums/backend/internal/publicacion"
)

var errFalla = errors.New("falla")

func firmante() *publicacion.Firmante {
	s := sha256.Sum256([]byte("semilla"))
	return publicacion.NuevoFirmante(ed25519.NewKeyFromSeed(s[:]))
}

type cola struct {
	filas                []*publicacion.Fila
	fallaUltima, fallaIn bool
}

func (c *cola) Ultima(context.Context, string) (int, *string, error) {
	if c.fallaUltima {
		return 0, nil, errFalla
	}
	if len(c.filas) == 0 {
		return 0, nil, nil
	}
	u := c.filas[len(c.filas)-1]
	return u.Secuencia, &u.Hash, nil
}

func (c *cola) Insertar(_ context.Context, _ string, f *publicacion.Fila) error {
	if c.fallaIn {
		return errFalla
	}
	c.filas = append(c.filas, f)
	return nil
}

var proc = &proceso.Proceso{ID: "p1", Anio: 2026, Periodo: "II"}

// R-21: cada fila se encadena con la anterior; el cierre de una corrección lleva la resolución.
func TestEncolarYFilaDeCierre(t *testing.T) {
	ctx, c, f, ahora := context.Background(), &cola{}, firmante(), time.Now()
	hs := []proceso.HuellaGuardada{{Elemento: proceso.ElementoOferta, Valor: "o"}}
	if err := FilaDeCierre(ctx, c, f, proc, proceso.CierreInfo{}, hs, ahora); err != nil {
		t.Fatal(err)
	}
	res, reap := "R-1", "x"
	if err := FilaDeCierre(ctx, c, f, proc, proceso.CierreInfo{ReaperturaID: &reap, Resolucion: &res}, hs, ahora); err != nil {
		t.Fatal(err)
	}
	if len(c.filas) != 2 || c.filas[0].Tipo != publicacion.TipoCierre || c.filas[1].Tipo != publicacion.TipoCorreccion ||
		c.filas[1].Secuencia != 2 || *c.filas[1].HashAnterior != c.filas[0].Hash || !strings.Contains(string(c.filas[1].JSON), "R-1") {
		t.Fatalf("%+v", c.filas)
	}
	if _, err := Encolar(ctx, &cola{fallaUltima: true}, f, proc, publicacion.TipoCierre, nil, nil, "x", ahora); err == nil {
		t.Error("falla al leer la última fila")
	}
	if _, err := Encolar(ctx, &cola{fallaIn: true}, f, proc, publicacion.TipoCierre, nil, nil, "x", ahora); err == nil {
		t.Error("falla al insertar")
	}
	if _, err := Encolar(ctx, &cola{}, f, proc, publicacion.TipoCierre, map[string]string{}, nil, "x", ahora); err != nil {
		t.Error(err)
	}
}

type envios struct {
	pendientes                         []publicacion.Pendiente
	registros                          []string
	fallaPend, fallaCont, fallaNombres bool
	fallaRegistrar                     bool
	jsonInvalido                       bool
}

func (e *envios) Pendientes(context.Context) ([]publicacion.Pendiente, error) {
	if e.fallaPend {
		return nil, errFalla
	}
	return e.pendientes, nil
}

func (e *envios) Contenidos(context.Context, string, int) ([]string, error) {
	if e.fallaCont {
		return nil, errFalla
	}
	if e.jsonInvalido {
		return []string{`{roto`}, nil
	}
	return []string{`{"a":1}`}, nil
}

func (e *envios) Nombres(context.Context) ([]string, error) {
	if e.fallaNombres {
		return nil, errFalla
	}
	return []string{"2026-II"}, nil
}

func (e *envios) Registrar(_ context.Context, p publicacion.Pendiente, resultado string, _ *string, _ string) error {
	if e.fallaRegistrar {
		return errFalla
	}
	e.registros = append(e.registros, p.ProcesoID+":"+resultado)
	return nil
}

type destino struct {
	llamadas int
	archivos map[string][]byte
	falla    bool
	commit   string
}

func (d *destino) Publicar(_ context.Context, a map[string][]byte, _ string) (string, error) {
	d.llamadas++
	d.archivos = a
	if d.falla {
		return "", errFalla
	}
	return d.commit, nil
}

func (d *destino) Leer(context.Context, string) ([]byte, error) { return nil, nil }

func dur(d time.Duration) *time.Duration { return &d }

// R-21: por proceso, se envía en orden y se detiene en la primera fila que falla o que aún espera.
func TestEnviarPendientes(t *testing.T) {
	ctx := context.Background()
	ev := &envios{pendientes: []publicacion.Pendiente{
		{ProcesoID: "a", Nombre: "2026-I", Secuencia: 1},
		{ProcesoID: "a", Nombre: "2026-I", Secuencia: 2},
		{ProcesoID: "b", Nombre: "2026-II", Secuencia: 1, Intentos: 3, Transcurrido: dur(time.Second)},
		{ProcesoID: "b", Nombre: "2026-II", Secuencia: 2},
	}}
	d := &destino{commit: "abc"}
	e := &Enviador{Envios: ev, Destino: d, ClavePublica: []byte("pem"),
		Plantilla: func(n string) ([]byte, error) { return []byte(n), nil }}
	if err := e.EnviarPendientes(ctx); err != nil {
		t.Fatal(err)
	}
	if strings.Join(ev.registros, ",") != "a:OK,a:OK" || d.llamadas != 2 {
		t.Fatalf("registros %v, llamadas %d", ev.registros, d.llamadas)
	}
	if _, ok := d.archivos["index.html"]; ok {
		t.Error("la plantilla solo se copia en el primer envío")
	}
	if string(d.archivos[publicacion.RutaClavePublica]) != "pem" || d.archivos[publicacion.RutaProceso("2026-I")] == nil {
		t.Errorf("archivos: %v", d.archivos)
	}

	// Una falla del destino queda registrada como ERROR y detiene el proceso.
	ev = &envios{pendientes: ev.pendientes[:2]}
	e = &Enviador{Envios: ev, Destino: &destino{falla: true}, Espera: func(int) time.Duration { return 0 }}
	if err := e.EnviarPendientes(ctx); err != nil || strings.Join(ev.registros, ",") != "a:ERROR" {
		t.Fatalf("%v %v", ev.registros, err)
	}
	// Una espera propia mayor que lo transcurrido aplaza el reintento.
	ev = &envios{pendientes: []publicacion.Pendiente{{ProcesoID: "c", Intentos: 1, Transcurrido: dur(time.Second)}}}
	e = &Enviador{Envios: ev, Destino: &destino{}, Espera: func(int) time.Duration { return time.Minute }}
	if err := e.EnviarPendientes(ctx); err != nil || len(ev.registros) != 0 {
		t.Fatalf("espera propia: %v %v", ev.registros, err)
	}
	// Con espera cumplida se reintenta.
	ev = &envios{pendientes: []publicacion.Pendiente{{ProcesoID: "c", Intentos: 1, Transcurrido: dur(time.Hour)}}}
	if err := (&Enviador{Envios: ev, Destino: &destino{}}).EnviarPendientes(ctx); err != nil || len(ev.registros) != 1 {
		t.Fatalf("reintento: %v %v", ev.registros, err)
	}
}

func TestEnviarPendientesPropagaFallas(t *testing.T) {
	ctx := context.Background()
	if err := (&Enviador{Envios: &envios{fallaPend: true}}).EnviarPendientes(ctx); err == nil {
		t.Error("falla al leer pendientes")
	}
	uno := []publicacion.Pendiente{{ProcesoID: "a"}}
	for nombre, ev := range map[string]*envios{
		"contenidos": {pendientes: uno, fallaCont: true}, "nombres": {pendientes: uno, fallaNombres: true},
		"registrar": {pendientes: uno, fallaRegistrar: true}, "json": {pendientes: uno, jsonInvalido: true},
	} {
		d := &destino{}
		if err := (&Enviador{Envios: ev, Destino: d}).EnviarPendientes(ctx); err != nil || len(ev.registros) != 0 {
			t.Errorf("%s: la falla detiene el proceso sin abortar la pasada: %v %v", nombre, ev.registros, err)
		}
	}
	ev := &envios{pendientes: uno}
	e := &Enviador{Envios: ev, Destino: &destino{}, Plantilla: func(string) ([]byte, error) { return nil, errFalla }}
	if err := e.EnviarPendientes(ctx); err != nil || len(ev.registros) != 0 {
		t.Errorf("plantilla: %v %v", ev.registros, err)
	}
}

type registro struct{ falla bool }

func (r registro) Listar(context.Context, string) ([]publicacion.Publicacion, error) {
	if r.falla {
		return nil, errFalla
	}
	return nil, nil
}

func TestConsultasListar(t *testing.T) {
	if ps, err := (&Consultas{Registro: registro{}}).Listar(context.Background(), "p"); err != nil || ps == nil {
		t.Fatalf("%v %v", ps, err)
	}
	if _, err := (&Consultas{Registro: registro{falla: true}}).Listar(context.Background(), "p"); err == nil {
		t.Fatal("falla")
	}
}
