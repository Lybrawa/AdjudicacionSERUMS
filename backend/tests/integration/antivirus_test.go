package integration

import (
	"context"
	"errors"
	"net/http"
	"os"
	"testing"

	"serums/backend/internal/antivirus"
	cargacu "serums/backend/internal/carga/casosdeuso"
	cargapg "serums/backend/internal/carga/postgres"
	"serums/backend/tests/testutil"
)

// T180, FR-083, RNF-10: un archivo infectado se rechaza y nunca se descarga.
func TestAntivirusRechazaArchivoInfectado(t *testing.T) {
	a := nuevaAPI(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	infectado := antivirus.EICAR() // ClamAV detecta el archivo EICAR exacto (TestClamAVReal)

	code, r, cuerpo := a.subirOferta(id, "oferta.csv", infectado, admin)
	if code != http.StatusUnprocessableEntity || r["estado"] != "RECHAZADA" {
		t.Fatalf("oferta infectada: %d %s", code, cuerpo)
	}
	if e := r["errores"].([]any)[0].(map[string]any); e["codigo_motivo"] != "ARCHIVO_INFECTADO" {
		t.Fatalf("código: %v", e)
	}
	ofertaID := r["carga_id"].(string)
	code, r, cuerpo = a.subirPadron(id, "padron.csv", infectado, admin, "")
	if code != http.StatusUnprocessableEntity || r["estado"] != "RECHAZADA" {
		t.Fatalf("padrón infectado: %d %s", code, cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM carga WHERE analisis_antivirus = 'INFECTADO' AND estado = 'RECHAZADA'`); n != 2 {
		t.Fatalf("las dos cargas quedan RECHAZADA e INFECTADO: %d", n)
	}
	rec := a.descargar(ofertaID, auditor)
	if rec.Code != http.StatusConflict {
		t.Fatalf("un archivo infectado no se descarga: %d %s", rec.Code, rec.Body.String())
	}
	if n := a.contar(`SELECT count(*) FROM auditoria WHERE accion = 'ARCHIVO_DESCARGAR' AND resultado = 'RECHAZADO'
		AND detalle->>'codigo' = 'ARCHIVO_INFECTADO'`); n != 1 {
		t.Fatal("el intento de descarga queda auditado")
	}
}

// T180, T181: si el antivirus no responde la carga sigue, la descarga espera y el reanálisis la libera.
func TestAntivirusNoDisponibleRetieneLaDescarga(t *testing.T) {
	caido := &antivirus.Simulado{NoDisponible: true}
	a := nuevaAPIConAntivirus(t, caido)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")

	code, r, cuerpo := a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin)
	if code != http.StatusCreated {
		t.Fatalf("sin antivirus la carga no se bloquea: %d %s", code, cuerpo)
	}
	cargaID := r["carga_id"].(string)
	if rec := a.descargar(cargaID, auditor); rec.Code != http.StatusConflict {
		t.Fatalf("sin análisis no se descarga: %d", rec.Code)
	}
	ctx := context.Background()
	if n, err := (&cargacu.Servicio{UT: cargapg.UnidadDeTrabajo{Pool: a.base.API}, Cifrador: testutil.Cifrador(t), Escaner: caido}).Reanalizar(ctx, 50); err != nil || n != 0 {
		t.Fatalf("con el antivirus caído no se resuelve nada: %d %v", n, err)
	}
	caido.NoDisponible = false
	if n, err := (&cargacu.Servicio{UT: cargapg.UnidadDeTrabajo{Pool: a.base.API}, Cifrador: testutil.Cifrador(t), Escaner: caido}).Reanalizar(ctx, 50); err != nil || n != 1 {
		t.Fatalf("el reanálisis resuelve la carga pendiente: %d %v", n, err)
	}
	if rec := a.descargar(cargaID, auditor); rec.Code != http.StatusOK {
		t.Fatalf("analizada y limpia, se descarga: %d %s", rec.Code, rec.Body.String())
	}
}

// escanerFijo responde siempre lo mismo.
type escanerFijo struct {
	r   antivirus.Resultado
	err error
}

func (e escanerFijo) Analizar(context.Context, []byte) (antivirus.Resultado, error) {
	return e.r, e.err
}

// T181: un error del antivirus distinto de «no disponible» se informa y la carga sigue pendiente; si
// el reanálisis la encuentra infectada, queda INFECTADO y no se descarga.
func TestReanalisisErrorEInfectado(t *testing.T) {
	a := nuevaAPIConAntivirus(t, &antivirus.Simulado{NoDisponible: true})
	admin := testutil.Sesion(t, a.base.API, "admin1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	code, r, cuerpo := a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin)
	if code != http.StatusCreated {
		t.Fatalf("carga: %d %s", code, cuerpo)
	}
	ctx := context.Background()
	cif := testutil.Cifrador(t)
	if n, err := (&cargacu.Servicio{UT: cargapg.UnidadDeTrabajo{Pool: a.base.API}, Cifrador: cif, Escaner: nil}).Reanalizar(ctx, 50); err != nil || n != 0 {
		t.Fatalf("sin antivirus configurado no se hace nada: %d %v", n, err)
	}
	if n, err := (&cargacu.Servicio{UT: cargapg.UnidadDeTrabajo{Pool: a.base.API}, Cifrador: cif, Escaner: escanerFijo{err: errors.New("respuesta ilegible")}}).Reanalizar(ctx, 50); err == nil || n != 0 {
		t.Fatalf("un error del antivirus se informa: %d %v", n, err)
	}
	if n, err := (&cargacu.Servicio{UT: cargapg.UnidadDeTrabajo{Pool: a.base.API}, Cifrador: cif, Escaner: escanerFijo{r: antivirus.Resultado{Infectado: true, Firma: "Prueba"}}}).Reanalizar(ctx, 50); err != nil || n != 1 {
		t.Fatalf("infectado: %d %v", n, err)
	}
	if rec := a.descargar(r["carga_id"].(string), auditor); rec.Code != http.StatusConflict {
		t.Fatalf("un archivo infectado no se descarga: %d", rec.Code)
	}
}

// Prueba opcional de extremo a extremo con ClamAV real (CLAMAV_DIRECCION=localhost:3310).
func TestAntivirusClamAVReal(t *testing.T) {
	direccion := os.Getenv("CLAMAV_DIRECCION")
	if direccion == "" {
		t.Skip("sin CLAMAV_DIRECCION: se omite la prueba contra ClamAV real")
	}
	a := nuevaAPIConAntivirus(t, antivirus.ClamAV{Direccion: direccion})
	admin := testutil.Sesion(t, a.base.API, "admin1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")

	code, r, cuerpo := a.subirOferta(id, "oferta.csv", antivirus.EICAR(), admin)
	if code != http.StatusUnprocessableEntity || r["estado"] != "RECHAZADA" {
		t.Fatalf("EICAR con ClamAV real: %d %s", code, cuerpo)
	}
	code, r, cuerpo = a.subirOferta(id, "oferta.csv", testutil.Leer(t, testutil.Testdata("oferta_tildes.csv")), admin)
	if code != http.StatusCreated {
		t.Fatalf("oferta limpia con ClamAV real: %d %s", code, cuerpo)
	}
	if rec := a.descargar(r["carga_id"].(string), auditor); rec.Code != http.StatusOK {
		t.Fatalf("analizada por ClamAV real y limpia, se descarga: %d %s", rec.Code, rec.Body.String())
	}
}
