package merito

import (
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"serums/backend/internal/proceso"
)

// ReglasMerito agrupa los parámetros versionados del proceso aplicables al orden de mérito.
type ReglasMerito struct {
	PesoEvaluacion        string
	PesoPromedioPonderado string
	DecimalesPuntaje      int
	CriterioDesempate     []string
}

// EntradaApto es un postulante apto proveniente de la entrega congelada de la 003 (o fase previa).
type EntradaApto struct {
	ExpedienteID    string
	Usuario         string
	Profesion       string
	TipoDocumento   string
	NumeroDocumento string
	NombreCompleto  string
	Nota            string
	PPP             string
	Bonificacion    string
	InscritoEn      time.Time
}

// PosicionCalculada representa el resultado determinista por postulante apto.
type PosicionCalculada struct {
	ExpedienteID         string    `json:"expedienteId"`
	Usuario              string    `json:"-"`
	Profesion            string    `json:"profesion"`
	TipoDocumento        string    `json:"tipoDocumento"`
	DocumentoEnmascarado string    `json:"documentoEnmascarado"`
	NombreCompleto       string    `json:"nombreCompleto"`
	NotaEvaluacion       string    `json:"notaEvaluacion"`
	PPPVerificado        string    `json:"pppVerificado"`
	BonificacionAplicada string    `json:"bonificacionAplicada"`
	PuntajeFinal         string    `json:"puntajeFinal"`
	InscritoEn           time.Time `json:"inscritoEn"`
	GrupoEmpate          string    `json:"grupoEmpate,omitempty"`
	Puesto               int       `json:"puesto"`
	EmpatePendiente      bool      `json:"empatePendiente"`
}

// ResultadoCalculo resume el orden de mérito determinista generado por CalcularOrdenMerito.
type ResultadoCalculo struct {
	Posiciones        []PosicionCalculada
	EmpatesPendientes int
	HuellaCalculo     string
}

func parsearRat(valor, nombre string) (*big.Rat, error) {
	s := strings.TrimSpace(valor)
	if s == "" {
		return nil, proceso.Invalido("DATO_INVALIDO", fmt.Sprintf("valor vacío para %s", nombre))
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, proceso.Invalido("DATO_INVALIDO", fmt.Sprintf("valor numérico inválido para %s: %q", nombre, valor))
	}
	return r, nil
}

// truncarRat trunca hacia cero un número racional exacto a exactamente decimales dígitos decimales.
func truncarRat(r *big.Rat, decimales int) string {
	if decimales < 0 {
		decimales = 0
	}
	neg := r.Sign() < 0
	abs := new(big.Rat).Abs(r)
	escala := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(decimales)), nil)
	num := new(big.Int).Mul(abs.Num(), escala)
	enteroEscalado := new(big.Int).Quo(num, abs.Denom()) // truncamiento hacia cero exacto
	if decimales == 0 {
		if neg && enteroEscalado.Sign() > 0 {
			return "-" + enteroEscalado.String()
		}
		return enteroEscalado.String()
	}
	parteEnt := new(big.Int)
	parteFrac := new(big.Int)
	parteEnt.QuoRem(enteroEscalado, escala, parteFrac)
	fracStr := parteFrac.String()
	if len(fracStr) < decimales {
		fracStr = strings.Repeat("0", decimales-len(fracStr)) + fracStr
	}
	prefijo := ""
	if neg && enteroEscalado.Sign() > 0 {
		prefijo = "-"
	}
	return prefijo + parteEnt.String() + "." + fracStr
}

// CalcularPuntajeFinal aplica exactamente nota*peso_evaluacion + ppp*peso_promedio_ponderado + bonificacion
// usando aritmética racional (math/big.Rat) y truncando a reglas.DecimalesPuntaje sin redondear (FR-002).
func CalcularPuntajeFinal(nota, ppp, bonificacion string, reglas ReglasMerito) (string, error) {
	rNota, err := parsearRat(nota, "nota")
	if err != nil {
		return "", err
	}
	rPPP, err := parsearRat(ppp, "ppp")
	if err != nil {
		return "", err
	}
	rPesoEval, err := parsearRat(reglas.PesoEvaluacion, "peso_evaluacion")
	if err != nil {
		return "", err
	}
	rPesoPPP, err := parsearRat(reglas.PesoPromedioPonderado, "peso_promedio_ponderado")
	if err != nil {
		return "", err
	}
	bono := strings.TrimSpace(bonificacion)
	if bono == "" {
		bono = "0"
	}
	rBono, err := parsearRat(bono, "bonificacion")
	if err != nil {
		return "", err
	}

	termEval := new(big.Rat).Mul(rNota, rPesoEval)
	termPPP := new(big.Rat).Mul(rPPP, rPesoPPP)
	total := new(big.Rat).Add(termEval, termPPP)
	total.Add(total, rBono)
	return truncarRat(total, reglas.DecimalesPuntaje), nil
}

