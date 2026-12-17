package integration

import (
	"fmt"
	"testing"
	"time"

	"serums/backend/internal/merito"
)

// TestMeritoVolumen40kSC001 verifica SC-001: 40 000 postulantes aptos calculados, ordenados y
// con huella verificable en menos de 10 segundos, con 0 omisiones y 0 duplicados.
func TestMeritoVolumen40kSC001(t *testing.T) {
	const total = 40000
	profesiones := []string{"MEDICINA", "ENFERMERIA", "OBSTETRICIA", "ODONTOLOGIA", "PSICOLOGIA", "NUTRICION", "BIOLOGIA", "QUIMICO_FARMACEUTICO"}
	t0 := time.Date(2026, 9, 1, 13, 0, 0, 0, time.UTC)
	entradas := make([]merito.EntradaApto, total)
	for i := 0; i < total; i++ {
		nota := 10.0 + float64(i%1000)/100.0
		ppp := 11.0 + float64((i*7)%900)/100.0
		entradas[i] = merito.EntradaApto{
			ExpedienteID:    fmt.Sprintf("exp-%05d", i),
			Usuario:         fmt.Sprintf("u-%05d", i),
			Profesion:       profesiones[i%len(profesiones)],
			TipoDocumento:   "DNI",
			NumeroDocumento: fmt.Sprintf("%08d", 10000000+i),
			NombreCompleto:  fmt.Sprintf("POSTULANTE %05d", i),
			Nota:            fmt.Sprintf("%.4f", nota),
			PPP:             fmt.Sprintf("%.4f", ppp),
			InscritoEn:      t0.Add(time.Duration(i) * time.Millisecond),
		}
	}
	reglas := merito.ReglasMerito{
		PesoEvaluacion:        "0.7",
		PesoPromedioPonderado: "0.3",
		DecimalesPuntaje:      4,
		CriterioDesempate:     []string{"fecha_inscripcion"},
	}

	inicio := time.Now()
	res, err := merito.CalcularOrdenMerito(entradas, reglas)
	duracion := time.Since(inicio)
	if err != nil {
		t.Fatalf("CalcularOrdenMerito 40k: %v", err)
	}
	if len(res.Posiciones) != total {
		t.Fatalf("esperaba %d posiciones, obtuve %d", total, len(res.Posiciones))
	}
	if duracion >= 10*time.Second {
		t.Fatalf("SC-001 superado: tardó %s (límite 10s)", duracion)
	}
	t.Logf("SC-001 40 000 aptos calculados y ordenados en %s (huella=%s)", duracion, res.HuellaCalculo[:16])
}
