package integridad

import (
	"errors"
	"strings"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/proceso"
)

func codigo(err error) string {
	var r *proceso.Rechazo
	if errors.As(err, &r) {
		return r.Codigo
	}
	return ""
}

func TestReglasDelIncidente(t *testing.T) {
	if ExigirAbierto(Abierto) != nil || codigo(ExigirAbierto(Restaurado)) != "INCIDENTE_NO_ABIERTO" {
		t.Error("ExigirAbierto")
	}
	if ExigirResoluble(Restaurado) != nil || ExigirResoluble(EsperandoResolucion) != nil ||
		codigo(ExigirResoluble(Abierto)) != "INCIDENTE_NO_RESOLUBLE" {
		t.Error("ExigirResoluble")
	}
	if codigo(NoEncontrado()) != "NO_ENCONTRADO" || codigo(AvisoNoEncontrado()) != "NO_ENCONTRADO" {
		t.Error("no encontrado")
	}
	if n, d, err := ValidarResolucion("  RD 1-2026 ", " Se restauró "); err != nil || n != "RD 1-2026" || d != "Se restauró" {
		t.Errorf("válida: %q %q %v", n, d, err)
	}
	for _, c := range [][2]string{{"R", "Se restauró"}, {"RD 1", "x"}, {strings.Repeat("9", 81), "Se restauró"}} {
		if _, _, err := ValidarResolucion(c[0], c[1]); codigo(err) != "DATOS_INVALIDOS" {
			t.Errorf("%q: %v", c, err)
		}
	}
	if SolicitadoPor(auditoria.Entrada{}) != auditoria.UsuarioSistema || SolicitadoPor(auditoria.Entrada{Usuario: "a", Rol: "r"}) != "a (r)" {
		t.Error("SolicitadoPor")
	}
	p := &proceso.Proceso{Anio: 2026, Periodo: "II"}
	if !strings.Contains(TextoAviso(p, []string{"oferta", "padron"}), "2026-II: no coincide la huella de oferta, padron") ||
		!strings.Contains(DescripcionIncidente([]string{"oferta"}), "alteración en: oferta.") {
		t.Error("textos")
	}
	var i InformeImpacto
	i.Completar()
	if i.RegistrosAlterados == nil || i.AdjudicacionesAfectadas == nil {
		t.Error("Completar")
	}
}

func TestComparacionPublica(t *testing.T) {
	c := proceso.Comparacion{Elemento: proceso.ElementoOferta, Guardada: "a", Recalculada: "a", Coincide: true}
	if r := ComparacionPublica(c, nil); !r.Coincide || r.Publicada != nil {
		t.Errorf("sin copia pública: %+v", r)
	}
	if r := ComparacionPublica(c, map[string]string{"oferta": "b"}); r.Coincide || *r.Publicada != "b" {
		t.Errorf("publicada distinta: %+v", r)
	}
	if r := ComparacionPublica(c, map[string]string{"oferta": "a"}); !r.Coincide {
		t.Errorf("publicada igual: %+v", r)
	}
}

func TestHuellasPublicadas(t *testing.T) {
	archivo := []byte(`[{"secuencia":1,"tipo":"CIERRE","huellas":{"oferta":"a"}},
		{"secuencia":2,"tipo":"INCIDENTE","huellas":{"oferta":"x"}}]`)
	if h, err := HuellasPublicadas(archivo, 1); err != nil || h["oferta"] != "a" {
		t.Fatalf("%v %v", h, err)
	}
	if _, err := HuellasPublicadas(archivo, 3); !errors.Is(err, ErrCopiaAtrasada) {
		t.Fatalf("atrasada: %v", err)
	}
	if h, err := HuellasPublicadas([]byte(`[{"secuencia":1,"tipo":"INCIDENTE"}]`), 1); err != nil || h != nil {
		t.Fatalf("solo incidentes: %v %v", h, err)
	}
	if _, err := HuellasPublicadas([]byte(`{`), 1); err == nil {
		t.Fatal("JSON roto")
	}
}
