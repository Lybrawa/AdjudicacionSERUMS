package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Consultas SQL del proceso y su configuración (R-03: SQL escrito a mano con pgx). Cada una está
// cubierta por tests/integration/proceso_test.go y tests/contract/procesos_test.go.

const (
	sqlInsertarProceso = `INSERT INTO proceso (anio, periodo, creado_por) VALUES ($1, $2, $3)
		RETURNING ` + columnas
	sqlObtenerProceso  = `SELECT ` + columnas + ` FROM proceso WHERE id = $1`
	sqlListarProcesos  = `SELECT ` + columnas + ` FROM proceso ORDER BY anio DESC, periodo DESC`
	sqlClavesRegla     = `SELECT clave, tipo_valor, obligatoria, descripcion FROM clave_regla ORDER BY clave`
	sqlProfesiones     = `SELECT codigo FROM profesion`
	sqlHitosCatalogo   = `SELECT codigo, nombre, etapa, orden, obligatorio FROM hito_catalogo ORDER BY orden`
	sqlNumeroVigente   = `SELECT coalesce(max(numero), 0) FROM configuracion_version WHERE proceso_id = $1`
	sqlInsertarVersion = `INSERT INTO configuracion_version (proceso_id, numero, motivo, origen, reapertura_id, creado_por)
		VALUES ($1, $2, nullif($3, ''), $4, $5, $6) RETURNING id, creado_en`
	sqlInsertarRegla = `INSERT INTO regla_proceso (configuracion_version_id, clave, valor, norma) VALUES ($1, $2, $3, $4)`
	sqlInsertarHito  = `INSERT INTO hito_cronograma (configuracion_version_id, hito, inicio, fin) VALUES ($1, $2, $3, $4)`
	// Las versiones de un proceso; con $2 = true solo la vigente (la de número mayor).
	sqlVersiones = `SELECT id, numero, coalesce(motivo, ''), origen, creado_por, creado_en
		FROM configuracion_version v WHERE proceso_id = $1
		  AND (NOT $2 OR numero = (SELECT max(numero) FROM configuracion_version WHERE proceso_id = $1))
		ORDER BY numero DESC`
	sqlReglasDe = `SELECT configuracion_version_id, clave, valor, norma FROM regla_proceso
		WHERE configuracion_version_id = ANY($1) ORDER BY clave`
	sqlHitosDe = `SELECT configuracion_version_id, hito, inicio, fin FROM hito_cronograma
		WHERE configuracion_version_id = ANY($1) ORDER BY inicio, hito`
)

// Obtener devuelve el proceso o NO_ENCONTRADO.
func Obtener(ctx context.Context, q plataforma.Consultor, id string) (*proceso.Proceso, error) {
	if !proceso.EsUUID(id) {
		return nil, proceso.NoEncontrado("NO_ENCONTRADO", "El proceso no existe")
	}
	return escanear(q.QueryRow(ctx, sqlObtenerProceso, id))
}

// Listar devuelve todos los procesos, el más reciente primero.
func Listar(ctx context.Context, q plataforma.Consultor) ([]*proceso.Proceso, error) {
	filas, err := q.Query(ctx, sqlListarProcesos)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	lista := []*proceso.Proceso{}
	for filas.Next() {
		p, err := escanear(filas)
		if err != nil {
			return nil, err
		}
		lista = append(lista, p)
	}
	return lista, filas.Err()
}

// ClavesRegla devuelve el catálogo de reglas configurables.
func ClavesRegla(ctx context.Context, q plataforma.Consultor) ([]proceso.ClaveRegla, error) {
	filas, err := q.Query(ctx, sqlClavesRegla)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (proceso.ClaveRegla, error) {
		var k proceso.ClaveRegla
		err := f.Scan(&k.Clave, &k.TipoValor, &k.Obligatoria, &k.Descripcion)
		return k, err
	})
}

// HitosCatalogo devuelve los hitos del cronograma en orden (RN-048).
func HitosCatalogo(ctx context.Context, q plataforma.Consultor) ([]proceso.HitoCatalogo, error) {
	filas, err := q.Query(ctx, sqlHitosCatalogo)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(filas, func(f pgx.CollectableRow) (proceso.HitoCatalogo, error) {
		var h proceso.HitoCatalogo
		err := f.Scan(&h.Codigo, &h.Nombre, &h.Etapa, &h.Orden, &h.Obligatorio)
		return h, err
	})
}

// CargarCatalogo lee las claves de regla, las profesiones y los hitos para validar una configuración.
func CargarCatalogo(ctx context.Context, q plataforma.Consultor) (proceso.Catalogo, error) {
	cat := proceso.Catalogo{Claves: map[string]proceso.ClaveRegla{}, Profesiones: map[string]bool{}}
	claves, err := ClavesRegla(ctx, q)
	if err != nil {
		return cat, err
	}
	for _, k := range claves {
		cat.Claves[k.Clave] = k
	}
	if cat.Hitos, err = HitosCatalogo(ctx, q); err != nil {
		return cat, err
	}
	filas, err := q.Query(ctx, sqlProfesiones)
	if err != nil {
		return cat, err
	}
	codigos, err := pgx.CollectRows(filas, pgx.RowTo[string])
	for _, c := range codigos {
		cat.Profesiones[c] = true
	}
	return cat, err
}

