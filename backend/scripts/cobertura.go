// Comprueba el mínimo de cobertura de la constitución (principio VI, v1.1.0): 90 % de sentencias en
// el total y en cada paquete de internal/, medido con todas las pruebas del servidor.
//
//	go test ./... -count=1 -p 1 -coverpkg=./internal/... -coverprofile=total.cover.out
//	go run ./scripts total.cover.out
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path"
	"sort"
	"strconv"
	"strings"
)

const (
	prefijo = "serums/backend/internal/"
	minimo  = 90.0
)

type cuenta struct{ cubiertas, total int }

func (c cuenta) porcentaje() float64 {
	if c.total == 0 {
		return 100
	}
	return 100 * float64(c.cubiertas) / float64(c.total)
}

// calcular agrupa por paquete las sentencias de un perfil de cobertura. Un mismo bloque aparece una
// vez por cada binario de prueba (-coverpkg): cuenta una sola vez y está cubierto si alguno lo cubrió.
func calcular(r io.Reader, pref string) (map[string]cuenta, error) {
	type bloque struct {
		sentencias int
		cubierto   bool
	}
	bloques := map[string]bloque{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for n := 1; sc.Scan(); n++ {
		linea := strings.TrimSpace(sc.Text())
		if linea == "" || strings.HasPrefix(linea, "mode:") {
			continue
		}
		campos := strings.Fields(linea)
		if len(campos) != 3 {
			return nil, fmt.Errorf("línea %d inválida: %q", n, linea)
		}
		sent, err1 := strconv.Atoi(campos[1])
		veces, err2 := strconv.Atoi(campos[2])
		if err1 != nil || err2 != nil {
			return nil, fmt.Errorf("línea %d inválida: %q", n, linea)
		}
		b := bloques[campos[0]]
		b.sentencias = sent
		b.cubierto = b.cubierto || veces > 0
		bloques[campos[0]] = b
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	res := map[string]cuenta{}
	for clave, b := range bloques {
		archivo, _, _ := strings.Cut(clave, ":")
		if !strings.HasPrefix(archivo, pref) {
			continue
		}
		paq := path.Dir(strings.TrimPrefix(archivo, pref))
		c := res[paq]
		c.total += b.sentencias
		if b.cubierto {
			c.cubiertas += b.sentencias
		}
		res[paq] = c
	}
	return res, nil
}

// incumplidos devuelve los paquetes bajo el mínimo, ordenados, y el porcentaje total.
func incumplidos(r map[string]cuenta, min float64) ([]string, float64) {
	var malos []string
	var total cuenta
	for paq, c := range r {
		total.cubiertas += c.cubiertas
		total.total += c.total
		if c.porcentaje() < min {
			malos = append(malos, paq)
		}
	}
	sort.Strings(malos)
	return malos, total.porcentaje()
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "uso: go run ./scripts <perfil de cobertura>")
		os.Exit(2)
	}
	f, err := os.Open(os.Args[1]) // #nosec G703 -- herramienta local: abre el perfil que pasa quien la ejecuta
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	defer f.Close()
	r, err := calcular(f, prefijo)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	paqs := make([]string, 0, len(r))
	for p := range r {
		paqs = append(paqs, p)
	}
	sort.Strings(paqs)
	for _, p := range paqs {
		marca := "ok"
		if r[p].porcentaje() < minimo {
			marca = "BAJO EL MÍNIMO"
		}
		fmt.Printf("%-22s %6.1f %%  %s\n", p, r[p].porcentaje(), marca)
	}
	malos, total := incumplidos(r, minimo)
	fmt.Printf("%-22s %6.1f %%\n", "TOTAL", total)
	if len(malos) > 0 || total < minimo {
		fmt.Fprintf(os.Stderr, "cobertura bajo %.0f %% en: %s\n", minimo, strings.Join(malos, ", "))
		os.Exit(1)
	}
}
