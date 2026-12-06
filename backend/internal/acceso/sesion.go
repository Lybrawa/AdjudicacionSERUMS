package acceso

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/plataforma"
)

// NombreCookie es el nombre de la cookie de sesión del contrato.
const NombreCookie = "sesion"

// ErrSinSesion indica que la cookie no corresponde a una sesión vigente.
var ErrSinSesion = errors.New("sin sesión vigente")

// ErrSesionExpirada indica que la sesión se cerró por inactividad (RNF-22).
var ErrSesionExpirada = errors.New("sesión cerrada por inactividad")

// InactividadMaxima es el tiempo sin peticiones tras el que se cierra la sesión (RNF-22).
const InactividadMaxima = 15 * time.Minute

// Sesion es la sesión de un usuario autenticado.
type Sesion struct {
	Usuario       string
	Roles         []string
	InstitucionID string
	CSRF          string
	ExpiraEn      time.Time
}

// RolesTexto une los roles para la auditoría.
func (s *Sesion) RolesTexto() string {
	t := ""
	for i, r := range s.Roles {
		if i > 0 {
			t += ","
		}
		t += r
	}
	return t
}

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

func aleatorio(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("sin fuente aleatoria del sistema: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashID(id string) string {
	s := sha256.Sum256([]byte(id))
	return hex.EncodeToString(s[:])
}

// Crear guarda una sesión nueva y devuelve su identificador en claro (solo va en la cookie).
func (a *Almacen) Crear(ctx context.Context, s Sesion, tokens []byte, duracion time.Duration) (string, *Sesion, error) {
	id := aleatorio(32) // 256 bits
	s.CSRF = aleatorio(32)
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
func (a *Almacen) Obtener(ctx context.Context, id string) (*Sesion, error) {
	if id == "" || len(id) > 100 {
		return nil, ErrSinSesion
	}
	var s Sesion
	var inst *string
	var vencida, renovar bool
	err := a.pool.QueryRow(ctx, `SELECT usuario, roles, institucion_id, csrf, expira_en,
		ultimo_uso < now() - make_interval(secs => $2), ultimo_uso < now() - interval '30 seconds'
		FROM sesion WHERE id_hash = $1 AND expira_en > now()`, hashID(id), InactividadMaxima.Seconds()).
		Scan(&s.Usuario, &s.Roles, &inst, &s.CSRF, &s.ExpiraEn, &vencida, &renovar)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSinSesion
	}
	if err != nil {
		return nil, err
	}
	if vencida {
		// RNF-22: sin peticiones durante 15 minutos la sesión se cierra.
		if err := a.eliminar(ctx, id); err != nil {
			return nil, err
		}
		return nil, ErrSesionExpirada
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

type claveContexto struct{}

// ConSesion pone la sesión en el contexto.
func ConSesion(ctx context.Context, s *Sesion) context.Context {
	return context.WithValue(ctx, claveContexto{}, s)
}

// SesionDe devuelve la sesión del contexto (nil si no hay).
func SesionDe(ctx context.Context) *Sesion {
	s, _ := ctx.Value(claveContexto{}).(*Sesion)
	return s
}
