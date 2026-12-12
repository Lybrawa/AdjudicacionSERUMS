// Package auditoria contiene las entidades del registro encadenado de todas las acciones (R-10,
// RNF-12) y el cálculo de su hash (anillo de entidades, ADR 0001). La consulta está en
// auditoria/casosdeuso y el SQL en auditoria/postgres.
package auditoria

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"
)

// Resultados posibles de una entrada.
const (
	Permitido = "PERMITIDO"
	Rechazado = "RECHAZADO"
)

// HashInicial es el hash_anterior de la primera entrada.
var HashInicial = strings.Repeat("0", 64)

// UsuarioSistema registra las acciones automáticas (verificador periódico, incidentes).
const UsuarioSistema = "sistema"

// Entrada es una acción a auditar. Detalle nunca lleva datos personales del padrón.
type Entrada struct {
	OcurridoEn   time.Time
	Usuario      string
	Rol          string
	IP           string
	Accion       string
	ElementoTipo string
	ElementoID   string
	Resultado    string
	Detalle      map[string]any
}

// Registro es una entrada ya guardada.
type Registro struct {
	ID           int64
	Entrada      Entrada
	HashAnterior string
	Hash         string
}

const formatoFecha = "2006-01-02T15:04:05.000000Z"

// DetalleCanonico es el detalle en JSON con las claves ordenadas, como entra en el hash.
func DetalleCanonico(d map[string]any) []byte {
	if len(d) == 0 {
		return []byte("{}")
	}
	// json.Marshal ordena las claves de los mapas; los números se escriben igual al releerlos
	// porque se decodifican con UseNumber.
	b, err := json.Marshal(d)
	if err != nil {
		return []byte("{}")
	}
	return b
}

// CalcularHash = SHA-256(hash_anterior + campos canónicos de la entrada).
func CalcularHash(anterior string, e Entrada) string {
	campos := []string{
		anterior,
		e.OcurridoEn.UTC().Format(formatoFecha),
		e.Usuario, e.Rol, e.IP, e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado,
		string(DetalleCanonico(e.Detalle)),
	}
	for i, c := range campos {
		campos[i] = strings.NewReplacer(`\`, `\\`, "|", `\|`).Replace(c)
	}
	suma := sha256.Sum256([]byte(strings.Join(campos, "|")))
	return hex.EncodeToString(suma[:])
}

// Verificador comprueba la cadena entrada por entrada, en orden, sin tenerla toda en memoria.
type Verificador struct{ anterior string }

// Siguiente indica si r continúa la cadena: su hash anterior es el de la entrada previa y su hash
// coincide con el recalculado.
func (v *Verificador) Siguiente(r Registro) bool {
	if v.anterior == "" {
		v.anterior = HashInicial
	}
	if r.HashAnterior != v.anterior || CalcularHash(v.anterior, r.Entrada) != r.Hash {
		return false
	}
	v.anterior = r.Hash
	return true
}

// VerificarRegistros recorre la cadena en orden y devuelve el id de la primera entrada rota.
func VerificarRegistros(regs []Registro) (int64, bool) {
	var v Verificador
	for _, r := range regs {
		if !v.Siguiente(r) {
			return r.ID, false
		}
	}
	return 0, true
}

// Preparar fija los valores que se guardan: la hora (ahora, si no viene) en UTC y en microsegundos
// como la guarda la base, el resultado PERMITIDO, el rol «-» y el detalle tal como quedará al
// releerlo.
func Preparar(e Entrada, ahora time.Time) Entrada {
	if e.OcurridoEn.IsZero() {
		e.OcurridoEn = ahora
	}
	e.OcurridoEn = e.OcurridoEn.UTC().Truncate(time.Microsecond)
	if e.Resultado == "" {
		e.Resultado = Permitido
	}
	if e.Rol == "" {
		e.Rol = "-"
	}
	e.Detalle = normalizarDetalle(e.Detalle)
	return e
}

func normalizarDetalle(d map[string]any) map[string]any {
	if len(d) == 0 {
		return nil
	}
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(DetalleCanonico(d)))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil {
		return nil
	}
	return m
}

// DecodificarDetalle lee el detalle guardado en jsonb con los números como json.Number.
func DecodificarDetalle(b []byte) map[string]any {
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil || len(m) == 0 {
		return nil
	}
	return m
}
