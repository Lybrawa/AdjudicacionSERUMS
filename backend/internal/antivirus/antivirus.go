// Package antivirus analiza los archivos subidos antes de permitir su descarga (RNF-10, FR-083,
// R-07).
package antivirus

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// Estados del análisis de un archivo.
const (
	Limpio    = "LIMPIO"
	Infectado = "INFECTADO"
	Pendiente = "PENDIENTE"
)

// ErrNoDisponible indica que el antivirus no respondió: el archivo queda pendiente de análisis.
var ErrNoDisponible = errors.New("el antivirus no está disponible")

// Resultado es el veredicto sobre un archivo.
type Resultado struct {
	Infectado bool
	Firma     string // nombre de la amenaza encontrada
}

// Escaner analiza un contenido.
type Escaner interface {
	Analizar(ctx context.Context, contenido []byte) (Resultado, error)
}

// ClamAV habla con clamd por TCP con el protocolo INSTREAM.
type ClamAV struct {
	Direccion string        // host:puerto, p. ej. localhost:3310
	Timeout   time.Duration // por defecto 30 s
}

const tamanoBloque = 64 << 10

// Analizar envía el contenido en bloques y lee la respuesta "stream: OK" o "stream: <firma> FOUND".
// Si clamd no responde devuelve ErrNoDisponible.
func (c ClamAV) Analizar(ctx context.Context, contenido []byte) (Resultado, error) {
	if c.Direccion == "" {
		return Resultado{}, ErrNoDisponible
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	var d net.Dialer
	ctx, cancelar := context.WithTimeout(ctx, timeout)
	defer cancelar()
	conn, err := d.DialContext(ctx, "tcp", c.Direccion)
	if err != nil {
		return Resultado{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	}
	w := bufio.NewWriter(conn)
	if _, err := w.WriteString("zINSTREAM\x00"); err != nil {
		return Resultado{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	var largo [4]byte
	for i := 0; i < len(contenido); i += tamanoBloque {
		bloque := contenido[i:min(i+tamanoBloque, len(contenido))]
		binary.BigEndian.PutUint32(largo[:], uint32(len(bloque))) // #nosec G115 -- len(bloque) <= tamanoBloque (64 KiB), cabe en uint32
		if _, err := w.Write(largo[:]); err != nil {
			return Resultado{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
		}
		if _, err := w.Write(bloque); err != nil {
			return Resultado{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
		}
	}
	binary.BigEndian.PutUint32(largo[:], 0)
	if _, err := w.Write(largo[:]); err != nil {
		return Resultado{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	if err := w.Flush(); err != nil {
		return Resultado{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	respuesta, err := bufio.NewReader(conn).ReadString(0)
	if err != nil && respuesta == "" {
		return Resultado{}, fmt.Errorf("%w: %v", ErrNoDisponible, err)
	}
	return Interpretar(respuesta)
}

// Interpretar lee la respuesta de clamd.
func Interpretar(respuesta string) (Resultado, error) {
	r := strings.TrimSpace(strings.TrimRight(respuesta, "\x00"))
	r = strings.TrimPrefix(r, "stream: ")
	switch {
	case r == "OK":
		return Resultado{}, nil
	case strings.HasSuffix(r, " FOUND"):
		return Resultado{Infectado: true, Firma: strings.TrimSuffix(r, " FOUND")}, nil
	default:
		return Resultado{}, fmt.Errorf("%w: respuesta inesperada de clamd: %q", ErrNoDisponible, r)
	}
}

// eicarPartes arma la cadena de prueba EICAR en memoria, para no tenerla escrita en ningún archivo
// del repositorio (los antivirus del equipo la pondrían en cuarentena).
var eicarPartes = []string{`X5O!P%@AP[4\PZX54(P^)7CC)7}$`, `EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`}

// EICAR devuelve el archivo de prueba estándar que todo antivirus detecta.
func EICAR() []byte { return []byte(strings.Join(eicarPartes, "")) }

// Simulado es un escáner de pruebas que imita a ClamAV con el archivo EICAR y puede simular que no
// responde. Como ClamAV real (comprobado en TestClamAVReal), solo detecta EICAR cuando el archivo
// empieza con esa cadena; EICAR dentro de otro contenido se considera limpio.
type Simulado struct {
	NoDisponible bool
}

// Analizar detecta un archivo que empieza con la cadena EICAR.
func (s *Simulado) Analizar(_ context.Context, contenido []byte) (Resultado, error) {
	if s.NoDisponible {
		return Resultado{}, ErrNoDisponible
	}
	if bytes.HasPrefix(bytes.TrimSpace(contenido), EICAR()) {
		return Resultado{Infectado: true, Firma: "Eicar-Test-Signature"}, nil
	}
	return Resultado{}, nil
}