type itemOrden struct {
	pos      PosicionCalculada
	puntajeR *big.Rat
	notaR    *big.Rat
	pppR     *big.Rat
}

func compararCriterio(criterio string, a, b itemOrden) int {
	switch strings.ToLower(strings.TrimSpace(criterio)) {
	case "fecha_inscripcion", "instante_inscripcion", "fecha_hora_inscripcion":
		if a.pos.InscritoEn.Before(b.pos.InscritoEn) {
			return -1
		}
		if a.pos.InscritoEn.After(b.pos.InscritoEn) {
			return 1
		}
		return 0
	case "nota_evaluacion", "nota":
		return b.notaR.Cmp(a.notaR)
	case "ppp", "promedio_ponderado":
		return b.pppR.Cmp(a.pppR)
	default:
		return 0
	}
}

func compararItems(a, b itemOrden, criterios []string) int {
	if c := b.puntajeR.Cmp(a.puntajeR); c != 0 {
		return c
	}
	for _, crit := range criterios {
		if c := compararCriterio(crit, a, b); c != 0 {
			return c
		}
	}
	return 0
}

// CalcularOrdenMerito ordena por profesión y puntaje exacto, aplica criterios de desempate y marca
// los grupos con empate persistente para sorteo público verificable (FR-002 a FR-005).
func CalcularOrdenMerito(entradas []EntradaApto, reglas ReglasMerito) (ResultadoCalculo, error) {
	if reglas.DecimalesPuntaje < 0 || reglas.DecimalesPuntaje > 6 {
		return ResultadoCalculo{}, proceso.Invalido("REGLA_INVALIDA", "decimales_puntaje debe estar entre 0 y 6")
	}
	porProfesion := make(map[string][]itemOrden)
	profesiones := make([]string, 0)
	for _, e := range entradas {
		bono := strings.TrimSpace(e.Bonificacion)
		if bono == "" {
			bono = "0.0000"
		}
		puntajeStr, err := CalcularPuntajeFinal(e.Nota, e.PPP, bono, reglas)
		if err != nil {
			return ResultadoCalculo{}, err
		}
		pR, _ := new(big.Rat).SetString(puntajeStr)
		nR, _ := new(big.Rat).SetString(strings.TrimSpace(e.Nota))
		pppR, _ := new(big.Rat).SetString(strings.TrimSpace(e.PPP))
		it := itemOrden{
			pos: PosicionCalculada{
				ExpedienteID:         e.ExpedienteID,
				Usuario:              e.Usuario,
				Profesion:            e.Profesion,
				TipoDocumento:        e.TipoDocumento,
				DocumentoEnmascarado: EnmascararDocumento(e.NumeroDocumento),
				NombreCompleto:       strings.TrimSpace(e.NombreCompleto),
				NotaEvaluacion:       truncarRat(nR, 4),
				PPPVerificado:        truncarRat(pppR, 4),
				BonificacionAplicada: bono,
				PuntajeFinal:         puntajeStr,
				InscritoEn:           e.InscritoEn.UTC(),
			},
			puntajeR: pR,
			notaR:    nR,
			pppR:     pppR,
		}
		if _, ok := porProfesion[e.Profesion]; !ok {
			profesiones = append(profesiones, e.Profesion)
		}
		porProfesion[e.Profesion] = append(porProfesion[e.Profesion], it)
	}
	sort.Strings(profesiones)

	var todas []PosicionCalculada
	empatesPendientes := 0

	for _, prof := range profesiones {
		lista := porProfesion[prof]
		sort.SliceStable(lista, func(i, j int) bool {
			if c := compararItems(lista[i], lista[j], reglas.CriterioDesempate); c != 0 {
				return c < 0
			}
			return lista[i].pos.ExpedienteID < lista[j].pos.ExpedienteID
		})
		for i := 0; i < len(lista); {
			j := i + 1
			for j < len(lista) && compararItems(lista[i], lista[j], reglas.CriterioDesempate) == 0 {
				j++
			}
			if j-i > 1 {
				empatesPendientes++
				grupoClave := fmt.Sprintf("%s-%s-%d", prof, lista[i].pos.PuntajeFinal, i+1)
				for k := i; k < j; k++ {
					lista[k].pos.Puesto = k + 1
					lista[k].pos.EmpatePendiente = true
					lista[k].pos.GrupoEmpate = grupoClave
				}
			} else {
				lista[i].pos.Puesto = i + 1
			}
			i = j
		}
		for _, it := range lista {
			todas = append(todas, it.pos)
		}
	}

	huella, err := HuellaCanonica(todas)
	if err != nil {
		return ResultadoCalculo{}, err
	}
	return ResultadoCalculo{
		Posiciones:        todas,
		EmpatesPendientes: empatesPendientes,
		HuellaCalculo:     huella,
	}, nil
}
