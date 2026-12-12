package casosdeuso

import "serums/backend/internal/carga"

// MaxErroresRespuesta es cuántos errores trae la respuesta; el reporte CSV los trae todos.
const MaxErroresRespuesta = 100

// ErrorJSON es el esquema ErrorCarga del contrato.
type ErrorJSON struct {
	Fila         *int    `json:"fila"`
	Columna      *string `json:"columna"`
	Valor        *string `json:"valor"`
	CodigoMotivo string  `json:"codigo_motivo"`
	Motivo       string  `json:"motivo"`
}

// Resultado es el esquema ResultadoCarga del contrato, común a la oferta y al padrón.
type Resultado struct {
	CargaID       string      `json:"carga_id"`
	Estado        string      `json:"estado"`
	FilasTotales  int         `json:"filas_totales"`
	FilasConError int         `json:"filas_con_error"`
	SHA256        string      `json:"sha256_archivo,omitempty"`
	VersionID     *string     `json:"version_id"`
	PadronVersion any         `json:"padron_version,omitempty"`
	Totales       any         `json:"totales,omitempty"`
	Errores       []ErrorJSON `json:"errores"`
	URLReporte    *string     `json:"url_reporte"`
}

// Aceptada indica si la carga se incorporó.
func (r *Resultado) Aceptada() bool { return r.Estado == carga.EstadoAceptada }

func texto(s string) *string { return &s }

// ErroresJSON convierte los primeros MaxErroresRespuesta errores al esquema del contrato.
func ErroresJSON(errs []carga.ErrorFila) []ErrorJSON {
	out := make([]ErrorJSON, 0, min(len(errs), MaxErroresRespuesta))
	for i, e := range errs {
		if i == MaxErroresRespuesta {
			break
		}
		j := ErrorJSON{Fila: e.Fila, CodigoMotivo: e.Codigo, Motivo: e.Motivo}
		if e.Columna != "" {
			j.Columna = texto(e.Columna)
		}
		if e.Valor != "" {
			j.Valor = texto(e.Valor)
		}
		out = append(out, j)
	}
	return out
}

// ResultadoConErrores arma la respuesta de una carga que no se incorporó.
func ResultadoConErrores(k *carga.Carga, errs []carga.ErrorFila) *Resultado {
	return &Resultado{CargaID: k.ID, Estado: k.Estado, FilasTotales: k.FilasTotales, FilasConError: k.FilasConError,
		SHA256: k.SHA256Archivo, Errores: ErroresJSON(errs), URLReporte: texto("/api/v1/cargas/" + k.ID + "/reporte")}
}
