// Package auditoria lleva el registro encadenado de todas las acciones (R-10, RNF-12).
package auditoria

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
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

func detalleCanonico(d map[string]any) []byte {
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
		string(detalleCanonico(e.Detalle)),
	}
	for i, c := range campos {
		campos[i] = strings.NewReplacer(`\`, `\\`, "|", `\|`).Replace(c)
	}
	suma := sha256.Sum256([]byte(strings.Join(campos, "|")))
	return hex.EncodeToString(suma[:])
}

// VerificarRegistros recorre la cadena en orden y devuelve el id de la primera entrada rota.
func VerificarRegistros(regs []Registro) (int64, bool) {
	anterior := HashInicial
	for _, r := range regs {
		if r.HashAnterior != anterior || CalcularHash(anterior, r.Entrada) != r.Hash {
			return r.ID, false
		}
		anterior = r.Hash
	}
	return 0, true
}

// claveBloqueo serializa las inserciones en la cadena (pg_advisory_xact_lock).
const claveBloqueo int64 = 0x5e_a0d1_7000

// Registrar inserta la entrada en la misma transacción de la acción: toma la última entrada con
// bloqueo, calcula el hash y la inserta.
func Registrar(ctx context.Context, tx pgx.Tx, e Entrada) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", claveBloqueo); err != nil {
		return err
	}
	anterior := HashInicial
	err := tx.QueryRow(ctx, "SELECT hash FROM auditoria ORDER BY id DESC LIMIT 1").Scan(&anterior)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if e.OcurridoEn.IsZero() {
		e.OcurridoEn = time.Now()
	}
	e.OcurridoEn = e.OcurridoEn.UTC().Truncate(time.Microsecond)
	if e.Resultado == "" {
		e.Resultado = Permitido
	}
	if e.Rol == "" {
		e.Rol = "-"
	}
	// Se normaliza el detalle a como quedará al releerlo de jsonb.
	e.Detalle = normalizarDetalle(e.Detalle)
	hash := CalcularHash(anterior, e)
	_, err = tx.Exec(ctx, `INSERT INTO auditoria
		(ocurrido_en, usuario, rol, ip, accion, elemento_tipo, elemento_id, resultado, detalle, hash_anterior, hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		e.OcurridoEn, e.Usuario, e.Rol, e.IP, e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado,
		detalleCanonico(e.Detalle), anterior, hash)
	return err
}

func normalizarDetalle(d map[string]any) map[string]any {
	if len(d) == 0 {
		return nil
	}
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(detalleCanonico(d)))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil {
		return nil
	}
	return m
}

// VerificarCadena recorre toda la tabla y devuelve el id de la primera entrada rota.
func VerificarCadena(ctx context.Context, q plataforma.Consultor) (int64, bool, error) {
	filas, err := q.Query(ctx, `SELECT id, ocurrido_en, usuario, rol, ip, accion, elemento_tipo,
		elemento_id, resultado, detalle, hash_anterior, hash FROM auditoria ORDER BY id`)
	if err != nil {
		return 0, false, err
	}
	defer filas.Close()
	anterior := HashInicial
	for filas.Next() {
		var r Registro
		var detalle []byte
		if err := filas.Scan(&r.ID, &r.Entrada.OcurridoEn, &r.Entrada.Usuario, &r.Entrada.Rol,
			&r.Entrada.IP, &r.Entrada.Accion, &r.Entrada.ElementoTipo, &r.Entrada.ElementoID,
			&r.Entrada.Resultado, &detalle, &r.HashAnterior, &r.Hash); err != nil {
			return 0, false, err
		}
		r.Entrada.Detalle = decodificarDetalle(detalle)
		if r.HashAnterior != anterior || CalcularHash(anterior, r.Entrada) != r.Hash {
			return r.ID, false, nil
		}
		anterior = r.Hash
	}
	return 0, true, filas.Err()
}

func decodificarDetalle(b []byte) map[string]any {
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil || len(m) == 0 {
		return nil
	}
	return m
}
