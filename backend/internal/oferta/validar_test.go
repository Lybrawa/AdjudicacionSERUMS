package oferta

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"serums/backend/internal/carga"
)

func catalogoPrueba() *Catalogo {
	c := NuevoCatalogo()
	c.AgregarInstitucion("DIRESA-AYACUCHO")
	c.AgregarInstitucion("ESSALUD")
	c.AgregarUbigeo("050101", "AYACUCHO", "HUAMANGA", "AYACUCHO")
	c.AgregarUbigeo("150101", "LIMA", "LIMA", "LIMA")
	c.AgregarEstablecimiento("00003372", "050101", "DIRESA-AYACUCHO")
	c.AgregarEstablecimiento("00001721", "150101", "ESSALUD")
	c.AgregarProfesion("MEDICINA", "Medicina Humana")
	c.AgregarProfesion("ENFERMERIA", "Enfermería")
	c.AgregarProfesion("MEDICINA_VETERINARIA", "Medicina Veterinaria")
	c.Admitir("MEDICINA", "ENFERMERIA")
	return c
}

// fila arma una fila válida y aplica cambios por nombre de columna.
func fila(n int, cambios map[string]string) carga.Fila {
	base := map[string]string{
		"proceso": "2026-II", "institucion": "DIRESA-AYACUCHO", "codigo_renipress": "00003372",
		"establecimiento": "P.S. Ejemplo", "departamento": "AYACUCHO", "provincia": "HUAMANGA",
		"distrito": "AYACUCHO", "profesion": "MEDICINA", "modalidad": "REMUNERADA",
		"grado_dificultad": "GD-3", "cantidad": "1",
	}
	for k, v := range cambios {
		base[k] = v
	}
	valores := make([]string, len(Columnas))
	for i, c := range Columnas {
		valores[i] = base[c]
	}
	return carga.Fila{Numero: n, Valores: valores}
}

func resumen(errs []carga.ErrorFila) []string {
	var out []string
	for _, e := range errs {
		f := 0
		if e.Fila != nil {
			f = *e.Fila
		}
		out = append(out, fmt.Sprintf("%d:%s:%s", f, e.Columna, e.Codigo))
	}
	sort.Strings(out)
	return out
}

func TestFilaValidaProducePlaza(t *testing.T) {
	plazas, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, nil),
		// RN-020: tildes, mayúsculas, espacios y nombre de profesión en vez del código.
		fila(3, map[string]string{"departamento": "  ayacúcho ", "profesion": "enfermería",
			"modalidad": "equivalente", "grado_dificultad": "4", "codigo_renipress": "3372", "cantidad": "2"}),
	})
	if len(errs) > 0 {
		t.Fatalf("errores inesperados: %v", resumen(errs))
	}
	if len(plazas) != 2 {
		t.Fatalf("esperaba 2 plazas, obtuve %d", len(plazas))
	}
	p := plazas[1]
	if p.CodigoRenipress != "00003372" || p.Profesion != "ENFERMERIA" || p.Modalidad != "EQUIVALENTE" ||
		p.Grado != "GD-4" || p.Cantidad != 2 || p.Ubigeo != "050101" || p.InstitucionID != "DIRESA-AYACUCHO" || p.FilaOrigen != 3 {
		t.Fatalf("plaza normalizada incorrecta: %+v", p)
	}
}

