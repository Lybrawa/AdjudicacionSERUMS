package inscripcion

import (
	"testing"
	"time"
)

func TestValidarApertura(t *testing.T) {
	inicio := time.Date(2026, 12, 16, 14, 0, 0, 0, time.UTC)
	fechas := Cronograma{
		Inscripcion:           Periodo{Inicio: inicio, Fin: inicio.Add(time.Hour)},
		Subsanacion:           Periodo{Inicio: inicio.Add(2 * time.Hour), Fin: inicio.Add(3 * time.Hour)},
		PublicacionDefinitiva: inicio.Add(4 * time.Hour),
	}
	sinRevision := fechas
	sinRevision.PublicacionDefinitiva = sinRevision.Subsanacion.Fin
	solapado := fechas
	solapado.Subsanacion.Inicio = inicio.Add(time.Minute)

	for _, caso := range []struct {
		nombre     string
		cronograma Cronograma
		ahora      time.Time
		permitido  bool
	}{
		{"inicio incluido", fechas, inicio, true},
		{"antes del inicio", fechas, inicio.Add(-time.Nanosecond), false},
		{"último instante", fechas, fechas.Inscripcion.Fin.Add(-time.Nanosecond), true},
		{"fin excluido", fechas, fechas.Inscripcion.Fin, false},
		{"sin tiempo de revisión final", sinRevision, inicio, false},
		{"inscripción y subsanación solapadas", solapado, inicio, false},
		{"sin cronograma", Cronograma{}, inicio, false},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			if err := caso.cronograma.ValidarApertura(caso.ahora); (err == nil) != caso.permitido {
				t.Fatalf("resultado inesperado: %v", err)
			}
		})
	}
}

func TestVentanaDeSubsanacionCompartida(t *testing.T) {
	inicio := time.Now().UTC()
	fin := inicio.Add(time.Hour)
	p := Periodo{Inicio: inicio, Fin: fin}
	if !p.Incluye(inicio) || p.Incluye(fin) {
		t.Fatal("la ventana admite el inicio y excluye el fin")
	}
}
