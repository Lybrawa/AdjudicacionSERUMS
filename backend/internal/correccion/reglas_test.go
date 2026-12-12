package correccion

import (
	"testing"
	"time"

	"serums/backend/internal/proceso"
)

func codigo(err error) string {
	if r, ok := proceso.ComoRechazo(err); ok {
		return r.Codigo
	}
	return ""
}

// FR-083: el documento debe ser un PDF de hasta 10 MB.
func TestExigirPDF(t *testing.T) {
	casos := map[string]*Documento{
		"DOCUMENTO_INVALIDO":       {Tamano: 3, Contenido: []byte("abc")},
		"ARCHIVO_DEMASIADO_GRANDE": {Tamano: TamanoMaximoDocumento + 1},
		"":                         {Tamano: 8, Contenido: []byte("%PDF-1.7")},
	}
	for quiero, d := range casos {
		if c := codigo(ExigirPDF(d)); c != quiero {
			t.Errorf("%v: %s, quiero %s", d.Tamano, c, quiero)
		}
	}
	if c := codigo(ExigirPDF(nil)); c != "DOCUMENTO_INVALIDO" {
		t.Errorf("sin documento: %s", c)
	}
}

func TestValidarMotivo(t *testing.T) {
	if _, err := ValidarMotivo(" ab "); codigo(err) != "DATOS_INVALIDOS" {
		t.Errorf("corto: %v", err)
	}
	if m, err := ValidarMotivo("  Motivo válido "); err != nil || m != "Motivo válido" {
		t.Errorf("válido: %q %v", m, err)
	}
}

// RN-031, RN-033, RN-034, RN-038, RN-050: reglas de la reapertura.
func TestReglasDeReapertura(t *testing.T) {
	x := &Reapertura{Estado: Solicitada, SolicitadaPor: "ana"}
	if codigo(ExigirEstado(x, Confirmada)) != "ESTADO_NO_PERMITIDO" || ExigirEstado(x, Solicitada) != nil {
		t.Error("ExigirEstado")
	}
	if codigo(ExigirOtroDecisor(x, "ana", "confirmarla")) != "SOLICITANTE_NO_PUEDE_CONFIRMAR" || ExigirOtroDecisor(x, "luis", "x") != nil {
		t.Error("ExigirOtroDecisor")
	}
	listo := &proceso.Proceso{Estado: proceso.ListoParaConvocar}
	res := &Resolucion{EntradaResolucion: EntradaResolucion{Numero: "RD-1"}}
	for quiero, args := range map[string]struct {
		p                *proceso.Proceso
		usada, pendiente bool
	}{
		"RESOLUCION_YA_USADA":  {listo, true, false},
		"REAPERTURA_PENDIENTE": {listo, false, true},
		"PROCESO_NO_REABRIBLE": {&proceso.Proceso{Estado: proceso.EnPreparacion}, false, false},
		"":                     {listo, false, false},
	} {
		if c := codigo(ExigirSolicitable(args.p, res, args.usada, args.pendiente)); c != quiero {
			t.Errorf("ExigirSolicitable: %s, quiero %s", c, quiero)
		}
	}
	for err, quiero := range map[error]string{
		Inmutable(): "RESOLUCION_INMUTABLE", NoExisteResolucion(): "NO_ENCONTRADO", NoExisteReapertura(): "NO_ENCONTRADO",
		ResolucionRequerida("x"): "RESOLUCION_REQUERIDA", DatosInvalidos(nil): "DATOS_INVALIDOS",
	} {
		if codigo(err) != quiero {
			t.Errorf("%v: quiero %s", err, quiero)
		}
	}
}

func TestUltimoCierreYCompletar(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	rid := "reap"
	hs := []proceso.HuellaGuardada{
		{Cierre: 2, Elemento: proceso.ElementoConfiguracion, ReaperturaID: &rid, CalculadaEn: t0.Add(3 * time.Hour)},
		{Cierre: 2, Elemento: proceso.ElementoOferta, ReaperturaID: &rid, CalculadaEn: t0.Add(3 * time.Hour)},
		{Cierre: 1, Elemento: proceso.ElementoConfiguracion, CalculadaEn: t0},
		{Cierre: 1, Elemento: proceso.ElementoOferta, CalculadaEn: t0},
	}
	if u := UltimoCierre(hs); len(u) != 2 || u[0].Cierre != 2 {
		t.Fatalf("último cierre: %v", u)
	}
	x := &Reapertura{ID: rid, SolicitadaEn: t0.Add(time.Hour)}
	x.Completar([]proceso.Cambio{{Elemento: proceso.ElementoOferta, Clave: "k", Accion: "MODIFICAR"}}, hs)
	if len(x.HuellasNuevas) != 2 || len(x.HuellasAnteriores) != 2 || len(x.ElementosDesbloqueados) != 1 {
		t.Fatalf("completar: %+v", x)
	}
	y := &Reapertura{ID: "otra", SolicitadaEn: t0}
	y.Completar(nil, nil)
	if y.ElementosDesbloqueados == nil || y.HuellasAnteriores == nil || y.HuellasNuevas == nil {
		t.Fatal("listas vacías, no nil")
	}
}

// FR-062: el Administrador funcional ve el documento de los postulantes enmascarado.
func TestEnmascararInforme(t *testing.T) {
	inf := &Informe{
		Cambios: []CambioDetallado{
			{Cambio: proceso.Cambio{Elemento: proceso.ElementoPadron, Clave: "12345678|DNI"},
				ValorAnterior: map[string]string{"numero_documento": "12345678"}},
			{Cambio: proceso.Cambio{Elemento: proceso.ElementoPadron, Clave: "87654321"}},
			{Cambio: proceso.Cambio{Elemento: proceso.ElementoOferta, Clave: "fila-1"}},
		},
		Faltantes: []proceso.Cambio{{Elemento: proceso.ElementoPadron, Clave: "11112222|CE"}, {Elemento: proceso.ElementoOferta, Clave: "x"}},
	}
	EnmascararInforme(inf)
	if inf.Cambios[0].Clave == "12345678|DNI" || inf.Cambios[0].ValorAnterior["numero_documento"] == "12345678" ||
		inf.Cambios[1].Clave == "87654321" || inf.Cambios[2].Clave != "fila-1" || inf.Faltantes[0].Clave == "11112222|CE" || inf.Faltantes[1].Clave != "x" {
		t.Fatalf("enmascarar: %+v", inf)
	}
}
