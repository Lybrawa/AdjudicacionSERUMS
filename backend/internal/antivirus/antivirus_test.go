package antivirus

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

// clamdSimulado atiende el protocolo INSTREAM como clamd y responde FOUND si el flujo contiene EICAR.
func clamdSimulado(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				orden := make([]byte, len("zINSTREAM\x00"))
				if _, err := io.ReadFull(c, orden); err != nil || string(orden) != "zINSTREAM\x00" {
					return
				}
				var datos bytes.Buffer
				for {
					var largo [4]byte
					if _, err := io.ReadFull(c, largo[:]); err != nil {
						return
					}
					n := binary.BigEndian.Uint32(largo[:])
					if n == 0 {
						break
					}
					if _, err := io.CopyN(&datos, c, int64(n)); err != nil {
						return
					}
				}
				if bytes.HasPrefix(datos.Bytes(), EICAR()) {
					_, _ = c.Write([]byte("stream: Eicar-Test-Signature FOUND\x00"))
					return
				}
				_, _ = c.Write([]byte("stream: OK\x00"))
			}(conn)
		}
	}()
	return l.Addr().String()
}

// FR-083, RNF-10.
func TestClamAVProtocoloINSTREAM(t *testing.T) {
	c := ClamAV{Direccion: clamdSimulado(t), Timeout: 5 * time.Second}
	ctx := context.Background()

	r, err := c.Analizar(ctx, []byte("proceso,institucion\n2026-II,MINSA\n"))
	if err != nil || r.Infectado {
		t.Fatalf("archivo limpio: %+v %v", r, err)
	}
	// Un archivo de más de un bloque llega completo a clamd.
	grande := append(EICAR(), bytes.Repeat([]byte("a"), 200<<10)...)
	r, err = c.Analizar(ctx, grande)
	if err != nil || !r.Infectado || r.Firma != "Eicar-Test-Signature" {
		t.Fatalf("archivo infectado: %+v %v", r, err)
	}
}

func TestClamAVNoDisponible(t *testing.T) {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	direccion := l.Addr().String()
	l.Close() // nadie escucha
	_, err := ClamAV{Direccion: direccion, Timeout: time.Second}.Analizar(context.Background(), []byte("x"))
	if !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("sin clamd debe ser ErrNoDisponible: %v", err)
	}
	if _, err := (ClamAV{}).Analizar(context.Background(), []byte("x")); !errors.Is(err, ErrNoDisponible) {
		t.Fatalf("sin dirección configurada: %v", err)
	}
}

func TestInterpretar(t *testing.T) {
	if r, err := Interpretar("stream: OK\x00"); err != nil || r.Infectado {
		t.Fatal("OK")
	}
	if r, err := Interpretar("stream: Win.Test.EICAR_HDB-1 FOUND\x00"); err != nil || r.Firma != "Win.Test.EICAR_HDB-1" {
		t.Fatalf("FOUND: %+v %v", r, err)
	}
	if _, err := Interpretar("INSTREAM size limit exceeded. ERROR\x00"); !errors.Is(err, ErrNoDisponible) {
		t.Fatal("un error de clamd no es un veredicto")
	}
}

// El simulado se comporta como ClamAV real con EICAR (TestClamAVReal).
func TestSimuladoComoClamAVReal(t *testing.T) {
	s := &Simulado{}
	if r, _ := s.Analizar(context.Background(), EICAR()); !r.Infectado {
		t.Fatal("EICAR exacto se detecta")
	}
	if r, _ := s.Analizar(context.Background(), append([]byte("proceso\n"), EICAR()...)); r.Infectado {
		t.Fatal("EICAR dentro de otro contenido no se detecta, igual que en ClamAV real")
	}
}
