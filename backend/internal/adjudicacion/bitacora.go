package adjudicacion

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// HashGenesis es el hash_anterior del primer evento de una sala.
var HashGenesis = strings.Repeat("0", 64)

// EventoBitacora representa una entrada encadenada de evento_sala (Instructivo 10.2.7).
type EventoBitacora struct {
	ID           int64           `json:"id"`
	SalaID       string          `json:"salaId"`
	Secuencia    int64           `json:"secuencia"`
	Tipo         string          `json:"tipo"`
	Actor        string          `json:"actor"`
	Rol          string          `json:"rol"`
	Payload      json.RawMessage `json:"payload"`
	OcurridoEn   time.Time       `json:"ocurridoEn"`
	HashAnterior string          `json:"hashAnterior"`
	Hash         string          `json:"hash"`
}

// canonicalizarJSON normaliza espacios y orden de claves para que el hash coincida
// exactamente antes y después de persistir en PostgreSQL jsonb.
func canonicalizarJSON(raw []byte) string {
	var v any
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil {
		return string(raw)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

// CalcularHashEvento produce el SHA-256 encadenado de un evento de sala.
func CalcularHashEvento(hashAnterior, salaID string, secuencia int64, tipo, actor, rol string, ocurridoEn time.Time, payload []byte) string {
	base := fmt.Sprintf("%s|%s|%d|%s|%s|%s|%s|%s",
		hashAnterior, salaID, secuencia, tipo, actor, rol,
		ocurridoEn.UTC().Truncate(time.Microsecond).Format(time.RFC3339Nano),
		canonicalizarJSON(payload))
	sum := sha256.Sum256([]byte(base))
	return hex.EncodeToString(sum[:])
}

// VerificarCadena comprueba que la secuencia sea contigua desde 1 y cada hash enlace con el anterior.
func VerificarCadena(eventos []EventoBitacora) bool {
	anterior := HashGenesis
	for i, e := range eventos {
		if e.Secuencia != int64(i+1) || e.HashAnterior != anterior {
			return false
		}
		esperado := CalcularHashEvento(e.HashAnterior, e.SalaID, e.Secuencia, e.Tipo, e.Actor, e.Rol, e.OcurridoEn, e.Payload)
		if e.Hash != esperado {
			return false
		}
		anterior = e.Hash
	}
	return true
}

// HuellaObjeto calcula un SHA-256 hexadecimal determinista sobre cualquier estructura JSON.
func HuellaObjeto(v any) string {
	b, _ := json.Marshal(v)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
