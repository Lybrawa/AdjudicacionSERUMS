package main

import (
	"errors"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/inscripcion/casosdeuso"
	"serums/backend/internal/inscripcion/documental"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	"serums/backend/internal/plataforma"
)

func documentosLocales(pool *pgxpool.Pool, cif *plataforma.Cifrador, escaner antivirus.Escaner) (*casosdeuso.Documentos, error) {
	clave := os.Getenv("INSCRIPCION_CARGO_SEMILLA")
	principal, replica, configurado, err := almacenesDocumentales()
	if err != nil {
		return nil, err
	}
	if !configurado && clave == "" {
		return nil, nil
	}
	if !configurado {
		return nil, errors.New("configure INSCRIPCION_R2_*/INSCRIPCION_B2_* o INSCRIPCION_PDF_COPIA_1/2")
	}
	firma, err := documental.NuevoFirmante(clave)
	if err != nil {
		return nil, err
	}
	return &casosdeuso.Documentos{Repo: inscripcionpg.Documentos{
		Pool: pool, Cifrador: cif, Principal: principal, Replica: replica, Firma: firma,
		SimularVerificacion: os.Getenv("INSCRIPCION_VERIFICACIONES_SIMULADAS") == "true",
	}, Escaner: escaner, ValidarPDF: documental.ValidarPDF}, nil
}

func almacenesDocumentales() (inscripcionpg.Copia, inscripcionpg.Copia, bool, error) {
	r2Endpoint := os.Getenv("INSCRIPCION_R2_ENDPOINT")
	b2Endpoint := os.Getenv("INSCRIPCION_B2_ENDPOINT")
	if r2Endpoint != "" || b2Endpoint != "" {
		r2, err := documental.NuevoAlmacenS3(documental.ConfigS3{
			Endpoint:        r2Endpoint,
			Region:          envODefecto("INSCRIPCION_R2_REGION", "auto"),
			Bucket:          os.Getenv("INSCRIPCION_R2_BUCKET"),
			AccessKeyID:     os.Getenv("INSCRIPCION_R2_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("INSCRIPCION_R2_SECRET_ACCESS_KEY"),
			Prefijo:         os.Getenv("INSCRIPCION_R2_PREFIJO"),
		})
		if err != nil {
			return nil, nil, false, err
		}
		b2, err := documental.NuevoAlmacenS3(documental.ConfigS3{
			Endpoint:        b2Endpoint,
			Region:          os.Getenv("INSCRIPCION_B2_REGION"),
			Bucket:          os.Getenv("INSCRIPCION_B2_BUCKET"),
			AccessKeyID:     os.Getenv("INSCRIPCION_B2_ACCESS_KEY_ID"),
			SecretAccessKey: os.Getenv("INSCRIPCION_B2_SECRET_ACCESS_KEY"),
			Prefijo:         os.Getenv("INSCRIPCION_B2_PREFIJO"),
		})
		if err != nil {
			return nil, nil, false, err
		}
		if strings.EqualFold(r2.Identidad(), b2.Identidad()) {
			return nil, nil, false, errors.New("R2 y B2 deben apuntar a destinos distintos")
		}
		return r2, b2, true, nil
	}
	p1, p2 := os.Getenv("INSCRIPCION_PDF_COPIA_1"), os.Getenv("INSCRIPCION_PDF_COPIA_2")
	if p1 == "" && p2 == "" {
		return nil, nil, false, nil
	}
	principal, err := documental.NuevoAlmacenLocal(p1)
	if err != nil {
		return nil, nil, false, err
	}
	replica, err := documental.NuevoAlmacenLocal(p2)
	if err != nil {
		return nil, nil, false, err
	}
	if strings.EqualFold(principal.Directorio(), replica.Directorio()) {
		return nil, nil, false, errors.New("las copias de los PDF deben usar directorios distintos")
	}
	return principal, replica, true, nil
}

func envODefecto(clave, defecto string) string {
	if v := strings.TrimSpace(os.Getenv(clave)); v != "" {
		return v
	}
	return defecto
}