// Un caso por código de contracts/plantilla-oferta.md; cada fila da exactamente su error.
// RN-008: cada plaza pertenece a una institución ofertante existente y dueña del establecimiento.
func TestUnErrorPorCodigo(t *testing.T) {
	casos := []struct {
		cambios  map[string]string
		esperado string
	}{
		{map[string]string{"proceso": "2025-I"}, "proceso:PROCESO_DISTINTO"},
		{map[string]string{"institucion": ""}, "institucion:CAMPO_VACIO"},
		{map[string]string{"institucion": "DIRESA-INEXISTENTE"}, "institucion:INSTITUCION_DESCONOCIDA"},
		// RN-019: la institución debe ser la dueña del establecimiento.
		{map[string]string{"institucion": "ESSALUD"}, "institucion:INSTITUCION_NO_CORRESPONDE"},
		{map[string]string{"codigo_renipress": "99999999"}, "codigo_renipress:ESTABLECIMIENTO_INEXISTENTE"},
		{map[string]string{"distrito": "DISTRITO EQUIVOCADO"}, "distrito:UBICACION_INCOHERENTE"},
		{map[string]string{"provincia": "CANGALLO"}, "provincia:UBICACION_INCOHERENTE"},
		{map[string]string{"profesion": "MEDICINA_VETERINARIA"}, "profesion:PROFESION_NO_ADMITIDA"},
		{map[string]string{"profesion": "ASTRONOMIA"}, "profesion:PROFESION_NO_ADMITIDA"},
		{map[string]string{"modalidad": "AD HONOREM"}, "modalidad:MODALIDAD_INVALIDA"},
		{map[string]string{"grado_dificultad": "GD-9"}, "grado_dificultad:GRADO_INVALIDO"},
		{map[string]string{"cantidad": "0"}, "cantidad:CANTIDAD_NO_POSITIVA"},
		{map[string]string{"cantidad": "-3"}, "cantidad:CANTIDAD_NO_POSITIVA"},
		{map[string]string{"cantidad": "dos"}, "cantidad:CANTIDAD_NO_POSITIVA"},
		{map[string]string{"cantidad": ""}, "cantidad:CAMPO_VACIO"},
		{map[string]string{"departamento": ""}, "departamento:CAMPO_VACIO"},
	}
	for _, c := range casos {
		plazas, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{fila(7, c.cambios)})
		got := strings.Join(resumen(errs), ",")
		if got != "7:"+c.esperado {
			t.Errorf("%v: esperaba 7:%s, obtuve [%s]", c.cambios, c.esperado, got)
		}
		if len(plazas) != 0 {
			t.Errorf("%v: una fila con error no produce plaza", c.cambios)
		}
	}
}

// RN-021: dos filas con el mismo establecimiento, profesión y modalidad dan DUPLICADO en ambas.
func TestDuplicadoEnAmbasFilas(t *testing.T) {
	_, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, nil),
		fila(3, map[string]string{"modalidad": "EQUIVALENTE"}),
		fila(4, map[string]string{"profesion": "medicina", "codigo_renipress": "3372", "cantidad": "5"}),
	})
	got := strings.Join(resumen(errs), ",")
	if got != "2:codigo_renipress:DUPLICADO,4:codigo_renipress:DUPLICADO" {
		t.Fatalf("duplicado: %s", got)
	}
}

// Se informan todos los errores, no solo el primero; una fila puede tener varios independientes.
func TestTodosLosErrores(t *testing.T) {
	_, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, map[string]string{"modalidad": "X", "cantidad": "0"}),
		fila(3, map[string]string{"institucion": "NADIE"}),
		fila(4, map[string]string{"profesion": "ENFERMERIA"}),
	})
	got := strings.Join(resumen(errs), ",")
	if got != "2:cantidad:CANTIDAD_NO_POSITIVA,2:modalidad:MODALIDAD_INVALIDA,3:institucion:INSTITUCION_DESCONOCIDA" {
		t.Fatalf("errores: %s", got)
	}
}

// Sin establecimiento conocido no se revisa la ubicación (un solo error, sin cascada).
func TestSinCascadaDeErrores(t *testing.T) {
	_, errs := Validar(catalogoPrueba(), "2026-II", []carga.Fila{
		fila(2, map[string]string{"codigo_renipress": "99999999", "distrito": "OTRO"}),
	})
	if got := strings.Join(resumen(errs), ","); got != "2:codigo_renipress:ESTABLECIMIENTO_INEXISTENTE" {
		t.Fatalf("esperaba un solo error: %s", got)
	}
}
