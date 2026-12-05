package correccion

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Acciones de auditoría de la historia 7.
const (
	AccionRegistrarResolucion  = "RESOLUCION_REGISTRAR"
	AccionActualizarResolucion = "RESOLUCION_ACTUALIZAR"
	AccionSolicitar            = "REAPERTURA_SOLICITAR"
	AccionConfirmar            = "REAPERTURA_CONFIRMAR"
	AccionRechazar             = "REAPERTURA_RECHAZAR"
	AccionCancelar             = "REAPERTURA_CANCELAR"
)

// TamanoMaximoDocumento es el tamaño máximo del PDF de una resolución o de una cancelación.
const TamanoMaximoDocumento = 10 << 20

// Servicio maneja resoluciones y reaperturas.
type Servicio struct {
	Pool      *pgxpool.Pool
	Cifrador  *plataforma.Cifrador
	Antivirus antivirus.Escaner
}

// EntradaResolucion son los datos de una resolución (esquema ResolucionEntrada).
type EntradaResolucion struct {
	Numero  string           `json:"numero"`
	Fecha   string           `json:"fecha"`
	Tipo    string           `json:"tipo"`
	Motivo  string           `json:"motivo"`
	Alcance []proceso.Cambio `json:"alcance"`
}

// Documento es un PDF subido.
type Documento struct {
	Nombre    string
	Contenido []byte
	Tamano    int64
}

// Resolucion es una resolución registrada (esquema Resolucion).
type Resolucion struct {
	EntradaResolucion
	ID                string    `json:"id"`
	ProcesoID         string    `json:"proceso_id"`
	DocumentoNombre   string    `json:"documento_nombre"`
	DocumentoSHA256   string    `json:"documento_sha256"`
	DocumentoAnalisis string    `json:"documento_analisis"`
	RegistradaPor     string    `json:"registrada_por"`
	RegistradaEn      time.Time `json:"registrada_en"`
	Inmutable         bool      `json:"inmutable"`
}

func datosInvalidos(errs []string) error {
	r := proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS", "La resolución tiene datos inválidos")
	r.Faltantes = errs
	return r
}

func (in *EntradaResolucion) validar() error {
	in.Numero, in.Tipo, in.Motivo = strings.TrimSpace(in.Numero), strings.TrimSpace(in.Tipo), strings.TrimSpace(in.Motivo)
	in.Alcance = normalizarAlcance(in.Alcance)
	var errs []string
	if n := utf8.RuneCountInString(in.Numero); n < 3 || n > 80 {
		errs = append(errs, "El número debe tener de 3 a 80 caracteres")
	}
	if _, err := time.Parse(time.DateOnly, in.Fecha); err != nil {
		errs = append(errs, "La fecha debe tener el formato AAAA-MM-DD")
	}
	if in.Tipo != "RECTIFICACION" && in.Tipo != "MODIFICACION" {
		errs = append(errs, "El tipo debe ser RECTIFICACION o MODIFICACION")
	}
	if n := utf8.RuneCountInString(in.Motivo); n < 5 || n > 4000 {
		errs = append(errs, "El motivo debe tener de 5 a 4000 caracteres")
	}
	if len(in.Alcance) > 5000 {
		errs = append(errs, "El alcance admite como máximo 5000 cambios")
	} else {
		errs = append(errs, ValidarAlcance(in.Alcance)...)
	}
	if len(errs) > 0 {
		return datosInvalidos(errs)
	}
	return nil
}

// validarDocumento exige un PDF de hasta 10 MB y lo analiza con el antivirus (FR-083). Devuelve el
// estado del análisis; un documento infectado se rechaza.
func (s *Servicio) validarDocumento(ctx context.Context, d *Documento) (string, error) {
	if d == nil || d.Tamano == 0 {
		return "", proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DOCUMENTO_INVALIDO", "Adjunte el documento en PDF")
	}
	if d.Tamano > TamanoMaximoDocumento || d.Contenido == nil {
		return "", proceso.NuevoRechazo(http.StatusRequestEntityTooLarge, "ARCHIVO_DEMASIADO_GRANDE",
			"El documento supera el tamaño máximo de 10 MB")
	}
	if !bytes.HasPrefix(d.Contenido, []byte("%PDF-")) {
		return "", proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DOCUMENTO_INVALIDO", "El documento debe ser un PDF")
	}
	estado, errA := carga.AnalizarAntivirus(ctx, s.Antivirus, d.Contenido)
	if errA != nil {
		return "", proceso.NuevoRechazo(http.StatusUnprocessableEntity, errA.Codigo, errA.Motivo)
	}
	return estado, nil
}

