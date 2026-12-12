// Package postgres es el adaptador de persistencia de las sesiones (anillo de adaptadores, ADR
// 0001): guarda las sesiones, los inicios de sesión pendientes y audita los eventos de sesión.
package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/acceso"
	"serums/backend/internal/auditoria"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	"serums/backend/internal/plataforma"
)

// Almacen guarda las sesiones en PostgreSQL: el identificador solo como hash y los tokens cifrados.
type Almacen struct {
	pool *pgxpool.Pool
	cif  *plataforma.Cifrador
	// alCerrar recibe los tokens de cada sesión que se cierra (por el usuario o por inactividad)
	// para cerrar también la sesión del proveedor.
	alCerrar func(ctx context.Context, tokens []byte)
}

// AlCerrarSesion registra lo que se hace con los tokens de cada sesión que se cierra.
func (a *Almacen) AlCerrarSesion(f func(ctx context.Context, tokens []byte)) {
	a.alCerrar = f
}

// eliminar borra la sesión y entrega sus tokens a alCerrar.
func (a *Almacen) eliminar(ctx context.Context, id string) error {
	var cifrados []byte
	err := a.pool.QueryRow(ctx, "DELETE FROM sesion WHERE id_hash = $1 RETURNING tokens_cifrados", hashID(id)).Scan(&cifrados)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if a.alCerrar != nil {
		if tokens, err := a.cif.Descifrar(cifrados); err == nil {
			a.alCerrar(ctx, tokens)
		}
	}
	return nil
}

// NuevoAlmacen crea el almacén de sesiones.
func NuevoAlmacen(pool *pgxpool.Pool, cif *plataforma.Cifrador) *Almacen {
	return &Almacen{pool: pool, cif: cif}
}

func hashID(id string) string {
	s := sha256.Sum256([]byte(id))
	return hex.EncodeToString(s[:])
}

// Crear guarda una sesión nueva y devuelve su identificador en claro (solo va en la cookie).
func (a *Almacen) Crear(ctx context.Context, s acceso.Sesion, tokens []byte, duracion time.Duration) (string, *acceso.Sesion, error) {
	id := acceso.Aleatorio(32) // 256 bits
	s.CSRF = acceso.Aleatorio(32)
	s.ExpiraEn = time.Now().Add(duracion)
	_, err := a.pool.Exec(ctx, `INSERT INTO sesion (id_hash, usuario, roles, institucion_id, csrf, tokens_cifrados, expira_en)
		VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, $7)`,
		hashID(id), s.Usuario, s.Roles, s.InstitucionID, s.CSRF, a.cif.Cifrar(tokens), s.ExpiraEn)
	if err != nil {
		return "", nil, err
	}
	return id, &s, nil
}

// Obtener devuelve la sesión vigente del identificador.
func (a *Almacen) Obtener(ctx context.Context, id string) (*acceso.Sesion, error) {
	if id == "" || len(id) > 100 {
		return nil, acceso.ErrSinSesion
	}
	var s acceso.Sesion
	var inst *string
	var vencida, renovar bool
	err := a.pool.QueryRow(ctx, `SELECT usuario, roles, institucion_id, csrf, expira_en,
		ultimo_uso < now() - make_interval(secs => $2), ultimo_uso < now() - interval '30 seconds'
		FROM sesion WHERE id_hash = $1 AND expira_en > now()`, hashID(id), acceso.InactividadMaxima.Seconds()).
		Scan(&s.Usuario, &s.Roles, &inst, &s.CSRF, &s.ExpiraEn, &vencida, &renovar)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, acceso.ErrSinSesion
	}
	if err != nil {
		return nil, err
	}
	if vencida {
		// RNF-22: sin peticiones durante 15 minutos la sesión se cierra.
		if err := a.eliminar(ctx, id); err != nil {
			return nil, err
		}
		return nil, acceso.ErrSesionExpirada
	}
	if renovar {
		// Se renueva como mucho cada 30 s para no escribir en cada petición.
		if _, err := a.pool.Exec(ctx, `UPDATE sesion SET ultimo_uso = now() WHERE id_hash = $1`, hashID(id)); err != nil {
			return nil, err
		}
	}
	if inst != nil {
		s.InstitucionID = *inst
	}
	return &s, nil
}

// Borrar elimina la sesión (cierre de sesión).
func (a *Almacen) Borrar(ctx context.Context, id string) error {
	return a.eliminar(ctx, id)
}

// Purgar elimina las sesiones vencidas y los inicios de sesión abandonados.
func (a *Almacen) Purgar(ctx context.Context) error {
	if _, err := a.pool.Exec(ctx, "DELETE FROM sesion WHERE expira_en <= now()"); err != nil {
		return err
	}
	_, err := a.pool.Exec(ctx, "DELETE FROM inicio_sesion WHERE creado_en < now() - interval '10 minutes'")
	return err
}

// GuardarInicio guarda el state, el nonce y el verificador PKCE de un inicio de sesión.
func (a *Almacen) GuardarInicio(ctx context.Context, state, nonce, verificador string) error {
	_, err := a.pool.Exec(ctx, "INSERT INTO inicio_sesion (state, nonce, verificador) VALUES ($1, $2, $3)",
		state, nonce, verificador)
	return err
}

// TomarInicio devuelve y borra el inicio de sesión del state: solo sirve una vez y vence a los 10
// minutos. ok es false si el state es desconocido o venció.
func (a *Almacen) TomarInicio(ctx context.Context, state string) (nonce, verificador string, ok bool, err error) {
	err = a.pool.QueryRow(ctx, `DELETE FROM inicio_sesion WHERE state = $1
		AND creado_en > now() - interval '10 minutes' RETURNING nonce, verificador`, state).Scan(&nonce, &verificador)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil
	}
	return nonce, verificador, err == nil, err
}

// Auditar registra un evento de sesión en su propia transacción (R-10).
func (a *Almacen) Auditar(ctx context.Context, e auditoria.Entrada) error {
	return plataforma.EnTransaccion(ctx, a.pool, func(tx pgx.Tx) error {
		return auditoriapg.Registrar(ctx, tx, e)
	})
}
