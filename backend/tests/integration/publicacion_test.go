package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
	publicacionpg "serums/backend/internal/publicacion/postgres"
	"testing"
	"time"

	"serums/backend/internal/publicacion"
	"serums/backend/tests/testutil"
)

// T111: el cierre encola la fila CIERRE en su transacción; el enviador reintenta hasta publicar;
// lo publicado no tiene datos personales y la cadena cuadra (RN-042, RN-043, principio II).
// RN-055: el destino falla y el cierre ya está completo; la fila se reintenta hasta publicarse.
func TestHistoria8PublicacionDelCierre(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	id := testutil.ProcesoCompleto(t, a.base.API)
	if code, _, cuerpo := a.marcarListo(admin, id); code != http.StatusOK {
		t.Fatalf("cierre: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM publicacion WHERE proceso_id = $1 AND secuencia = 1 AND tipo = 'CIERRE'`, id); n != 1 {
		t.Fatal("el cierre debe encolar la fila CIERRE")
	}

	// El destino falla dos veces: el cierre ya se completó y el enviador reintenta.
	destino := &testutil.DestinoMemoria{Fallos: 2}
	firmante := testutil.Firmante(t)
	_, publica, _ := firmante.PEM()
	env := &publicacioncu.Enviador{Envios: publicacionpg.Envios{Pool: a.base.API}, Destino: destino, ClavePublica: publica,
		Espera: func(int) time.Duration { return 0 }}
	for i := 0; i < 3; i++ {
		if err := env.EnviarPendientes(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if n := a.contar(`SELECT count(*) FROM publicacion_envio WHERE proceso_id = $1 AND resultado = 'ERROR'`, id); n != 2 {
		t.Fatalf("intentos fallidos registrados: %d", n)
	}
	if n := a.contar(`SELECT count(*) FROM publicacion_envio WHERE proceso_id = $1 AND resultado = 'OK'`, id); n != 1 {
		t.Fatalf("envío OK registrado: %d", n)
	}
	if err := env.EnviarPendientes(context.Background()); err != nil || destino.Envios != 3 {
		t.Fatalf("una fila ya publicada no se vuelve a enviar: %d envíos", destino.Envios)
	}

	archivo := destino.Archivos["procesos/2026-II.json"]
	for _, prohibido := range []string{"90000001", "X12345678", "QUISPE", "PEREZ", "ANA"} {
		if bytes.Contains(archivo, []byte(prohibido)) {
			t.Fatalf("la publicación contiene un dato personal: %s", prohibido)
		}
	}
	var filas []json.RawMessage
	if err := json.Unmarshal(archivo, &filas); err != nil || len(filas) != 1 {
		t.Fatalf("archivo publicado: %s", archivo)
	}
	if err := publicacion.VerificarFila(firmante.Publica(), filas[0], nil); err != nil {
		t.Fatalf("la fila publicada no verifica: %v", err)
	}
	if !bytes.Contains(destino.Archivos["clave-publica.pem"], []byte("PUBLIC KEY")) {
		t.Fatal("se publica la clave pública")
	}

	// Las filas solo crecen.
	if _, err := a.base.API.Exec(context.Background(), `UPDATE publicacion SET tipo = 'CIERRE' WHERE proceso_id = $1`, id); err == nil {
		t.Fatal("las filas publicadas no se modifican")
	}
	_, ps, _ := a.pedirLista(admin, "/procesos/"+id+"/publicaciones")
	if len(ps) != 1 || ps[0].(map[string]any)["publicada"] != true {
		t.Fatalf("GET publicaciones: %v", ps)
	}
}
