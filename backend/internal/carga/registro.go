package carga

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
)

// Estados de una carga (RN-029).
const (
	EstadoRechazada  = "RECHAZADA"
	EstadoConErrores = "CON_ERRORES"
	EstadoAceptada   = "ACEPTADA"
	EstadoAprobada   = "APROBADA"
	EstadoNoAprobada = "NO_APROBADA"
)

// Carga es un intento de carga de archivo, en cualquier estado.
type Carga struct {
	ID              string
	ProcesoID       string
	Tipo            string // OFERTA o PADRON
	InstitucionID   string
	ReaperturaID    string
	NombreArchivo   string
	Formato         string // XLSX, CSV u OTRO
	TamanoBytes     int64
	SHA256Archivo   string // vacío si superó el tamaño máximo
	SHA256Declarado string
	Contenido       []byte // en claro; nil si superó el tamaño máximo
	Estado          string
	MotivoEstado    string
	FilasTotales    int
	FilasConError   int
	SubidoPor       string
	SubidoEn        time.Time
	Origen          string // ARCHIVO o RESTAURACION
	IncidenteID     string
	// AnalisisAntivirus es LIMPIO, INFECTADO o PENDIENTE (FR-083); vacío equivale a PENDIENTE.
	AnalisisAntivirus string
}

// SHA256 devuelve el SHA-256 en hexadecimal.
func SHA256(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func nulo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func recortar(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n])
	}
	return s
}

// RegistrarCarga inserta la fila de carga con su archivo cifrado y sus errores. Recibe el estado ya
// decidido: los controles del proceso y del autor se hacen antes (R-18). Se usa para todo intento,
// incluidos los rechazados, que se registran en una transacción propia (RN-029, R-24).
func RegistrarCarga(ctx context.Context, tx pgx.Tx, cif *plataforma.Cifrador, c *Carga, errores []ErrorFila) error {
	if c.AnalisisAntivirus == "" {
		c.AnalisisAntivirus = "PENDIENTE"
	}
	if c.Origen == "" {
		c.Origen = "ARCHIVO"
	}
	if c.Formato == "" {
		c.Formato = FormatoPorNombre(c.NombreArchivo)
		if c.Formato == "" {
			c.Formato = "OTRO"
		}
	}
	if c.SHA256Archivo == "" && c.Contenido != nil {
		c.SHA256Archivo = SHA256(c.Contenido)
	}
	var contenido []byte
	if c.Contenido != nil {
		contenido = cif.Cifrar(c.Contenido)
	}
	c.FilasConError = contarFilas(errores, c.FilasConError)
	err := tx.QueryRow(ctx, `INSERT INTO carga (proceso_id, tipo, institucion_id, reapertura_id, nombre_archivo,
		formato, tamano_bytes, sha256_archivo, sha256_declarado, contenido, estado, motivo_estado,
		filas_totales, filas_con_error, subido_por, origen, incidente_id, analisis_antivirus)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
		RETURNING id, subido_en`,
		c.ProcesoID, c.Tipo, nulo(c.InstitucionID), nulo(c.ReaperturaID), recortar(c.NombreArchivo, 255),
		c.Formato, c.TamanoBytes, nulo(c.SHA256Archivo), nulo(c.SHA256Declarado), contenido, c.Estado,
		nulo(c.MotivoEstado), c.FilasTotales, c.FilasConError, c.SubidoPor, c.Origen, nulo(c.IncidenteID), c.AnalisisAntivirus,
	).Scan(&c.ID, &c.SubidoEn)
	if err != nil {
		return err
	}
	if len(errores) == 0 {
		return nil
	}
	filas := make([][]any, len(errores))
	for i, e := range errores {
		filas[i] = []any{c.ID, e.Fila, recortar(e.Columna, 100), recortar(e.Valor, 200), e.Codigo, recortar(e.Motivo, 500)}
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"carga_error"},
		[]string{"carga_id", "fila", "columna", "valor", "codigo_motivo", "motivo"}, pgx.CopyFromRows(filas))
	return err
}

// contarFilas devuelve el número de filas distintas con error (o el valor dado si ya viene fijado).
func contarFilas(errores []ErrorFila, dado int) int {
	if dado > 0 {
		return dado
	}
	vistas := map[int]bool{}
	for _, e := range errores {
		if e.Fila != nil {
			vistas[*e.Fila] = true
		}
	}
	return len(vistas)
}

// Descifrar devuelve el archivo original en claro.
func Descifrar(cif *plataforma.Cifrador, contenido []byte) ([]byte, error) {
	return cif.Descifrar(contenido)
}
