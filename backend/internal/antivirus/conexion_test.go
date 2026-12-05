package antivirus

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"testing"
)

// servidor acepta conexiones y aplica atender a cada una.
func servidor(t *testing.T, atender func(net.Conn)) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go atender(c)
		}
	}()
	return l.Addr().String()
}

// Si clamd corta la conexión a mitad del envío o cierra sin responder, el archivo queda como no
// analizado (ErrNoDisponible), nunca como limpio.
func TestClamAVConexionInterrumpida(t *testing.T) {
	ctx := context.Background()
	corta := servidor(t, func(c net.Conn) {
		_ = c.(*net.TCPConn).SetLinger(0) // cierre abrupto: el cliente recibe RST al escribir
		_ = c.Close()
	})
	grande := bytes.Repeat([]byte("a"), 8<<20)
	if _, err := (ClamAV{Direccion: corta}).Analizar(ctx, grande); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("corte a mitad del envío: %v", err)
	}

	muda := servidor(t, func(c net.Conn) {
		_, _ = io.CopyN(io.Discard, c, int64(len("zINSTREAM\x00")+4+1+4))
		_ = c.Close()
	})
	if _, err := (ClamAV{Direccion: muda}).Analizar(ctx, []byte("x")); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("cierre sin respuesta: %v", err)
	}
}

func TestSimuladoNoDisponible(t *testing.T) {
	if _, err := (&Simulado{NoDisponible: true}).Analizar(context.Background(), []byte("x")); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("simulado sin servicio: %v", err)
	}
}
