package carga

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/acceso"
	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// AccionDescargar es la acción de auditoría de una descarga (RN-041).
const AccionDescargar = "ARCHIVO_DESCARGAR"

// Quien es la identidad de quien consulta o descarga.
type Quien struct {
	Usuario       string
	Roles         []string
	InstitucionID string
}

// PuedeDescargar aplica la matriz de RN-039: el padrón lo descargan el Aprobador y el Auditor; la
// oferta, además, el Administrador, y cada institución, los archivos de sus propias cargas.
func PuedeDescargar(tipo string, institucionCarga *string, q Quien) bool {
	if acceso.TieneRol(q.Roles, acceso.RolAprobador) || acceso.TieneRol(q.Roles, acceso.RolAuditor) {
		return true
	}
	if tipo != "OFERTA" {
		return false
	}
	if acceso.TieneRol(q.Roles, acceso.RolAdministrador) {
		return true
	}
	return acceso.TieneRol(q.Roles, acceso.RolInstitucion) && institucionCarga != nil && *institucionCarga == q.InstitucionID
}

// CargaJSON es el esquema Carga del contrato.
type CargaJSON struct {
	ID             string    `json:"id"`
	Tipo           string    `json:"tipo"`
	InstitucionID  *string   `json:"institucion_id"`
	ReaperturaID   *string   `json:"reapertura_id"`
	NombreArchivo  string    `json:"nombre_archivo"`
	TamanoBytes    int64     `json:"tamano_bytes"`
	SHA256Archivo  *string   `json:"sha256_archivo"`
	Estado         string    `json:"estado"`
	MotivoEstado   *string   `json:"motivo_estado"`
	FilasTotales   int       `json:"filas_totales"`
	FilasConError  int       `json:"filas_con_error"`
	SubidoPor      string    `json:"subido_por"`
	SubidoEn       time.Time `json:"subido_en"`
	PuedeDescargar bool      `json:"puede_descargar"`
	// AnalisisAntivirus: solo LIMPIO se descarga (FR-083).
	AnalisisAntivirus string `json:"analisis_antivirus"`
}

// ColumnasCargaJSON son las columnas que llena EscanearCargaJSON.
const ColumnasCargaJSON = `id, tipo, institucion_id, reapertura_id, nombre_archivo, tamano_bytes, sha256_archivo,
	estado, motivo_estado, filas_totales, filas_con_error, subido_por, subido_en, analisis_antivirus`

// EscanearCargaJSON lee una fila con ColumnasCargaJSON.
func EscanearCargaJSON(f pgx.Row, q Quien) (CargaJSON, error) {
	var c CargaJSON
	err := f.Scan(&c.ID, &c.Tipo, &c.InstitucionID, &c.ReaperturaID, &c.NombreArchivo, &c.TamanoBytes, &c.SHA256Archivo,
		&c.Estado, &c.MotivoEstado, &c.FilasTotales, &c.FilasConError, &c.SubidoPor, &c.SubidoEn, &c.AnalisisAntivirus)
	c.SubidoEn = c.SubidoEn.UTC()
	c.PuedeDescargar = PuedeDescargar(c.Tipo, c.InstitucionID, q)
	return c, err
}

// ListarCargas devuelve una página del registro de archivos del proceso (FR-046, RN-029); a una
// institución ofertante, solo sus cargas.
func ListarCargas(ctx context.Context, db plataforma.Consultor, procesoID, tipo, estado string, pagina, tamano int, q Quien) ([]CargaJSON, int, error) {
	var total int
	// Una institución ofertante ve solo sus propias cargas; el filtro va en la consulta (R-11, FR-033).
	acotada := acceso.AcotadoAInstitucion(q.Roles)
	filtro := `FROM carga WHERE proceso_id = $1 AND ($2 = '' OR tipo = $2) AND ($3 = '' OR estado = $3)
		AND (NOT $4 OR institucion_id = $5)`
	if err := db.QueryRow(ctx, `SELECT count(*) `+filtro, procesoID, tipo, estado, acotada, q.InstitucionID).Scan(&total); err != nil {
		return nil, 0, err
	}
	filas, err := db.Query(ctx, `SELECT `+ColumnasCargaJSON+` `+filtro+` ORDER BY subido_en DESC, id LIMIT $6 OFFSET $7`,
		procesoID, tipo, estado, acotada, q.InstitucionID, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, 0, err
	}
	cargas, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (CargaJSON, error) { return EscanearCargaJSON(f, q) })
	return cargas, total, err
}

// Archivo es un archivo original descifrado.
type Archivo struct {
	Nombre    string
	Contenido []byte
}

// DescargarArchivo devuelve el archivo original si el rol lo permite (RN-039) y audita la descarga
// en la misma transacción que la lectura (RN-041). Un intento no permitido se devuelve como
// Rechazo con e ya completada, para que quien responde lo audite con su propia transacción.
func DescargarArchivo(ctx context.Context, pool *pgxpool.Pool, cif *plataforma.Cifrador, cargaID string, q Quien, e *auditoria.Entrada) (*Archivo, error) {
	noExiste := proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "La carga no existe")
	if !proceso.EsUUID(cargaID) {
		return nil, noExiste
	}
	var a *Archivo
	err := plataforma.EnTransaccion(ctx, pool, func(tx pgx.Tx) error {
		var tipo, procesoID, nombre, analisis string
		var institucion *string
		var cifrado []byte
		err := tx.QueryRow(ctx, `SELECT tipo, proceso_id, institucion_id, nombre_archivo, contenido, analisis_antivirus FROM carga WHERE id = $1`,
			cargaID).Scan(&tipo, &procesoID, &institucion, &nombre, &cifrado, &analisis)
		if errors.Is(err, pgx.ErrNoRows) {
			return noExiste
		}
		if err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionDescargar, "carga", cargaID
		e.Detalle = map[string]any{"proceso_id": procesoID, "tipo": tipo, "nombre_archivo": nombre}
		if !PuedeDescargar(tipo, institucion, q) {
			return proceso.NuevoRechazo(http.StatusForbidden, "PERMISO_DENEGADO",
				"Su rol no puede descargar los archivos de este tipo de carga")
		}
		// FR-083: solo se entrega un archivo que el antivirus analizó y encontró limpio.
		switch analisis {
		case antivirus.Infectado:
			return proceso.NuevoRechazo(http.StatusConflict, "ARCHIVO_INFECTADO",
				"El antivirus encontró software malicioso en este archivo: no se puede descargar")
		case antivirus.Pendiente:
			if cifrado != nil {
				return proceso.NuevoRechazo(http.StatusConflict, "ARCHIVO_SIN_ANALIZAR",
					"El antivirus aún no analizó este archivo; inténtelo más tarde")
			}
		}
		if cifrado == nil {
			return proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO",
				"El archivo no se conservó porque superó el tamaño máximo")
		}
		claro, err := Descifrar(cif, cifrado)
		if err != nil {
			return err
		}
		a = &Archivo{Nombre: nombre, Contenido: claro}
		return auditoria.Registrar(ctx, tx, *e)
	})
	return a, err
}
