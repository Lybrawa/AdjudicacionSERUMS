package proceso

import (
	"errors"
	"time"
)

// ErrFuenteNoValida indica que una fuente de restauración no reproduce el contenido congelado.
var ErrFuenteNoValida = errors.New("la fuente no sirve para restaurar")

// ElementosCierre son los elementos que se congelan, en orden.
var ElementosCierre = []Elemento{ElementoConfiguracion, ElementoOferta, ElementoPadron}

// HuellaGuardada es una huella guardada (esquema Huella del contrato).
type HuellaGuardada struct {
	Cierre       int       `json:"cierre"`
	ReaperturaID *string   `json:"reapertura_id"`
	Elemento     Elemento  `json:"elemento"`
	VersionID    string    `json:"version_id"`
	Algoritmo    string    `json:"algoritmo"`
	Valor        string    `json:"valor"`
	CalculadaEn  time.Time `json:"calculada_en"`
	CalculadaPor string    `json:"calculada_por"`
}

// Comparacion es el resultado de verificar un elemento.
type Comparacion struct {
	Elemento    Elemento `json:"elemento"`
	Guardada    string   `json:"guardada"`
	Publicada   *string  `json:"publicada"`
	Recalculada string   `json:"recalculada"`
	Coincide    bool     `json:"coincide"`
}
