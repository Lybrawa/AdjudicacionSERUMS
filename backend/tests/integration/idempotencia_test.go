package integration

import (
	"context"
	"net/http"
	httpapipg "serums/backend/internal/httpapi/postgres"
	"testing"

	"serums/backend/tests/testutil"
)

// R-09 con PostgreSQL real: reenviar la misma Idempotency-Key repite la respuesta sin crear otro
// proceso; usarla en otra operación responde 422; la purga borra las claves de más de 24 h.
func TestIdempotenciaConLaBase(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	clave := "6f1c1b7e-0000-4000-8000-0000000000aa"

	c1, m1, _ := a.pedir(http.MethodPost, "/procesos", map[string]any{"anio": 2031, "periodo": "I"}, admin, "Idempotency-Key", clave)
	c2, m2, _ := a.pedir(http.MethodPost, "/procesos", map[string]any{"anio": 2031, "periodo": "I"}, admin, "Idempotency-Key", clave)
	if c1 != http.StatusCreated || c2 != http.StatusCreated || m1["id"] != m2["id"] {
		t.Fatalf("reenvío: %d %v / %d %v", c1, m1["id"], c2, m2["id"])
	}
	var procesos int
	if err := a.base.Duenio.QueryRow(context.Background(), "SELECT count(*) FROM proceso").Scan(&procesos); err != nil || procesos != 1 {
		t.Fatalf("procesos creados: %d %v", procesos, err)
	}
	if c, m, _ := a.pedir(http.MethodPut, "/procesos/"+m1["id"].(string)+"/configuracion", map[string]any{}, admin,
		"Idempotency-Key", clave, "If-Match", `"0"`); c != http.StatusUnprocessableEntity || m["codigo"] != "IDEMPOTENCIA_REUTILIZADA" {
		t.Fatalf("otra operación: %d %v", c, m)
	}

	ctx := context.Background()
	almacen := httpapipg.Idempotencia{Pool: a.base.API}
	if r, err := almacen.Buscar(ctx, "no-existe", "admin1"); r != nil || err != nil {
		t.Fatalf("clave desconocida: %v %v", r, err)
	}
	if r, err := almacen.Buscar(ctx, clave, "admin1"); err != nil || r == nil || r.Cabeceras["Content-Type"] == "" {
		t.Fatalf("clave guardada: %+v %v", r, err)
	}
	a.base.EjecutarSQL(t, "UPDATE idempotencia SET creada_en = now() - interval '25 hours'")
	if r, _ := almacen.Buscar(ctx, clave, "admin1"); r != nil {
		t.Fatal("una clave de más de 24 h ya no vale")
	}
	if err := almacen.Purgar(ctx); err != nil {
		t.Fatal(err)
	}
	var quedan int
	if err := a.base.Duenio.QueryRow(ctx, "SELECT count(*) FROM idempotencia").Scan(&quedan); err != nil || quedan != 0 {
		t.Fatalf("purga: %d %v", quedan, err)
	}
	pool, fallas := a.base.PoolConFallas(t)
	fallas.Armar(1)
	if _, err := (httpapipg.Idempotencia{Pool: pool}).Buscar(ctx, clave, "admin1"); err == nil {
		t.Fatal("si la base falla, buscar debe fallar")
	}
}
