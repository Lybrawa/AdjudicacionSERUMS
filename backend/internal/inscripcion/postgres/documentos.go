package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	auditoriabd "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesobd "serums/backend/internal/proceso/postgres"
)

type Copia interface {
	Poner(context.Context, string, []byte) error
	Leer(context.Context, string) ([]byte, error)
}

type FirmanteCargo interface {
	Constancia(id, proceso, expediente, profesion, colegiatura, ppp string, instante time.Time) ([]byte, error)
	Cargo(id, proceso, expediente, profesion, colegiatura, ppp string, instante time.Time) ([]byte, error)
}

type Documentos struct {
	Pool                *pgxpool.Pool
	Cifrador            *plataforma.Cifrador
	Principal, Replica  Copia
	Firma               FirmanteCargo
	SimularVerificacion bool
}

func (d Documentos) VerificarTitular(ctx context.Context, a casosdeuso.AccionExpediente) error {
	return titular(ctx, d.Pool, a)
}

func titular(ctx context.Context, q plataforma.Consultor, a casosdeuso.AccionExpediente) error {
	if !proceso.EsUUID(a.Proceso) || !proceso.EsUUID(a.Expediente) {
		return casosdeuso.SinBorrador()
	}
	var encontrado bool
	err := q.QueryRow(ctx, `SELECT EXISTS (SELECT FROM expediente_inscripcion WHERE id=$1 AND proceso_id=$2 AND usuario=$3)`,
		a.Expediente, a.Proceso, a.Actor.Usuario).Scan(&encontrado)
	if err != nil {
		return err
	}
	if !encontrado {
		return casosdeuso.SinBorrador()
	}
	return nil
}

func (d Documentos) bloquear(ctx context.Context, tx pgx.Tx, a casosdeuso.AccionExpediente) (*proceso.Proceso, error) {
	if err := titular(ctx, tx, a); err != nil {
		return nil, err
	}
	return procesobd.BloquearProceso(ctx, tx, a.Proceso, 0)
}

func editable(ctx context.Context, tx pgx.Tx, p *proceso.Proceso, a casosdeuso.AccionExpediente) (int, time.Time, error) {
	var version int
	var ahora time.Time
	var admite bool
	err := tx.QueryRow(ctx, `SELECT e.version, reloj.ahora, reloj.ahora >= h.inicio AND reloj.ahora < h.fin
        FROM expediente_inscripcion e
        JOIN apertura_inscripcion ape ON ape.proceso_id=e.proceso_id
        JOIN hito_cronograma h ON h.configuracion_version_id=ape.configuracion_id AND h.hito='INSCRIPCION'
        CROSS JOIN (SELECT clock_timestamp() AS ahora) reloj
        WHERE e.id=$1`, a.Expediente).Scan(&version, &ahora, &admite)
	if err != nil {
		return 0, time.Time{}, err
	}
	if err := proceso.ExigirVersionVista(a.Version, version); err != nil {
		return 0, time.Time{}, err
	}
	if !admite || p.Estado != proceso.ListoParaConvocar {
		return 0, time.Time{}, proceso.Conflicto("INSCRIPCION_CERRADA", "El proceso no admite cambios de inscripción en este momento")
	}
	return version, ahora, nil
}

