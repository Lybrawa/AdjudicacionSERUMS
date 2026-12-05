// Package oferta maneja la oferta de plazas: carga, validación por fila, versiones, totales,
// aprobación y consolidación (historias 2, 4 y 6).
package oferta

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"serums/backend/internal/carga"
)

// Columnas son los encabezados de contracts/plantilla-oferta.md, en orden.
var Columnas = []string{"proceso", "institucion", "codigo_renipress", "establecimiento", "departamento",
	"provincia", "distrito", "profesion", "modalidad", "grado_dificultad", "cantidad"}

const (
	cProceso = iota
	cInstitucion
	cRenipress
	cEstablecimiento
	cDepartamento
	cProvincia
	cDistrito
	cProfesion
	cModalidad
	cGrado
	cCantidad
)

// Modalidades de plaza (RN-007).
var Modalidades = map[string]bool{"REMUNERADA": true, "EQUIVALENTE": true}

type ubicacion struct{ departamento, provincia, distrito string }

type establecimiento struct{ ubigeo, institucion string }

// Catalogo reúne lo que la validación necesita, con las claves ya normalizadas (RN-020).
type Catalogo struct {
	instituciones    map[string]string // normalizado → id
	establecimientos map[string]establecimiento
	ubigeos          map[string]ubicacion // código → nombres normalizados
	profesiones      map[string]string    // código o nombre normalizado → código
	admitidas        map[string]bool      // códigos admitidos en el proceso (RN-006)
}

// NuevoCatalogo crea un catálogo vacío.
func NuevoCatalogo() *Catalogo {
	return &Catalogo{instituciones: map[string]string{}, establecimientos: map[string]establecimiento{},
		ubigeos: map[string]ubicacion{}, profesiones: map[string]string{}, admitidas: map[string]bool{}}
}

// AgregarInstitucion registra una institución reconocida (RN-008).
func (c *Catalogo) AgregarInstitucion(id string) { c.instituciones[carga.Normalizar(id)] = id }

// AgregarUbigeo registra una ubicación.
func (c *Catalogo) AgregarUbigeo(codigo, dep, prov, dist string) {
	c.ubigeos[codigo] = ubicacion{carga.Normalizar(dep), carga.Normalizar(prov), carga.Normalizar(dist)}
}

// AgregarEstablecimiento registra un establecimiento con su ubigeo y su institución dueña.
func (c *Catalogo) AgregarEstablecimiento(codigo, ubigeo, institucion string) {
	c.establecimientos[codigo] = establecimiento{ubigeo, institucion}
}

// AgregarProfesion registra una profesión, que se reconoce por código o por nombre.
func (c *Catalogo) AgregarProfesion(codigo, nombre string) {
	c.profesiones[carga.Normalizar(codigo)] = codigo
	c.profesiones[carga.Normalizar(nombre)] = codigo
}

// Admitir marca las profesiones admitidas en el proceso.
func (c *Catalogo) Admitir(codigos ...string) {
	for _, p := range codigos {
		c.admitidas[p] = true
	}
}

// Plaza es una fila válida, ya normalizada.
type Plaza struct {
	FilaOrigen      int
	InstitucionID   string
	CodigoRenipress string
	Ubigeo          string
	Profesion       string
	Modalidad       string
	Grado           string
	Cantidad        int
}

// renipress completa con ceros a la izquierda los códigos numéricos (las hojas de cálculo los
// pierden al tratarlos como número).
func renipress(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 8 {
		return s
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return s
		}
	}
	return strings.Repeat("0", 8-len(s)) + s
}

func grado(s string) (string, bool) {
	n := carga.Normalizar(s)
	n = strings.TrimPrefix(n, "GD-")
	n = strings.TrimPrefix(n, "GD")
	if len(n) == 1 && n[0] >= '1' && n[0] <= '5' {
		return "GD-" + n, true
	}
	return "", false
}

var obligatorias = []int{cProceso, cInstitucion, cRenipress, cDepartamento, cProvincia, cDistrito,
	cProfesion, cModalidad, cGrado, cCantidad}

