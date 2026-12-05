package testutil

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"errors"
	"sync"
	"testing"

	"serums/backend/internal/auditoria"
	"serums/backend/internal/publicacion"
)

// Firmante devuelve un firmante con una clave Ed25519 fija, solo para pruebas.
func Firmante(t testing.TB) *publicacion.Firmante {
	t.Helper()
	semilla := sha256.Sum256([]byte("clave de publicación de prueba"))
	return publicacion.NuevoFirmante(ed25519.NewKeyFromSeed(semilla[:]))
}

// DestinoMemoria guarda en memoria lo publicado; puede fallar un número de veces.
type DestinoMemoria struct {
	mu       sync.Mutex
	Archivos map[string][]byte
	Fallos   int // cuántos envíos más fallarán
	Envios   int
	SinLeer  bool // simula una copia pública que no responde
}

// Publicar guarda los archivos o falla mientras queden fallos.
func (d *DestinoMemoria) Publicar(_ context.Context, archivos map[string][]byte, _ string) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Envios++
	if d.Fallos > 0 {
		d.Fallos--
		return "", errors.New("destino de prueba no disponible")
	}
	if d.Archivos == nil {
		d.Archivos = map[string][]byte{}
	}
	for k, v := range archivos {
		d.Archivos[k] = append([]byte(nil), v...)
	}
	return "commit-de-prueba", nil
}

// Leer devuelve un archivo publicado.
func (d *DestinoMemoria) Leer(_ context.Context, ruta string) ([]byte, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.SinLeer {
		return nil, errors.New("la copia pública no responde")
	}
	b, ok := d.Archivos[ruta]
	if !ok {
		return nil, errors.New("no publicado")
	}
	return b, nil
}

// EntradaSistema es la entrada de auditoría del usuario sistema.
func EntradaSistema() auditoria.Entrada {
	return auditoria.Entrada{Usuario: auditoria.UsuarioSistema, Rol: "-"}
}
