package proceso

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
)

// ErrFuenteNoValida indica que una fuente de restauración no reproduce el contenido congelado.
var ErrFuenteNoValida = errors.New("la fuente no sirve para restaurar")

// FuenteElemento da, para un elemento del proceso, su versión aprobada vigente y la forma canónica
// de una versión. La configuración la registra este paquete; la oferta y el padrón, sus paquetes,
// para que proceso no dependa de ellos.
type FuenteElemento struct {
	// Vigente devuelve el id de la versión que se congela al cerrar ("" si no hay).
	Vigente func(ctx context.Context, q plataforma.Consultor, procesoID string) (string, error)
	// Canonico devuelve la forma canónica de esa versión (R-12).
	Canonico func(ctx context.Context, q plataforma.Consultor, versionID string) (string, error)
	// Incoherencias dice qué de la versión vigente no cumple la configuración vigente (RN-016).
	Incoherencias func(ctx context.Context, q plataforma.Consultor, procesoID string) ([]string, error)
	// CanonicoArchivo vuelve a procesar el archivo original de la versión y devuelve su forma
	// canónica (fuente de restauración, RN-046); nil si el elemento no viene de un archivo. Si el
	// archivo no sirve como fuente, el error envuelve ErrFuenteNoValida; cualquier otro error (por
	// ejemplo, de la base) se propaga tal cual.
	CanonicoArchivo func(ctx context.Context, q plataforma.Consultor, cif *plataforma.Cifrador, versionID string) (string, error)
	// Restaurar crea una versión nueva con origen RESTAURACION a partir de una forma canónica
	// verificada y devuelve su id.
	Restaurar func(ctx context.Context, tx pgx.Tx, r Restauracion) (string, error)
}

// Restauracion son los datos de una restauración tras un incidente (RN-046).
type Restauracion struct {
	Proceso          *Proceso
	VersionCongelada string // versión del último cierre, que fue alterada
	Canonico         string // forma canónica verificada contra la huella publicada
	IncidenteID      string
	OrdenadaPor      string // Aprobador que ordenó restaurar
	Cifrador         *plataforma.Cifrador
}

// ElementosCierre son los elementos que se congelan, en orden.
var ElementosCierre = []Elemento{ElementoConfiguracion, ElementoOferta, ElementoPadron}

// Fuentes registra la fuente de cada elemento.
var Fuentes = map[Elemento]FuenteElemento{}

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

// Snapshot comprime la forma canónica con gzip y la cifra (R-12, R-24).
func Snapshot(cif *plataforma.Cifrador, canonico string) ([]byte, error) {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write([]byte(canonico)); err != nil {
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return cif.Cifrar(b.Bytes()), nil
}

// LeerSnapshot descifra y descomprime un snapshot.
func LeerSnapshot(cif *plataforma.Cifrador, snapshot []byte) (string, error) {
	claro, err := cif.Descifrar(snapshot)
	if err != nil {
		return "", err
	}
	r, err := gzip.NewReader(bytes.NewReader(claro))
	if err != nil {
		return "", err
	}
	texto, err := io.ReadAll(r)
	return string(texto), err
}

// Huellas devuelve las huellas de todos los cierres del proceso, el último primero (RN-035).
func Huellas(ctx context.Context, q plataforma.Consultor, procesoID string) ([]HuellaGuardada, error) {
	filas, err := q.Query(ctx, `SELECT cierre, reapertura_id, elemento, version_id, algoritmo, valor, calculada_en, calculada_por
		FROM huella WHERE proceso_id = $1 ORDER BY cierre DESC, array_position(ARRAY['CONFIGURACION','OFERTA','PADRON'], elemento)`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (HuellaGuardada, error) {
		var h HuellaGuardada
		err := f.Scan(&h.Cierre, &h.ReaperturaID, &h.Elemento, &h.VersionID, &h.Algoritmo, &h.Valor, &h.CalculadaEn, &h.CalculadaPor)
		h.CalculadaEn = h.CalculadaEn.UTC()
		return h, err
	})
}

// Comparacion es el resultado de verificar un elemento.
type Comparacion struct {
	Elemento    Elemento `json:"elemento"`
	Guardada    string   `json:"guardada"`
	Publicada   *string  `json:"publicada"`
	Recalculada string   `json:"recalculada"`
	Coincide    bool     `json:"coincide"`
}

// Recalcular calcula la huella actual de la versión congelada de cada elemento del último cierre.
func Recalcular(ctx context.Context, q plataforma.Consultor, procesoID string) ([]Comparacion, error) {
	hs, err := Huellas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	if len(hs) == 0 {
		return nil, NuevoRechazo(http.StatusConflict, "SIN_HUELLAS", "El proceso aún no se ha cerrado: no tiene huellas")
	}
	ultimo := hs[0].Cierre
	var out []Comparacion
	for _, h := range hs {
		if h.Cierre != ultimo {
			break
		}
		f, ok := Fuentes[h.Elemento]
		if !ok {
			continue
		}
		texto, err := f.Canonico(ctx, q, h.VersionID)
		if err != nil {
			return nil, err
		}
		r := Huella(texto)
		out = append(out, Comparacion{Elemento: h.Elemento, Guardada: h.Valor, Recalculada: r, Coincide: r == h.Valor})
	}
	return out, nil
}

// CompararConGuardadas recalcula y dice si todas coinciden (SC-008).
func CompararConGuardadas(ctx context.Context, q plataforma.Consultor, procesoID string) ([]Comparacion, bool, error) {
	cs, err := Recalcular(ctx, q, procesoID)
	if err != nil {
		return nil, false, err
	}
	todas := true
	for _, c := range cs {
		todas = todas && c.Coincide
	}
	return cs, todas, nil
}

func init() {
	Fuentes[ElementoConfiguracion] = FuenteElemento{
		Restaurar: restaurarConfiguracion,
		Vigente: func(ctx context.Context, q plataforma.Consultor, procesoID string) (string, error) {
			c, err := Vigente(ctx, q, procesoID)
			if r, ok := ComoRechazo(err); ok && r.Status == http.StatusNotFound {
				return "", nil
			}
			if err != nil {
				return "", err
			}
			return c.ID, nil
		},
		Canonico: func(ctx context.Context, q plataforma.Consultor, versionID string) (string, error) {
			var procesoID string
			if err := q.QueryRow(ctx, `SELECT proceso_id FROM configuracion_version WHERE id = $1`, versionID).Scan(&procesoID); err != nil {
				return "", err
			}
			vs, err := Versiones(ctx, q, procesoID, false)
			if err != nil {
				return "", err
			}
			for _, v := range vs {
				if v.ID != versionID {
					continue
				}
				reglas := make([]ReglaCanon, len(v.Reglas))
				for i, r := range v.Reglas {
					reglas[i] = ReglaCanon{Clave: r.Clave, Valor: r.Valor, Norma: r.Norma}
				}
				hitos := make([]HitoCanon, len(v.Cronograma))
				for i, h := range v.Cronograma {
					hitos[i] = HitoCanon{Hito: h.Hito, Inicio: h.Inicio, Fin: h.Fin}
				}
				return CanonicoConfiguracion(reglas, hitos)
			}
			return "", pgx.ErrNoRows
		},
	}
}