// Validar revisa todas las filas y devuelve las plazas válidas y todos los errores (FR-010,
// FR-011). Un error no produce otros en cascada: sin establecimiento conocido no se revisa la
// ubicación. Las filas con error no producen plaza; si hay algún error no se incorpora nada.
func Validar(cat *Catalogo, nombreProceso string, filas []carga.Fila) ([]Plaza, []carga.ErrorFila) {
	var errs []carga.ErrorFila
	plazas := make([]Plaza, 0, len(filas))
	proceso := carga.Normalizar(nombreProceso)
	type terna struct{ renipress, profesion, modalidad string }
	porTerna := map[terna][]int{} // terna → índices en plazas candidatas
	candidatas := make([]Plaza, 0, len(filas))
	conError := map[int]bool{}

	for _, f := range filas {
		n := f.Numero
		mal := func(col int, codigo, motivo string, args ...any) {
			fila := n
			errs = append(errs, carga.ErrorFila{Fila: &fila, Columna: Columnas[col], Valor: f.Valores[col],
				Codigo: codigo, Motivo: fmt.Sprintf(motivo, args...)})
			conError[n] = true
		}
		v := func(col int) string { return strings.TrimSpace(f.Valores[col]) }
		vacio := map[int]bool{}
		for _, col := range obligatorias {
			if v(col) == "" {
				vacio[col] = true
				mal(col, "CAMPO_VACIO", "La columna %s es obligatoria", Columnas[col])
			}
		}
		p := Plaza{FilaOrigen: n}

		if !vacio[cProceso] && carga.Normalizar(v(cProceso)) != proceso {
			mal(cProceso, "PROCESO_DISTINTO", "La fila es del proceso %s y se carga en el %s", v(cProceso), nombreProceso)
		}
		if !vacio[cInstitucion] {
			if id, ok := cat.instituciones[carga.Normalizar(v(cInstitucion))]; ok {
				p.InstitucionID = id
			} else {
				mal(cInstitucion, "INSTITUCION_DESCONOCIDA", "La institución %s no está en el catálogo", v(cInstitucion))
			}
		}
		if !vacio[cRenipress] {
			p.CodigoRenipress = renipress(v(cRenipress))
			if est, ok := cat.establecimientos[p.CodigoRenipress]; !ok {
				mal(cRenipress, "ESTABLECIMIENTO_INEXISTENTE", "El código RENIPRESS %s no está en el catálogo", v(cRenipress))
			} else {
				p.Ubigeo = est.ubigeo
				u := cat.ubigeos[est.ubigeo]
				// RN-019: la institución de la fila es la dueña del establecimiento.
				if p.InstitucionID != "" && p.InstitucionID != est.institucion {
					mal(cInstitucion, "INSTITUCION_NO_CORRESPONDE", "El establecimiento %s pertenece a %s, no a %s",
						p.CodigoRenipress, est.institucion, p.InstitucionID)
				}
				for _, c := range []struct {
					col      int
					esperado string
				}{{cDepartamento, u.departamento}, {cProvincia, u.provincia}, {cDistrito, u.distrito}} {
					if !vacio[c.col] && carga.Normalizar(v(c.col)) != c.esperado {
						mal(c.col, "UBICACION_INCOHERENTE", "El establecimiento %s está en %s / %s / %s",
							p.CodigoRenipress, u.departamento, u.provincia, u.distrito)
					}
				}
			}
		}
		if !vacio[cProfesion] {
			codigo, ok := cat.profesiones[carga.Normalizar(v(cProfesion))]
			if !ok || !cat.admitidas[codigo] {
				mal(cProfesion, "PROFESION_NO_ADMITIDA", "La profesión %s no está admitida en el proceso", v(cProfesion))
			}
			p.Profesion = codigo
		}
		if !vacio[cModalidad] {
			p.Modalidad = carga.Normalizar(v(cModalidad))
			if !Modalidades[p.Modalidad] {
				mal(cModalidad, "MODALIDAD_INVALIDA", "La modalidad debe ser REMUNERADA o EQUIVALENTE")
			}
		}
		if !vacio[cGrado] {
			g, ok := grado(v(cGrado))
			if !ok {
				mal(cGrado, "GRADO_INVALIDO", "El grado de dificultad debe ser GD-1 a GD-5")
			}
			p.Grado = g
		}
		if !vacio[cCantidad] {
			c, err := strconv.Atoi(v(cCantidad))
			if err != nil || c <= 0 {
				mal(cCantidad, "CANTIDAD_NO_POSITIVA", "La cantidad debe ser un número entero mayor que 0")
			}
			p.Cantidad = c
		}

		if p.CodigoRenipress != "" && p.Profesion != "" && p.Modalidad != "" {
			t := terna{p.CodigoRenipress, p.Profesion, p.Modalidad}
			porTerna[t] = append(porTerna[t], len(candidatas))
		}
		candidatas = append(candidatas, p)
	}

	// RN-021: DUPLICADO en todas las filas que repiten la terna.
	for t, idx := range porTerna {
		if len(idx) < 2 {
			continue
		}
		for _, i := range idx {
			fila := candidatas[i].FilaOrigen
			errs = append(errs, carga.ErrorFila{Fila: &fila, Columna: Columnas[cRenipress], Valor: t.renipress,
				Codigo: "DUPLICADO", Motivo: fmt.Sprintf("El establecimiento %s ya tiene una fila de %s %s en el archivo",
					t.renipress, t.profesion, t.modalidad)})
			conError[fila] = true
		}
	}
	for _, p := range candidatas {
		if !conError[p.FilaOrigen] {
			plazas = append(plazas, p)
		}
	}
	ordenarErrores(errs)
	return plazas, errs
}

// ordenarErrores ordena por fila y luego por columna de la plantilla.
func ordenarErrores(errs []carga.ErrorFila) {
	pos := map[string]int{}
	for i, c := range Columnas {
		pos[c] = i
	}
	clave := func(e carga.ErrorFila) (int, int) {
		f := 0
		if e.Fila != nil {
			f = *e.Fila
		}
		return f, pos[e.Columna]
	}
	sort.SliceStable(errs, func(i, j int) bool {
		fi, ci := clave(errs[i])
		fj, cj := clave(errs[j])
		return fi < fj || fi == fj && ci < cj
	})
}
