// Package carga contiene las entidades y reglas puras de las cargas de archivos (anillo de
// entidades, ADR 0001): el intento de carga, su lectura, la normalización de textos y el reporte de
// errores. No conoce la base de datos ni HTTP; los casos de uso están en carga/casosdeuso y la
// persistencia en carga/postgres.
package carga

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

// Estados de una carga (RN-029).
const (
	EstadoRechazada  = "RECHAZADA"
	EstadoConErrores = "CON_ERRORES"
	EstadoAceptada   = "ACEPTADA"
	EstadoAprobada   = "APROBADA"
	EstadoNoAprobada = "NO_APROBADA"
)

// Estados del análisis antivirus de un archivo (FR-083).
const (
	AnalisisLimpio    = "LIMPIO"
	AnalisisInfectado = "INFECTADO"
	AnalisisPendiente = "PENDIENTE"
)

// Carga es un intento de carga de archivo, en cualquier estado.
type Carga struct {
	ID              string
	ProcesoID       string
	Tipo            string // OFERTA o PADRON
	InstitucionID   string
	ReaperturaID    string
	NombreArchivo   string
	Formato         string // XLSX, CSV u OTRO
	TamanoBytes     int64
	SHA256Archivo   string // vacío si superó el tamaño máximo
	SHA256Declarado string
	Contenido       []byte // en claro; nil si superó el tamaño máximo
	Estado          string
	MotivoEstado    string
	FilasTotales    int
	FilasConError   int
	SubidoPor       string
	SubidoEn        time.Time
	Origen          string // ARCHIVO o RESTAURACION
	IncidenteID     string
	// AnalisisAntivirus es LIMPIO, INFECTADO o PENDIENTE (FR-083); vacío equivale a PENDIENTE.
	AnalisisAntivirus string
}

// Completar fija los valores por defecto antes de registrar la carga: análisis pendiente, origen
// ARCHIVO, formato deducido del nombre, huella del contenido y número de filas con error.
func (c *Carga) Completar(errores []ErrorFila) {
	if c.AnalisisAntivirus == "" {
		c.AnalisisAntivirus = AnalisisPendiente
	}
	if c.Origen == "" {
		c.Origen = "ARCHIVO"
	}
	if c.Formato == "" {
		c.Formato = FormatoPorNombre(c.NombreArchivo)
		if c.Formato == "" {
			c.Formato = "OTRO"
		}
	}
	if c.SHA256Archivo == "" && c.Contenido != nil {
		c.SHA256Archivo = SHA256(c.Contenido)
	}
	c.FilasConError = contarFilas(errores, c.FilasConError)
}

// SHA256 devuelve el SHA-256 en hexadecimal.
func SHA256(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// contarFilas devuelve el número de filas distintas con error (o el valor dado si ya viene fijado).
func contarFilas(errores []ErrorFila, dado int) int {
	if dado > 0 {
		return dado
	}
	vistas := map[int]bool{}
	for _, e := range errores {
		if e.Fila != nil {
			vistas[*e.Fila] = true
		}
	}
	return len(vistas)
}
