package postgres

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
	"serums/backend/internal/oferta"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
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
	contenido, err := cif.Descifrar(cifrado)
	if err != nil {
		return "", fmt.Errorf("%w: %v", proceso.ErrFuenteNoValida, err)
	}
	tabla, errArchivo := carga.Leer(nombre, contenido, oferta.Columnas)
	if errArchivo != nil {
		return "", fmt.Errorf("%w: %v", proceso.ErrFuenteNoValida, errArchivo)
	}
	p, err := procesopg.Obtener(ctx, q, procesoID)
	if err != nil {
		return "", err
	}
	cat, err := CargarCatalogo(ctx, q, procesoID)
	if err != nil {
		return "", err
	}
	plazas, errs := oferta.Validar(cat, p.Nombre(), tabla.Filas)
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
func restaurar(ctx context.Context, tx pgx.Tx, r procesopg.Restauracion) (string, error) {
	var plazas []oferta.Plaza
	for i, l := range proceso.LineasCanonicas(r.Canonico) {
		c := proceso.CamposCanonicos(l)
		if len(c) != 7 {
			return "", fmt.Errorf("línea de oferta inválida: %q", l)
		}
		n, err := strconv.Atoi(c[6])
		if err != nil {
			return "", err
		}
		plazas = append(plazas, oferta.Plaza{FilaOrigen: i + 1, InstitucionID: c[0], CodigoRenipress: c[1], Ubigeo: c[2],
			Profesion: c[3], Modalidad: c[4], Grado: c[5], Cantidad: n})
	}
	congelada, err := Oferta{tx}.Version(ctx, r.Proceso.ID, r.VersionCongelada, false)
	if err != nil {
		return "", err
	}
	if congelada == nil {
		return "", proceso.NoEncontrado("NO_ENCONTRADO", "La versión no existe")
	}
	var numero int
	if err := tx.QueryRow(ctx, sqlSiguiente, r.Proceso.ID, oferta.AmbitoNacional).Scan(&numero); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, sqlReemplazar, r.Proceso.ID, oferta.AmbitoNacional); err != nil {
		return "", err
	}
	var id string
	if err := tx.QueryRow(ctx, `INSERT INTO oferta_version (proceso_id, numero, ambito, estado, origen, creado_por,
		aprobado_por, aprobado_en, resolucion) VALUES ($1, $2, $3, 'APROBADA', 'RESTAURACION', 'sistema', $4, $5, $6)
		RETURNING id`, r.Proceso.ID, numero, oferta.AmbitoNacional, congelada.AprobadoPor, congelada.AprobadoEn, congelada.Resolucion).Scan(&id); err != nil {
		return "", err
	}
	return id, copiarPlazas(ctx, tx, id, plazas)
}