func huellaPDF(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

func (d Documentos) GuardarArchivo(ctx context.Context, a casosdeuso.AccionExpediente, tipo string, contenido []byte) (archivo casosdeuso.Archivo, version int, err error) {
	digest := huellaPDF(contenido)
	err = plataforma.EnTransaccion(ctx, d.Pool, func(tx pgx.Tx) error {
		p, err := d.bloquear(ctx, tx, a)
		if err != nil {
			return err
		}
		var anteriorTipo, anteriorHuella string
		err = tx.QueryRow(ctx, `SELECT d.id,d.tipo,d.sha256,e.version FROM documento_inscripcion d
            JOIN expediente_inscripcion e ON e.id=d.expediente_id
            WHERE d.expediente_id=$1 AND d.clave_carga=$2`, a.Expediente, a.Clave).
			Scan(&archivo.ID, &anteriorTipo, &anteriorHuella, &version)
		if err == nil {
			if anteriorTipo != tipo || anteriorHuella != digest {
				return proceso.Invalido("IDEMPOTENCIA_EN_CONFLICTO", "Use una clave nueva para un archivo distinto")
			}
			archivo.Tipo, archivo.Estado = tipo, "VALIDADO"
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var emitido bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM cargo_inscripcion WHERE expediente_id=$1)`, a.Expediente).Scan(&emitido); err != nil {
			return err
		}
		tabla := "archivo_actual_inscripcion"
		if emitido {
			if _, err = ventanaReemplazo(ctx, tx, p, a, tipo); err != nil {
				return err
			}
			tabla = "reemplazo_inscripcion"
		} else if _, _, err = editable(ctx, tx, p, a); err != nil {
			return err
		}
		archivo = casosdeuso.Archivo{ID: uuid.NewSHA1(uuid.NameSpaceOID, []byte(a.Expediente+"|"+tipo+"|"+a.Clave+"|"+digest)).String(), Tipo: tipo, Estado: "VALIDADO"}
		cifrado := d.Cifrador.Cifrar(contenido)
		if err = d.Principal.Poner(ctx, archivo.ID, cifrado); err != nil {
			return casosdeuso.ErrCustodia
		}
		if err = d.Replica.Poner(ctx, archivo.ID, cifrado); err != nil {
			return casosdeuso.ErrCustodia
		}
		if emitido {
			if _, err = ventanaReemplazo(ctx, tx, p, a, tipo); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(ctx, `INSERT INTO documento_inscripcion (id,expediente_id,tipo,sha256,bytes,clave_carga)
            VALUES ($1,$2,$3,$4,$5,$6)`, archivo.ID, a.Expediente, tipo, digest, len(contenido), a.Clave); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO `+tabla+` (expediente_id,tipo,documento_id)
            VALUES ($1,$2,$3) ON CONFLICT (expediente_id,tipo) DO UPDATE SET documento_id=excluded.documento_id`,
			a.Expediente, tipo, archivo.ID); err != nil {
			return err
		}
		if err = tx.QueryRow(ctx, "UPDATE expediente_inscripcion SET version=version+1 WHERE id=$1 RETURNING version", a.Expediente).Scan(&version); err != nil {
			return err
		}
		return auditoriabd.Registrar(ctx, tx, a.Actor)
	})
	return archivo, version, err
}

type reciboDatos struct {
	PDF                 []byte
	Correo              string
	Autorizacion        string
	VersionAutorizacion string
	Declaracion         bool
}

type archivoCargo struct{ ID, Huella string }

func archivosCargo(ctx context.Context, tx pgx.Tx, id string) (map[string]archivoCargo, error) {
	rows, err := tx.Query(ctx, `SELECT a.tipo,d.id,d.sha256 FROM archivo_actual_inscripcion a
        JOIN documento_inscripcion d ON d.id=a.documento_id AND d.expediente_id=a.expediente_id
        WHERE a.expediente_id=$1`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]archivoCargo{}
	for rows.Next() {
		var tipo string
		var a archivoCargo
		if err := rows.Scan(&tipo, &a.ID, &a.Huella); err != nil {
			return nil, err
		}
		out[tipo] = a
	}
	return out, rows.Err()
}

func (d Documentos) cotejarCopias(ctx context.Context, a archivoCargo) error {
	for _, c := range []Copia{d.Principal, d.Replica} {
		cifrado, err := c.Leer(ctx, a.ID)
		if err != nil {
			return casosdeuso.ErrCustodia
		}
		b, err := d.Cifrador.Descifrar(cifrado)
		if err != nil || huellaPDF(b) != a.Huella {
			return casosdeuso.ErrCustodia
		}
	}
	return nil
}

