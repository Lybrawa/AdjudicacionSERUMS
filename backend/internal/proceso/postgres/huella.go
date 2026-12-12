package postgres

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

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
	// archivo no sirve como fuente, el error envuelve proceso.ErrFuenteNoValida; cualquier otro error (por
	// ejemplo, de la base) se propaga tal cual.
	CanonicoArchivo func(ctx context.Context, q plataforma.Consultor, cif *plataforma.Cifrador, versionID string) (string, error)
	// Restaurar crea una versión nueva con origen RESTAURACION a partir de una forma canónica
	// verificada y devuelve su id.
	Restaurar func(ctx context.Context, tx pgx.Tx, r Restauracion) (string, error)
}

// Restauracion son los datos de una restauración tras un incidente (RN-046).
type Restauracion struct {
	Proceso          *proceso.Proceso
	VersionCongelada string // versión del último cierre, que fue alterada
	Canonico         string // forma canónica verificada contra la huella publicada
	IncidenteID      string
	OrdenadaPor      string // Aprobador que ordenó restaurar
	Cifrador         *plataforma.Cifrador
}

// Fuentes registra la fuente de cada elemento.
var Fuentes = map[proceso.Elemento]FuenteElemento{}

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
func Huellas(ctx context.Context, q plataforma.Consultor, procesoID string) ([]proceso.HuellaGuardada, error) {
	filas, err := q.Query(ctx, `SELECT cierre, reapertura_id, elemento, version_id, algoritmo, valor, calculada_en, calculada_por
		FROM huella WHERE proceso_id = $1 ORDER BY cierre DESC, array_position(ARRAY['CONFIGURACION','OFERTA','PADRON'], elemento)`, procesoID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (proceso.HuellaGuardada, error) {
		var h proceso.HuellaGuardada
		err := f.Scan(&h.Cierre, &h.ReaperturaID, &h.Elemento, &h.VersionID, &h.Algoritmo, &h.Valor, &h.CalculadaEn, &h.CalculadaPor)
		h.CalculadaEn = h.CalculadaEn.UTC()
		return h, err
	})
}

// Recalcular calcula la huella actual de la versión congelada de cada elemento del último cierre.
func Recalcular(ctx context.Context, q plataforma.Consultor, procesoID string) ([]proceso.Comparacion, error) {
	hs, err := Huellas(ctx, q, procesoID)
	if err != nil {
		return nil, err
	}
	if len(hs) == 0 {
		return nil, proceso.Conflicto("SIN_HUELLAS", "El proceso aún no se ha cerrado: no tiene huellas")
	}
	ultimo := hs[0].Cierre
	var out []proceso.Comparacion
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
		r := proceso.Huella(texto)
		out = append(out, proceso.Comparacion{Elemento: h.Elemento, Guardada: h.Valor, Recalculada: r, Coincide: r == h.Valor})
	}
	return out, nil
}

func init() {
	Fuentes[proceso.ElementoConfiguracion] = FuenteElemento{
		Restaurar: restaurarConfiguracion,
		Vigente: func(ctx context.Context, q plataforma.Consultor, procesoID string) (string, error) {
			c, err := Vigente(ctx, q, procesoID)
			if r, ok := proceso.ComoRechazo(err); ok && r.EsNoEncontrado() {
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
				reglas := make([]proceso.ReglaCanon, len(v.Reglas))
				for i, r := range v.Reglas {
					reglas[i] = proceso.ReglaCanon{Clave: r.Clave, Valor: r.Valor, Norma: r.Norma}
				}
				hitos := make([]proceso.HitoCanon, len(v.Cronograma))
				for i, h := range v.Cronograma {
					hitos[i] = proceso.HitoCanon{Hito: h.Hito, Inicio: h.Inicio, Fin: h.Fin}
				}
				return proceso.CanonicoConfiguracion(reglas, hitos)
			}
			return "", pgx.ErrNoRows
		},
	}
}
