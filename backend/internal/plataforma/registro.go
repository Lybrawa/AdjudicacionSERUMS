package plataforma

import (
	"io"
	"log/slog"
	"os"
)

// NuevoRegistro crea el registro técnico en JSON. Nunca debe recibir datos personales del padrón:
// solo identificadores, códigos y conteos.
func NuevoRegistro(w io.Writer) *slog.Logger {
	if w == nil {
		w = os.Stdout
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))
}
