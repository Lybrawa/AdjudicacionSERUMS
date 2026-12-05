// Package problema escribe las respuestas de error en formato RFC 9457 con el campo `codigo` del
// contrato. Es un paquete hoja para que lo usen tanto httpapi como acceso.
package problema

import (
	"encoding/json"
	"net/http"
)

// Problema es el cuerpo de error del contrato.
type Problema struct {
	Type      string         `json:"type"`
	Title     string         `json:"title"`
	Status    int            `json:"status"`
	Detail    string         `json:"detail,omitempty"`
	Codigo    string         `json:"codigo,omitempty"`
	Faltantes []string       `json:"faltantes,omitempty"`
	Informe   any            `json:"informe,omitempty"`
	Extra     map[string]any `json:"-"`
}

// Escribir responde el problema con el estado dado.
func Escribir(w http.ResponseWriter, p Problema) {
	if p.Type == "" {
		p.Type = "about:blank"
	}
	if p.Title == "" {
		p.Title = http.StatusText(p.Status)
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(p.Status)
	_ = json.NewEncoder(w).Encode(p)
}

// Simple responde un problema con estado, código y detalle.
func Simple(w http.ResponseWriter, status int, codigo, detalle string) {
	Escribir(w, Problema{Status: status, Codigo: codigo, Detail: detalle})
}
