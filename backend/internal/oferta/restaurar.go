package oferta

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// canonicoArchivo vuelve a leer y validar el archivo original de la versión y devuelve la forma
// canónica de sus plazas (segunda fuente de restauración, RN-046).
func canonicoArchivo(ctx context.Context, q plataforma.Consultor, cif *plataforma.Cifrador, versionID string) (string, error) {
	var procesoID, nombre string
	var cifrado []byte
	err := q.QueryRow(ctx, `SELECT v.proceso_id, c.nombre_archivo, c.contenido FROM oferta_version v
		JOIN carga c ON c.id = v.carga_id WHERE v.id = $1`, versionID).Scan(&procesoID, &nombre, &cifrado)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	if cifrado == nil {
		return "", fmt.Errorf("%w: la versión no tiene archivo original", proceso.ErrFuenteNoValida)
	}
	contenido, err := carga.Descifrar(cif, cifrado)
	if err != nil {
		return "", fmt.Errorf("%w: %v", proceso.ErrFuenteNoValida, err)
	}
	tabla, errArchivo := carga.Leer(nombre, contenido, Columnas)
	if errArchivo != nil {
		return "", fmt.Errorf("%w: %v", proceso.ErrFuenteNoValida, errArchivo)
	}
	p, err := proceso.Obtener(ctx, q, procesoID)
	if err != nil {
		return "", err
	}
	cat, err := CargarCatalogo(ctx, q, procesoID)
	if err != nil {
		return "", err
	}
	plazas, errs := Validar(cat, p.Nombre(), tabla.Filas)
	if len(errs) > 0 {
		return "", fmt.Errorf("%w: el archivo original ya no valida: %d errores", proceso.ErrFuenteNoValida, len(errs))
	}
	canon := make([]proceso.PlazaCanon, len(plazas))
	for i, x := range plazas {
		canon[i] = proceso.PlazaCanon{InstitucionID: x.InstitucionID, CodigoRenipress: x.CodigoRenipress, Ubigeo: x.Ubigeo,
			ProfesionCodigo: x.Profesion, Modalidad: x.Modalidad, GradoDificultad: x.Grado, Cantidad: x.Cantidad}
	}
	return proceso.CanonicoOferta(canon), nil
}

// restaurar crea una versión nacional APROBADA con origen RESTAURACION y las plazas de la forma
// canónica verificada; conserva la aprobación de la versión congelada (RN-046).
func restaurar(ctx context.Context, tx pgx.Tx, r proceso.Restauracion) (string, error) {
	var plazas []Plaza
	for i, l := range proceso.LineasCanonicas(r.Canonico) {
		c := proceso.CamposCanonicos(l)
		if len(c) != 7 {
			return "", fmt.Errorf("línea de oferta inválida: %q", l)
		}
		n, err := strconv.Atoi(c[6])
		if err != nil {
			return "", err
		}
		plazas = append(plazas, Plaza{FilaOrigen: i + 1, InstitucionID: c[0], CodigoRenipress: c[1], Ubigeo: c[2],
			Profesion: c[3], Modalidad: c[4], Grado: c[5], Cantidad: n})
	}
	congelada, err := VersionDe(ctx, tx, r.Proceso.ID, r.VersionCongelada)
	if err != nil {
		return "", err
	}
	var numero int
	if err := tx.QueryRow(ctx, sqlSiguiente, r.Proceso.ID, AmbitoNacional).Scan(&numero); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, sqlReemplazar, r.Proceso.ID, AmbitoNacional); err != nil {
		return "", err
	}
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO oferta_version (proceso_id, numero, ambito, estado, origen, creado_por,
		aprobado_por, aprobado_en, resolucion) VALUES ($1, $2, $3, 'APROBADA', 'RESTAURACION', 'sistema', $4, $5, $6)
		RETURNING id`, r.Proceso.ID, numero, AmbitoNacional, congelada.AprobadoPor, congelada.AprobadoEn, congelada.Resolucion).Scan(&id); err != nil {
		return "", err
	}
	filas := make([][]any, len(plazas))
	for i, p := range plazas {
		filas[i] = []any{id, p.FilaOrigen, p.InstitucionID, p.CodigoRenipress, p.Ubigeo, p.Profesion, p.Modalidad, p.Grado, p.Cantidad}
	}
	_, err = tx.CopyFrom(ctx, pgx.Identifier{"plaza"}, []string{"oferta_version_id", "fila_origen", "institucion_id",
		"codigo_renipress", "ubigeo", "profesion_codigo", "modalidad", "grado_dificultad", "cantidad"}, pgx.CopyFromRows(filas))
	return id, err
}
