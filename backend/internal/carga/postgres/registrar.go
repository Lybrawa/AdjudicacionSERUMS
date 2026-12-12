package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
)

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
func RegistrarCarga(ctx context.Context, tx pgx.Tx, cif *plataforma.Cifrador, c *carga.Carga, errores []carga.ErrorFila) error {
	c.Completar(errores)
	var contenido []byte
	if c.Contenido != nil {
		contenido = cif.Cifrar(c.Contenido)
	}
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
