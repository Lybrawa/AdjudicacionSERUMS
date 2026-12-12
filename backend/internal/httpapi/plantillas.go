package httpapi

import (
	"bytes"
	"encoding/csv"
	"net/http"

	"github.com/xuri/excelize/v2"

	"serums/backend/internal/acceso"
	"serums/backend/internal/httpapi/problema"
	"serums/backend/internal/oferta"
	"serums/backend/internal/padron"
)

const tipoXLSX = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// plantillaXLSX genera un libro con una hoja y la fila de encabezados.
func plantillaXLSX(hoja string, columnas []string) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", hoja); err != nil {
		return nil, err
	}
	fila := make([]any, len(columnas))
	for i, c := range columnas {
		fila[i] = c
	}
	if err := f.SetSheetRow(hoja, "A1", &fila); err != nil {
		return nil, err
	}
	estilo, err := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	ultima, _ := excelize.CoordinatesToCellName(len(columnas), 1)
	if err := f.SetCellStyle(hoja, "A1", ultima, estilo); err != nil {
		return nil, err
	}
	// Las columnas de texto con ceros a la izquierda (RENIPRESS, DNI) se formatean como texto.
	texto, err := f.NewStyle(&excelize.Style{NumFmt: 49})
	if err != nil {
		return nil, err
	}
	if err := f.SetColStyle(hoja, "A:"+ultima[:len(ultima)-1], texto); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	if err := f.Write(&b); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// registrarPlantillas añade GET /plantillas/{tipo} (FR-008, FR-018).
func (s *Servidor) registrarPlantillas() {
	s.Ruta("GET /plantillas/{tipo}", acceso.AccionSesion, func(w http.ResponseWriter, r *http.Request) {
		var columnas []string
		tipo := r.PathValue("tipo")
		switch tipo {
		case "oferta":
			columnas = oferta.Columnas
		case "padron":
			columnas = padron.Columnas
		default:
			problema.Simple(w, http.StatusNotFound, "NO_ENCONTRADO", "Solo hay plantillas de oferta y de padrón")
			return
		}
		formato := r.URL.Query().Get("formato")
		if formato == "csv" {
			var b bytes.Buffer
			cw := csv.NewWriter(&b)
			_ = cw.Write(columnas)
			cw.Flush()
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
			w.Header().Set("Content-Disposition", `attachment; filename="plantilla-`+tipo+`.csv"`)
			_, _ = w.Write(b.Bytes())
			return
		}
		contenido, err := plantillaXLSX(tipo, columnas)
		if err != nil {
			ResponderError(w, r, s.Dep.Servicios.Rechazos, err, EntradaDe(r, "PLANTILLA_DESCARGAR", "plantilla", tipo))
			return
		}
		w.Header().Set("Content-Type", tipoXLSX)
		w.Header().Set("Content-Disposition", `attachment; filename="plantilla-`+tipo+`.xlsx"`)
		_, _ = w.Write(contenido) // #nosec G705 -- descarga attachment de XLSX generado por el servidor; nosniff y CSP default-src 'none' globales
	})
}
