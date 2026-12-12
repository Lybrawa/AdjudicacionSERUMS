package carga

import (
	"testing"

	"serums/backend/internal/acceso"
)

func TestCompletarFijaValoresPorDefecto(t *testing.T) {
	uno, dos := 1, 2
	c := &Carga{NombreArchivo: "oferta.xlsx", Contenido: []byte("x")}
	c.Completar([]ErrorFila{{Fila: &uno}, {Fila: &uno}, {Fila: &dos}, {}})
	if c.AnalisisAntivirus != AnalisisPendiente || c.Origen != "ARCHIVO" || c.Formato != "XLSX" ||
		c.SHA256Archivo != SHA256([]byte("x")) || c.FilasConError != 2 {
		t.Fatalf("carga completada mal: %+v", c)
	}
	d := &Carga{NombreArchivo: "notas.pdf", Origen: "RESTAURACION", AnalisisAntivirus: AnalisisLimpio, FilasConError: 9}
	d.Completar(nil)
	if d.Formato != "OTRO" || d.Origen != "RESTAURACION" || d.AnalisisAntivirus != AnalisisLimpio ||
		d.SHA256Archivo != "" || d.FilasConError != 9 {
		t.Fatalf("no respetó lo ya fijado: %+v", d)
	}
}

// FR-083
func TestMotivoNoEntregable(t *testing.T) {
	casos := []struct {
		a      Almacenado
		motivo string
	}{
		{Almacenado{Analisis: AnalisisInfectado, Cifrado: []byte{1}}, "ARCHIVO_INFECTADO"},
		{Almacenado{Analisis: AnalisisPendiente, Cifrado: []byte{1}}, "ARCHIVO_SIN_ANALIZAR"},
		{Almacenado{Analisis: AnalisisPendiente}, "ARCHIVO_NO_CONSERVADO"},
		{Almacenado{Analisis: AnalisisLimpio, Cifrado: []byte{1}}, ""},
	}
	for _, c := range casos {
		if m := c.a.MotivoNoEntregable(); m != c.motivo {
			t.Errorf("%+v: motivo %q, se esperaba %q", c.a, m, c.motivo)
		}
	}
}

// R-11
func TestPuedeVerReporte(t *testing.T) {
	inst := "INST-1"
	otra := "INST-2"
	propia := Quien{Roles: []string{acceso.RolInstitucion}, InstitucionID: inst}
	casos := []struct {
		inst *string
		q    Quien
		ok   bool
	}{
		{&inst, propia, true},
		{&otra, propia, false},
		{nil, propia, false},
		{&otra, Quien{Roles: []string{acceso.RolInstitucion, acceso.RolAdministrador}}, true},
		{&otra, Quien{Roles: []string{acceso.RolAprobador}}, true},
	}
	for i, c := range casos {
		if PuedeVerReporte(c.inst, c.q) != c.ok {
			t.Errorf("caso %d: se esperaba %v", i, c.ok)
		}
	}
}
