package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"serums/backend/internal/carga"
	cargapg "serums/backend/internal/carga/postgres"
	"serums/backend/internal/padron"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

// canonicoArchivo vuelve a leer y validar el archivo original de la carga A de la versión y
// devuelve su forma canónica (segunda fuente de restauración, RN-046).
func canonicoArchivo(ctx context.Context, q plataforma.Consultor, cif *plataforma.Cifrador, versionID string) (string, error) {
	var procesoID, nombre string
	var cifrado []byte
	err := q.QueryRow(ctx, `SELECT v.proceso_id, c.nombre_archivo, c.contenido FROM padron_version v
		JOIN carga c ON c.id = v.carga_a_id WHERE v.id = $1`, versionID).Scan(&procesoID, &nombre, &cifrado)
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
	tabla, errArchivo := carga.Leer(nombre, contenido, padron.Columnas)
	if errArchivo != nil {
		return "", fmt.Errorf("%w: %v", proceso.ErrFuenteNoValida, errArchivo)
	}
	p, err := procesopg.Obtener(ctx, q, procesoID)
	if err != nil {
		return "", err
	}
	admitidas, err := procesopg.ProfesionesAdmitidas(ctx, q, procesoID)
	if err != nil {
		return "", err
	}
	notaMin, notaMax, err := procesopg.RangoNotas(ctx, q, procesoID)
	if err != nil {
		return "", err
	}
	cat, err := catalogoDe(ctx, q, admitidas, notaMin, notaMax)
	if err != nil {
		return "", err
	}
	registros, errs := padron.Validar(cat, p.Nombre(), tabla.Filas)
	if len(errs) > 0 {
		return "", fmt.Errorf("%w: el archivo original ya no valida: %d errores", proceso.ErrFuenteNoValida, len(errs))
	}
	return proceso.CanonicoPadron(padron.Canonicos(registros))
}

// restaurar crea un padrón APROBADO con origen RESTAURACION sobre una carga técnica del usuario
// sistema, con los registros de la forma canónica verificada (RN-046).
func restaurar(ctx context.Context, tx pgx.Tx, r procesopg.Restauracion) (string, error) {
	var registros []padron.Postulante
	for i, l := range proceso.LineasCanonicas(r.Canonico) {
		c := proceso.CamposCanonicos(l)
		if len(c) != 8 {
			return "", fmt.Errorf("línea de padrón inválida: %q", l)
		}
		registros = append(registros, padron.Postulante{FilaOrigen: i + 1, TipoDocumento: c[0], NumeroDocumento: c[1],
			ApellidoPaterno: c[2], ApellidoMaterno: c[3], Nombres: c[4], Profesion: c[5], Nota: c[6], NacioEnExtranjero: c[7] == "true"})
	}
	k := &carga.Carga{ProcesoID: r.Proceso.ID, Tipo: "PADRON", NombreArchivo: procesopg.NombreRestauracion(r) + ".txt",
		Formato: "OTRO", TamanoBytes: int64(len(r.Canonico)), Contenido: []byte(r.Canonico), Estado: carga.EstadoAprobada,
		MotivoEstado: "Carga técnica de la restauración tras un incidente", FilasTotales: len(registros),
		SubidoPor: "sistema", Origen: "RESTAURACION", IncidenteID: r.IncidenteID,
		AnalisisAntivirus: "LIMPIO"} // contenido generado por el sistema, no subido
	if err := cargapg.RegistrarCarga(ctx, tx, r.Cifrador, k, nil); err != nil {
		return "", err
	}
	if err := insertarPostulantes(ctx, tx, k.ID, registros); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `UPDATE padron_version SET estado = 'REEMPLAZADO' WHERE proceso_id = $1 AND estado = 'APROBADO'`,
		r.Proceso.ID); err != nil {
		return "", err
	}
	var id string
	err := tx.QueryRow(ctx, `INSERT INTO padron_version (proceso_id, numero, estado, origen, carga_a_id, decidido_por, decidido_en)
		VALUES ($1, (SELECT coalesce(max(numero), 0) + 1 FROM padron_version WHERE proceso_id = $1), 'APROBADO', 'RESTAURACION',
		$2, $3, now()) RETURNING id`, r.Proceso.ID, k.ID, r.OrdenadaPor).Scan(&id)
	return id, err
}