// NumeroVigente devuelve el número de la versión vigente de la configuración (0 si no hay).
func NumeroVigente(ctx context.Context, q plataforma.Consultor, procesoID string) (int, error) {
	var n int
	err := q.QueryRow(ctx, sqlNumeroVigente, procesoID).Scan(&n)
	return n, err
}

// Versiones devuelve las versiones de la configuración, la más reciente primero; con soloVigente,
// como mucho una.
func Versiones(ctx context.Context, q plataforma.Consultor, procesoID string, soloVigente bool) ([]*proceso.Configuracion, error) {
	filas, err := q.Query(ctx, sqlVersiones, procesoID, soloVigente)
	if err != nil {
		return nil, err
	}
	versiones, err := pgx.CollectRows(filas, func(f pgx.CollectableRow) (*proceso.Configuracion, error) {
		c := &proceso.Configuracion{ConfiguracionEntrada: proceso.ConfiguracionEntrada{Reglas: []proceso.Regla{}, Cronograma: []proceso.Hito{}}}
		err := f.Scan(&c.ID, &c.Numero, &c.Motivo, &c.Origen, &c.CreadoPor, &c.CreadoEn)
		return c, err
	})
	if err != nil || len(versiones) == 0 {
		return versiones, err
	}
	porID := map[string]*proceso.Configuracion{}
	ids := make([]string, 0, len(versiones))
	for _, v := range versiones {
		porID[v.ID] = v
		ids = append(ids, v.ID)
	}

	filas, err = q.Query(ctx, sqlReglasDe, ids)
	if err != nil {
		return nil, err
	}
	for filas.Next() {
		var id string
		var r proceso.Regla
		var valor []byte
		if err := filas.Scan(&id, &r.Clave, &valor, &r.Norma); err != nil {
			filas.Close()
			return nil, err
		}
		r.Valor = json.RawMessage(valor)
		porID[id].Reglas = append(porID[id].Reglas, r)
	}
	filas.Close()
	if err := filas.Err(); err != nil {
		return nil, err
	}

	filas, err = q.Query(ctx, sqlHitosDe, ids)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	for filas.Next() {
		var id string
		var h proceso.Hito
		if err := filas.Scan(&id, &h.Hito, &h.Inicio, &h.Fin); err != nil {
			return nil, err
		}
		h.Inicio, h.Fin = h.Inicio.UTC(), h.Fin.UTC()
		porID[id].Cronograma = append(porID[id].Cronograma, h)
	}
	return versiones, filas.Err()
}

// ValorRegla devuelve el valor JSON de una regla en la configuración vigente, o nil si no está.
func ValorRegla(ctx context.Context, q plataforma.Consultor, procesoID, clave string) (json.RawMessage, error) {
	var valor []byte
	err := q.QueryRow(ctx, `SELECT r.valor FROM regla_proceso r
		JOIN configuracion_version v ON v.id = r.configuracion_version_id
		WHERE v.proceso_id = $1 AND r.clave = $2
		  AND v.numero = (SELECT max(numero) FROM configuracion_version WHERE proceso_id = $1)`, procesoID, clave).Scan(&valor)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	return valor, err
}

// ProfesionesAdmitidas devuelve los códigos de la regla profesiones_admitidas de la configuración
// vigente (RN-006); vacío si aún no está registrada.
func ProfesionesAdmitidas(ctx context.Context, q plataforma.Consultor, procesoID string) ([]string, error) {
	valor, err := ValorRegla(ctx, q, procesoID, "profesiones_admitidas")
	if err != nil || valor == nil {
		return nil, err
	}
	xs, _ := proceso.ListaTextos(valor)
	return xs, nil
}

// ListaRegla devuelve los textos de una regla de tipo lista de la configuración vigente.
func ListaRegla(ctx context.Context, q plataforma.Consultor, procesoID, clave string) ([]string, error) {
	valor, err := ValorRegla(ctx, q, procesoID, clave)
	if err != nil || valor == nil {
		return nil, err
	}
	xs, _ := proceso.ListaTextos(valor)
	return xs, nil
}

// RangoNotas devuelve nota_minima y nota_maxima de la configuración vigente en forma decimal
// canónica; vacíos si falta alguna.
func RangoNotas(ctx context.Context, q plataforma.Consultor, procesoID string) (string, string, error) {
	var out [2]string
	for i, clave := range []string{"nota_minima", "nota_maxima"} {
		valor, err := ValorRegla(ctx, q, procesoID, clave)
		if err != nil || valor == nil {
			return "", "", err
		}
		n, ok := proceso.NumeroRegla(valor)
		if !ok {
			return "", "", nil
		}
		out[i], _ = proceso.DecimalCanonico(n.FloatString(4))
	}
	return out[0], out[1], nil
}

// Vigente devuelve la versión vigente o NO_ENCONTRADO si el proceso aún no tiene configuración.
func Vigente(ctx context.Context, q plataforma.Consultor, procesoID string) (*proceso.Configuracion, error) {
	vs, err := Versiones(ctx, q, procesoID, true)
	if err != nil {
		return nil, err
	}
	if len(vs) == 0 {
		return nil, proceso.NoEncontrado("NO_ENCONTRADO", "El proceso aún no tiene configuración")
	}
	return vs[0], nil
}