const columnasResolucion = `r.id, r.proceso_id, r.numero, r.fecha, r.tipo, r.motivo, r.documento_nombre, r.documento_sha256,
	r.documento_analisis, r.registrada_por, r.registrada_en,
	EXISTS (SELECT 1 FROM reapertura x WHERE x.resolucion_id = r.id AND x.estado IN ('CONFIRMADA', 'CERRADA', 'CANCELADA'))`

func escanearResolucion(f pgx.Row) (*Resolucion, error) {
	var r Resolucion
	var fecha time.Time
	err := f.Scan(&r.ID, &r.ProcesoID, &r.Numero, &fecha, &r.Tipo, &r.Motivo, &r.DocumentoNombre, &r.DocumentoSHA256,
		&r.DocumentoAnalisis, &r.RegistradaPor, &r.RegistradaEn, &r.Inmutable)
	r.Fecha, r.RegistradaEn = fecha.Format(time.DateOnly), r.RegistradaEn.UTC()
	return &r, err
}

func alcanceDe(ctx context.Context, q plataforma.Consultor, resolucionID string) ([]proceso.Cambio, error) {
	filas, err := q.Query(ctx, `SELECT elemento, clave, accion FROM resolucion_cambio WHERE resolucion_id = $1
		ORDER BY array_position(ARRAY['CONFIGURACION','OFERTA','PADRON'], elemento), clave`, resolucionID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (proceso.Cambio, error) {
		var c proceso.Cambio
		err := f.Scan(&c.Elemento, &c.Clave, &c.Accion)
		return c, err
	})
}

func noExisteResolucion() error {
	return proceso.NuevoRechazo(http.StatusNotFound, "NO_ENCONTRADO", "La resolución no existe")
}

