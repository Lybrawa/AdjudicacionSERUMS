package testutil

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrFallaInyectada es la causa de la consulta que Fallas hace fallar.
var ErrFallaInyectada = errors.New("falla de base de datos inyectada por la prueba")

// Fallas hace fallar una consulta concreta a PostgreSQL real: tras Armar(n), la consulta número n
// (contando también BEGIN, COMMIT, COPY y lotes) recibe un contexto ya cancelado y falla sin llegar
// al servidor, como si la conexión se hubiera caído. Las demás consultas funcionan.
type Fallas struct {
	mu       sync.Mutex
	objetivo int
	cuenta   int
	ocurrio  bool
	sql      string
}

// Armar hace fallar la consulta número n contada desde ahora; n = 0 desarma y conserva lo ocurrido.
func (f *Fallas) Armar(n int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.objetivo, f.cuenta = n, 0
	if n > 0 {
		f.ocurrio, f.sql = false, ""
	}
}

// SQL devuelve la sentencia que se hizo fallar (vacía en COPY y lotes).
func (f *Fallas) SQL() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.sql
}

// Ocurrio indica si la falla armada llegó a producirse.
func (f *Fallas) Ocurrio() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ocurrio
}

func (f *Fallas) tocar(ctx context.Context, sql string) context.Context {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.objetivo == 0 {
		return ctx
	}
	f.cuenta++
	if f.cuenta != f.objetivo {
		return ctx
	}
	f.ocurrio, f.sql = true, sql
	c, cancelar := context.WithCancelCause(ctx)
	cancelar(ErrFallaInyectada)
	return c
}

func (f *Fallas) TraceQueryStart(ctx context.Context, _ *pgx.Conn, d pgx.TraceQueryStartData) context.Context {
	return f.tocar(ctx, d.SQL)
}
func (f *Fallas) TraceQueryEnd(context.Context, *pgx.Conn, pgx.TraceQueryEndData) {}
func (f *Fallas) TraceCopyFromStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceCopyFromStartData) context.Context {
	return f.tocar(ctx, "COPY")
}
func (f *Fallas) TraceCopyFromEnd(context.Context, *pgx.Conn, pgx.TraceCopyFromEndData) {}
func (f *Fallas) TraceBatchStart(ctx context.Context, _ *pgx.Conn, _ pgx.TraceBatchStartData) context.Context {
	return f.tocar(ctx, "BATCH")
}
func (f *Fallas) TraceBatchQuery(context.Context, *pgx.Conn, pgx.TraceBatchQueryData) {}
func (f *Fallas) TraceBatchEnd(context.Context, *pgx.Conn, pgx.TraceBatchEndData)     {}

// PoolConFallas abre otro pool del rol de la API sobre la misma base, con el inyector de fallas.
func (b *BaseDePrueba) PoolConFallas(t testing.TB) (*pgxpool.Pool, *Fallas) {
	t.Helper()
	cfg, err := pgxpool.ParseConfig(b.URLAPI)
	if err != nil {
		t.Fatal(err)
	}
	f := &Fallas{}
	cfg.ConnConfig.Tracer = f
	pool, err := pgxpool.NewWithConfig(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool, f
}

// RecorrerFallas ejecuta op haciendo fallar su consulta 1, luego la 2, y así hasta que op termina
// sin llegar a la consulta armada. Exige que cada falla se propague como error y que, tras cada
// una, comprobar() (si se da) siga viendo el estado inicial: nada a medias. Devuelve cuántas
// consultas hace op cuando no falla nada.
func RecorrerFallas(t testing.TB, f *Fallas, op func() error, comprobar func()) int {
	t.Helper()
	for n := 1; n < 500; n++ {
		f.Armar(n)
		err := op()
		ocurrio := f.Ocurrio()
		f.Armar(0)
		if !ocurrio {
			if err != nil {
				t.Fatalf("sin falla inyectada la operación falló: %v", err)
			}
			return n - 1
		}
		if err == nil {
			t.Fatalf("la falla de la consulta %d no se propagó como error: %s", n, strings.Join(strings.Fields(f.SQL()), " "))
		}
		if comprobar != nil {
			comprobar()
		}
	}
	t.Fatal("la operación hizo más de 500 consultas")
	return 0
}
