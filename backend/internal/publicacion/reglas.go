package publicacion

import (
	"encoding/json"
	"time"

	"serums/backend/internal/proceso"
)

// ArchivosPlantilla son los archivos del sitio público que se copian en el primer envío.
var ArchivosPlantilla = []string{"index.html", "app.js", "estilos.css", "_headers", "verificar.sh"}

// RutaIndice es el índice de procesos del sitio público.
const RutaIndice = "procesos/indice.json"

// RutaClavePublica es la clave pública con la que un tercero verifica las firmas.
const RutaClavePublica = "clave-publica.pem"

// RutaProceso es el archivo del sitio público con las filas del proceso (p. ej. procesos/2026-II.json).
func RutaProceso(nombre string) string { return "procesos/" + nombre + ".json" }

// EsperaPorDefecto es cuánto esperar antes del intento n+1 de una fila: 2^n s, con un tope de 10 min.
func EsperaPorDefecto(n int) time.Duration {
	d := time.Duration(1<<min(n, 10)) * time.Second
	return min(d, 10*time.Minute)
}

// Pendiente es una fila guardada que aún no tiene un envío OK.
type Pendiente struct {
	ProcesoID, Nombre string
	Secuencia         int
	Intentos          int
	// Transcurrido desde el último intento, medido con el reloj de la base (nil si no hubo).
	Transcurrido *time.Duration
}

// ArchivoProceso arma el archivo público del proceso con los textos JSON de sus filas, en orden.
func ArchivoProceso(textos []string) ([]byte, error) {
	lista := make([]json.RawMessage, len(textos))
	for i, t := range textos {
		lista[i] = json.RawMessage(t)
	}
	return json.MarshalIndent(lista, "", "  ")
}

// Indice arma el índice con los nombres de los procesos publicados.
func Indice(nombres []string) ([]byte, error) {
	if nombres == nil {
		nombres = []string{}
	}
	return json.Marshal(map[string]any{"procesos": nombres})
}

// ClaveElemento es la clave de cada elemento en las huellas de una fila pública.
var ClaveElemento = map[proceso.Elemento]string{
	proceso.ElementoConfiguracion: "configuracion", proceso.ElementoOferta: "oferta", proceso.ElementoPadron: "padron",
}

// HuellasPorClave convierte las huellas de un cierre a las claves de la fila pública.
func HuellasPorClave(hs []proceso.HuellaGuardada) map[string]string {
	out := map[string]string{}
	for _, h := range hs {
		if k, ok := ClaveElemento[h.Elemento]; ok {
			out[k] = h.Valor
		}
	}
	return out
}

// Publicacion es una fila con su estado de envío (esquema Publicacion del contrato).
type Publicacion struct {
	Secuencia    int             `json:"secuencia"`
	Tipo         string          `json:"tipo"`
	Contenido    json.RawMessage `json:"contenido"`
	HashAnterior *string         `json:"hash_anterior"`
	Hash         string          `json:"hash"`
	Firma        string          `json:"firma"`
	Publicada    bool            `json:"publicada"`
	CommitSHA    *string         `json:"commit_sha"`
}
