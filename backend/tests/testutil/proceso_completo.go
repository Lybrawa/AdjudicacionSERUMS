package testutil

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	ofertacu "serums/backend/internal/oferta/casosdeuso"
	ofertapg "serums/backend/internal/oferta/postgres"
	padroncu "serums/backend/internal/padron/casosdeuso"
	padronpg "serums/backend/internal/padron/postgres"
	procesopg "serums/backend/internal/proceso/postgres"
)

// PadronMinimo es un padrón sintético de dos registros válido para la configuración de ejemplo.
const PadronMinimo = "proceso,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion,nota,nacio_en_extranjero\n" +
	"2026-II,DNI,90000001,QUISPE,HUAMAN,ANA,MEDICINA,14.2500,NO\n" +
	"2026-II,CE,X12345678,PEREZ,,JUAN,ENFERMERIA,12.7000,SI\n"

func entradaDe(usuario string) (auditoria.Entrada, carga.Quien) {
	u := Usuarios[usuario]
	rol := ""
	if len(u.Roles) > 0 {
		rol = u.Roles[0]
	}
	return auditoria.Entrada{Usuario: usuario, Rol: rol, IP: "127.0.0.1"},
		carga.Quien{Usuario: usuario, Roles: u.Roles, InstitucionID: u.InstitucionID}
}

// VersionProceso devuelve la versión actual del proceso.
func VersionProceso(t testing.TB, pool *pgxpool.Pool, id string) int {
	t.Helper()
	p, err := procesopg.Obtener(context.Background(), pool, id)
	if err != nil {
		t.Fatal(err)
	}
	return p.Version
}

// AprobarOferta carga la oferta de tildes con admin1 y la aprueba con aprobador1.
func AprobarOferta(t testing.TB, pool *pgxpool.Pool, id string) string {
	t.Helper()
	ctx := context.Background()
	contenido := Leer(t, Testdata("oferta_tildes.csv"))
	e, _ := entradaDe("admin1")
	res, err := ofertapg.NuevoServicio(pool, Cifrador(t), nil).Cargar(ctx, ofertacu.Entrada{ProcesoID: id,
		VersionVista: VersionProceso(t, pool, id), NombreArchivo: "oferta.csv", Contenido: contenido,
		Tamano: int64(len(contenido)), Auditoria: e})
	if err != nil || !res.Aceptada() {
		t.Fatalf("cargar oferta: %v %+v", err, res)
	}
	ea, _ := entradaDe("aprobador1")
	if _, err := ofertapg.NuevoServicio(pool, nil, nil).Aprobar(ctx, id, *res.VersionID, "RD 001-2026-DIGEP", ea); err != nil {
		t.Fatalf("aprobar oferta: %v", err)
	}
	return *res.VersionID
}

// AprobarPadron carga dos veces el padrón (admin1 y admin2) y lo aprueba con aprobador1.
func AprobarPadron(t testing.TB, pool *pgxpool.Pool, id, contenido string) string {
	t.Helper()
	ctx := context.Background()
	s := padronpg.NuevoServicio(pool, Cifrador(t), nil)
	var version string
	for _, u := range []string{"admin1", "admin2"} {
		e, q := entradaDe(u)
		res, err := s.Cargar(ctx, padroncu.Entrada{ProcesoID: id, VersionVista: VersionProceso(t, pool, id),
			NombreArchivo: "padron.csv", Contenido: []byte(contenido), Tamano: int64(len(contenido)), Auditoria: e, Quien: q})
		if err != nil || !res.Aceptada() {
			t.Fatalf("cargar padrón (%s): %v %+v", u, err, res)
		}
		version = res.PadronVersion.(*padroncu.VersionJSON).ID
	}
	ea, q := entradaDe("aprobador1")
	if _, err := s.Aprobar(ctx, id, version, ea, q); err != nil {
		t.Fatalf("aprobar padrón: %v", err)
	}
	return version
}

// ProcesoCompleto deja un proceso 2026-II con configuración completa, oferta aprobada y padrón
// aprobado, listo para marcarse como listo para convocar.
func ProcesoCompleto(t testing.TB, pool *pgxpool.Pool) string {
	t.Helper()
	id := ProcesoConfigurado(t, pool, 2026, "II")
	AprobarOferta(t, pool, id)
	AprobarPadron(t, pool, id, PadronMinimo)
	return id
}