// ObtenerResolucion devuelve la resolución con su alcance.
func ObtenerResolucion(ctx context.Context, q plataforma.Consultor, id string) (*Resolucion, error) {
	if !proceso.EsUUID(id) {
		return nil, noExisteResolucion()
	}
	r, err := escanearResolucion(q.QueryRow(ctx, `SELECT `+columnasResolucion+` FROM resolucion r WHERE r.id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, noExisteResolucion()
	}
	if err != nil {
		return nil, err
	}
	r.Alcance, err = alcanceDe(ctx, q, id)
	return r, err
}

// ListarResoluciones devuelve las resoluciones del proceso, la más reciente primero.
func ListarResoluciones(ctx context.Context, q plataforma.Consultor, procesoID string) ([]*Resolucion, error) {
	filas, err := q.Query(ctx, `SELECT `+columnasResolucion+` FROM resolucion r WHERE r.proceso_id = $1 ORDER BY r.registrada_en DESC`, procesoID)
	if err != nil {
		return nil, err
	}
	rs, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (*Resolucion, error) { return escanearResolucion(f) })
	if err != nil {
		return nil, err
	}
	for _, r := range rs {
		if r.Alcance, err = alcanceDe(ctx, q, r.ID); err != nil {
			return nil, err
		}
	}
	return rs, nil
}

func insertarAlcance(ctx context.Context, tx pgx.Tx, resolucionID string, alcance []proceso.Cambio) error {
	filas := make([][]any, len(alcance))
	for i, c := range alcance {
		filas[i] = []any{resolucionID, string(c.Elemento), c.Clave, c.Accion}
	}
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"resolucion_cambio"}, []string{"resolucion_id", "elemento", "clave", "accion"},
		pgx.CopyFromRows(filas))
	return err
}

func numeroDuplicado(err error, numero string) error {
	if plataforma.EsViolacionUnica(err, "resolucion_numero_key") {
		return proceso.NuevoRechazo(http.StatusConflict, "RESOLUCION_DUPLICADA",
			fmt.Sprintf("Ya hay una resolución registrada con el número %s", numero))
	}
	return err
}

// Registrar guarda una resolución con su documento cifrado y su alcance (FR-048, FR-049, FR-058).
func (s *Servicio) Registrar(ctx context.Context, procesoID string, in EntradaResolucion, doc *Documento, e auditoria.Entrada) (*Resolucion, error) {
	if err := in.validar(); err != nil {
		return nil, err
	}
	analisis, err := s.validarDocumento(ctx, doc)
	if err != nil {
		return nil, err
	}
	var id string
	var leido *Resolucion
	err = plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := proceso.BloquearProceso(ctx, tx, procesoID, 0); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `INSERT INTO resolucion (proceso_id, numero, fecha, tipo, motivo, documento, documento_nombre,
			documento_sha256, documento_analisis, registrada_por) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
			procesoID, in.Numero, in.Fecha, in.Tipo, in.Motivo, s.Cifrador.Cifrar(doc.Contenido), nombreDocumento(doc),
			carga.SHA256(doc.Contenido), analisis, e.Usuario).Scan(&id)
		if err != nil {
			return numeroDuplicado(err, in.Numero)
		}
		if err := insertarAlcance(ctx, tx, id, in.Alcance); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID = AccionRegistrarResolucion, "resolucion", id
		e.Detalle = map[string]any{"proceso_id": procesoID, "numero": in.Numero, "cambios": len(in.Alcance),
			"documento_sha256": carga.SHA256(doc.Contenido)}
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		var errLeer error
		leido, errLeer = ObtenerResolucion(ctx, tx, id)
		return errLeer
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}

func nombreDocumento(d *Documento) string {
	n := strings.TrimSpace(d.Nombre)
	if n == "" {
		n = "documento.pdf"
	}
	if utf8.RuneCountInString(n) > 255 {
		n = string([]rune(n)[:255])
	}
	return n
}

// Actualizar corrige una resolución mientras ninguna reapertura la haya confirmado (RN-038). doc
// puede ser nil para conservar el documento.
func (s *Servicio) Actualizar(ctx context.Context, id string, in EntradaResolucion, doc *Documento, e auditoria.Entrada) (*Resolucion, error) {
	actual, err := ObtenerResolucion(ctx, s.Pool, id)
	if err != nil {
		return nil, err
	}
	if actual.Inmutable {
		return nil, inmutable()
	}
	if err := in.validar(); err != nil {
		return nil, err
	}
	analisis := ""
	if doc != nil {
		if analisis, err = s.validarDocumento(ctx, doc); err != nil {
			return nil, err
		}
	}
	var leido *Resolucion
	err = plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		// Toma la resolución y comprueba de nuevo, ya bloqueada, que siga siendo modificable.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM resolucion WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		var usada bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reapertura WHERE resolucion_id = $1
			AND estado IN ('CONFIRMADA', 'CERRADA', 'CANCELADA'))`, id).Scan(&usada); err != nil {
			return err
		}
		if usada {
			return inmutable()
		}
		if _, err := tx.Exec(ctx, `UPDATE resolucion SET numero = $2, fecha = $3, tipo = $4, motivo = $5 WHERE id = $1`,
			id, in.Numero, in.Fecha, in.Tipo, in.Motivo); err != nil {
			return numeroDuplicado(err, in.Numero)
		}
		detalle := map[string]any{"numero": in.Numero, "cambios": len(in.Alcance)}
		if doc != nil {
			if _, err := tx.Exec(ctx, `UPDATE resolucion SET documento = $2, documento_nombre = $3, documento_sha256 = $4,
				documento_analisis = $5 WHERE id = $1`, id, s.Cifrador.Cifrar(doc.Contenido), nombreDocumento(doc),
				carga.SHA256(doc.Contenido), analisis); err != nil {
				return err
			}
			detalle["documento_sha256"] = carga.SHA256(doc.Contenido)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM resolucion_cambio WHERE resolucion_id = $1`, id); err != nil {
			return err
		}
		if err := insertarAlcance(ctx, tx, id, in.Alcance); err != nil {
			return err
		}
		e.Accion, e.ElementoTipo, e.ElementoID, e.Detalle = AccionActualizarResolucion, "resolucion", id, detalle
		if err := auditoria.Registrar(ctx, tx, e); err != nil {
			return err
		}
		// La respuesta se lee dentro de la transacción: si falla, no queda nada a medias.
		var errLeer error
		leido, errLeer = ObtenerResolucion(ctx, tx, id)
		return errLeer
	})
	if err != nil {
		return nil, err
	}
	return leido, nil
}