func (d Documentos) Confirmar(ctx context.Context, a casosdeuso.AccionExpediente, c casosdeuso.Confirmacion) (r casosdeuso.Recepcion, version int, err error) {
	r.Clase = "INSCRIPCION"
	err = plataforma.EnTransaccion(ctx, d.Pool, func(tx pgx.Tx) error {
		p, err := d.bloquear(ctx, tx, a)
		if err != nil {
			return err
		}
		var colegio, ppp string
		err = tx.QueryRow(ctx, `SELECT c.id,c.emitido_en,c.colegio_id,c.ppp_id,e.version FROM cargo_inscripcion c
            JOIN expediente_inscripcion e ON e.id=c.expediente_id WHERE c.expediente_id=$1`, a.Expediente).
			Scan(&r.ID, &r.Instante, &colegio, &ppp, &version)
		if err == nil {
			if !slices.Contains(c.Documentos, colegio) || !slices.Contains(c.Documentos, ppp) {
				return proceso.Conflicto("INSCRIPCION_CONFIRMADA", "Ya existe un cargo con otros documentos")
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		_, _, err = editable(ctx, tx, p, a)
		if err != nil {
			return err
		}
		if d.SimularVerificacion {
			var impedimento bool
			err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT FROM respuesta_simulada_inscripcion WHERE usuario=$1 AND resultado='IMPEDIMENTO')",
				a.Actor.Usuario).Scan(&impedimento)
			if err != nil {
				return err
			}
			if impedimento {
				return proceso.Conflicto("IMPEDIMENTO_CONFIRMADO", "Una verificación confirmó un impedimento. Consulte a la mesa de ayuda del proceso.")
			}
		}
		files, err := archivosCargo(ctx, tx, a.Expediente)
		if err != nil {
			return err
		}
		coleg, pp := files[casosdeuso.Colegiatura], files[casosdeuso.PPP]
		if coleg.ID == "" || pp.ID == "" || !slices.Contains(c.Documentos, coleg.ID) || !slices.Contains(c.Documentos, pp.ID) {
			return proceso.Invalido("DOCUMENTOS_REQUERIDOS", "Se requieren los dos PDF vigentes")
		}
		if err = d.cotejarCopias(ctx, coleg); err != nil {
			return err
		}
		if err = d.cotejarCopias(ctx, pp); err != nil {
			return err
		}
		b, _, err := (Postulantes{Pool: d.Pool, Cifrador: d.Cifrador}).leerBorrador(ctx, tx, a.Proceso, a.Actor.Usuario)
		if err != nil {
			return err
		}
		if b.Datos.Correo == "" {
			return proceso.Invalido("CORREO_REQUERIDO", "Guarde su correo antes de confirmar")
		}
		_, r.Instante, err = editable(ctx, tx, p, a)
		if err != nil {
			return err
		}
		r.Instante = r.Instante.UTC()
		r.ID = uuid.NewString()
		pdf, err := d.Firma.Cargo(r.ID, a.Proceso, a.Expediente, b.Datos.Profesion, coleg.Huella, pp.Huella, r.Instante)
		if err != nil {
			return casosdeuso.ErrFirma
		}
		datos, err := json.Marshal(reciboDatos{PDF: pdf, Correo: b.Datos.Correo, Autorizacion: casosdeuso.TextoAutorizacionCorreo,
			VersionAutorizacion: casosdeuso.VersionAutorizacionCorreo, Declaracion: true})
		if err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO cargo_inscripcion (id,expediente_id,emitido_en,colegio_id,ppp_id,autoria_version,datos_cifrados)
            VALUES ($1,$2,$3,$4,$5,$6,$7)`, r.ID, a.Expediente, r.Instante, coleg.ID, pp.ID,
			casosdeuso.VersionAutorizacionCorreo, d.Cifrador.Cifrar(datos)); err != nil {
			return err
		}
		if _, err = tx.Exec(ctx, `INSERT INTO verificacion_inscripcion (expediente_id,fuente)
            SELECT $1, fuente FROM unnest(ARRAY['identidad','título','colegiatura','antecedentes','impedimentos']) AS fuente`, a.Expediente); err != nil {
			return err
		}
		if err = encolarAviso(ctx, tx, a.Expediente, "INSCRITO"); err != nil {
			return err
		}
		if err = repartirPendientes(ctx, tx, a.Proceso); err != nil {
			return err
		}
		if err = tx.QueryRow(ctx, "UPDATE expediente_inscripcion SET version=version+1 WHERE id=$1 RETURNING version", a.Expediente).Scan(&version); err != nil {
			return err
		}
		return auditoriabd.Registrar(ctx, tx, a.Actor)
	})
	return r, version, err
}

func (d Documentos) Cargo(ctx context.Context, a casosdeuso.AccionExpediente, id string) (pdf []byte, err error) {
	if !proceso.EsUUID(id) {
		return nil, casosdeuso.SinBorrador()
	}
	err = plataforma.EnTransaccion(ctx, d.Pool, func(tx pgx.Tx) error {
		if err := titular(ctx, tx, a); err != nil {
			return err
		}
		var cifrado []byte
		err := tx.QueryRow(ctx, `SELECT datos_cifrados FROM cargo_inscripcion WHERE id=$1 AND expediente_id=$2 UNION ALL SELECT datos_cifrados FROM subsanacion_inscripcion WHERE id=$1 AND expediente_id=$2`, id, a.Expediente).Scan(&cifrado)
		if errors.Is(err, pgx.ErrNoRows) {
			return proceso.NoEncontrado("CARGO_NO_ENCONTRADO", "El cargo no existe")
		}
		if err != nil {
			return err
		}
		b, err := d.Cifrador.Descifrar(cifrado)
		if err != nil {
			return err
		}
		var datos reciboDatos
		if err = json.Unmarshal(b, &datos); err != nil {
			return err
		}
		pdf = datos.PDF
		return auditoriabd.Registrar(ctx, tx, a.Actor)
	})
	return pdf, err
}
