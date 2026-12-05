package correccion

import (
	"strings"
	"testing"

	"serums/backend/internal/proceso"
)

func cambio(e proceso.Elemento, clave, accion string) proceso.Cambio {
	return proceso.Cambio{Elemento: e, Clave: clave, Accion: accion}
}

// T136, RN-036: claves válidas por elemento, acciones, sin duplicados y al menos un cambio.
func TestValidarAlcance(t *testing.T) {
	validos := []proceso.Cambio{
		cambio(proceso.ElementoConfiguracion, "regla:tiempo_turno_segundos", proceso.AccionModificar),
		cambio(proceso.ElementoConfiguracion, "hito:INSCRIPCION", proceso.AccionModificar),
		cambio(proceso.ElementoOferta, "00003372|MEDICINA|REMUNERADA", proceso.AccionRetirar),
		cambio(proceso.ElementoPadron, "90000001|MEDICINA", proceso.AccionModificar),
		cambio(proceso.ElementoPadron, "X12345678|ENFERMERIA", proceso.AccionAgregar),
	}
	if errs := ValidarAlcance(validos); len(errs) > 0 {
		t.Fatalf("alcance válido: %v", errs)
	}
	if errs := ValidarAlcance(nil); len(errs) == 0 {
		t.Fatal("el alcance necesita al menos un cambio")
	}
	invalidos := []proceso.Cambio{
		cambio(proceso.ElementoConfiguracion, "tiempo_turno_segundos", proceso.AccionModificar), // sin prefijo
		cambio(proceso.ElementoConfiguracion, "regla:TIEMPO", proceso.AccionModificar),          // regla en mayúsculas
		cambio(proceso.ElementoOferta, "3372|MEDICINA|REMUNERADA", proceso.AccionRetirar),       // RENIPRESS sin 8 dígitos
		cambio(proceso.ElementoOferta, "00003372|MEDICINA|AD HONOREM", proceso.AccionRetirar),   // modalidad
		cambio(proceso.ElementoPadron, "90000001", proceso.AccionModificar),                     // sin profesión
		cambio(proceso.ElementoPadron, "90000001|MEDICINA", "BORRAR"),                           // acción
		cambio("OTRO", "x", proceso.AccionAgregar),                                              // elemento
	}
	for _, c := range invalidos {
		if errs := ValidarAlcance([]proceso.Cambio{c}); len(errs) != 1 {
			t.Errorf("%+v debe dar un error: %v", c, errs)
		}
	}
	dup := []proceso.Cambio{validos[3], cambio(proceso.ElementoPadron, "90000001|MEDICINA", proceso.AccionRetirar)}
	if errs := ValidarAlcance(dup); len(errs) != 1 || !strings.Contains(errs[0], "repetido") {
		t.Fatalf("duplicado: %v", errs)
	}
	if el := ElementosDesbloqueados(validos); len(el) != 3 {
		t.Fatalf("elementos desbloqueados: %v", el)
	}
}