func inmutable() error {
	return proceso.NuevoRechazo(http.StatusConflict, "RESOLUCION_INMUTABLE",
		"La resolución ya sustenta una reapertura confirmada: no se modifica (RN-038)")
}

// DescargarDocumento entrega el PDF de la resolución si el antivirus lo analizó y está limpio, y
// audita la descarga (FR-083).
func (s *Servicio) DescargarDocumento(ctx context.Context, id string, e auditoria.Entrada) (*carga.Archivo, error) {
	if !proceso.EsUUID(id) {
		return nil, noExisteResolucion()
	}
	var a *carga.Archivo
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		var nombre, analisis, procesoID string
		var cifrado []byte
		err := tx.QueryRow(ctx, `SELECT proceso_id, documento_nombre, documento_analisis, documento FROM resolucion WHERE id = $1`,
			id).Scan(&procesoID, &nombre, &analisis, &cifrado)
		if errors.Is(err, pgx.ErrNoRows) {
			return noExisteResolucion()
		}
		if err != nil {
			return err
		}
		switch analisis {
		case antivirus.Infectado:
			return proceso.NuevoRechazo(http.StatusConflict, "ARCHIVO_INFECTADO",
				"El antivirus encontró software malicioso en este documento: no se puede descargar")
		case antivirus.Pendiente:
			return proceso.NuevoRechazo(http.StatusConflict, "ARCHIVO_SIN_ANALIZAR",
				"El antivirus aún no analizó este documento; inténtelo más tarde")
		}
		claro, err := s.Cifrador.Descifrar(cifrado)
		if err != nil {
			return err
		}
		a = &carga.Archivo{Nombre: nombre, Contenido: claro}
		e.Accion, e.ElementoTipo, e.ElementoID = carga.AccionDescargar, "resolucion", id
		e.Detalle = map[string]any{"proceso_id": procesoID, "nombre_archivo": nombre}
		return auditoria.Registrar(ctx, tx, e)
	})
	return a, err
}

// ReanalizarDocumentos vuelve a analizar hasta lote documentos de resolución pendientes (T183).
func ReanalizarDocumentos(ctx context.Context, pool *pgxpool.Pool, cif *plataforma.Cifrador, esc antivirus.Escaner, lote int) (int, error) {
	if esc == nil {
		return 0, nil
	}
	filas, err := pool.Query(ctx, `SELECT id, documento FROM resolucion WHERE documento_analisis = 'PENDIENTE'
		ORDER BY registrada_en LIMIT $1`, lote)
	if err != nil {
		return 0, err
	}
	type pendiente struct {
		id      string
		cifrado []byte
	}
	ps, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (pendiente, error) {
		var p pendiente
		return p, f.Scan(&p.id, &p.cifrado)
	})
	if err != nil {
		return 0, err
	}
	resueltos := 0
	for _, p := range ps {
		claro, err := cif.Descifrar(p.cifrado)
		if err != nil {
			return resueltos, err
		}
		r, err := esc.Analizar(ctx, claro)
		if errors.Is(err, antivirus.ErrNoDisponible) {
			return resueltos, nil
		}
		if err != nil {
			return resueltos, err
		}
		estado := antivirus.Limpio
		if r.Infectado {
			estado = antivirus.Infectado
		}
		if _, err := pool.Exec(ctx, `UPDATE resolucion SET documento_analisis = $2 WHERE id = $1 AND documento_analisis = 'PENDIENTE'`,
			p.id, estado); err != nil {
			return resueltos, err
		}
		resueltos++
	}
	return resueltos, nil
}
