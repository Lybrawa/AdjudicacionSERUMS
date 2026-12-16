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
	p1, p2 := os.Getenv("INSCRIPCION_PDF_COPIA_1"), os.Getenv("INSCRIPCION_PDF_COPIA_2")
	clave := os.Getenv("INSCRIPCION_CARGO_SEMILLA")
	if p1 == "" && p2 == "" && clave == "" {
		return nil, nil
	}
	principal, err := documental.NuevoAlmacenLocal(p1)
	if err != nil {
		return nil, err
	}
	replica, err := documental.NuevoAlmacenLocal(p2)
	if err != nil {
		return nil, err
	}
	if strings.EqualFold(principal.Directorio(), replica.Directorio()) {
		return nil, errors.New("las copias de los PDF deben usar directorios distintos")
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
