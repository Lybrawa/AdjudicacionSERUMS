package casosdeuso

import (
	"context"
	"math/big"
	"regexp"
	"strings"

	"serums/backend/internal/proceso"
)

type Decision struct {
	Resultado  string `json:"resultado"`
	Causal     string `json:"causal,omitempty"`
	Fundamento string `json:"fundamento,omitempty"`
	PPP        string `json:"ppp,omitempty"`
}

var decimalPPP = regexp.MustCompile(`^[0-9]{1,2}(\.[0-9]{1,10})?$`)

func (s Revisores) Dictaminar(ctx context.Context, a AccionExpediente, d Decision) error {
	switch d.Resultado {
	case "APTO":
		valor, ok := new(big.Rat).SetString(d.PPP)
		if !decimalPPP.MatchString(d.PPP) || !ok || valor.Cmp(big.NewRat(20, 1)) > 0 ||
			d.Causal != "" || d.Fundamento != "" {
			return proceso.Invalido("DICTAMEN_INVALIDO", "Indique el PPP acreditado entre 0 y 20, sin causal de rechazo")
		}
	case "NO_APTO":
		d.Fundamento = strings.TrimSpace(d.Fundamento)
		if (d.Causal != "IMPEDIMENTO_CONFIRMADO" && d.Causal != "SIN_SUBSANACION" && d.Causal != "CORRECCION_INSUFICIENTE") || d.Fundamento == "" || len(d.Fundamento) > 1000 || d.PPP != "" {
			return proceso.Invalido("DICTAMEN_INVALIDO", "Indique una causal válida y fundamente la decisión")
		}
	default:
		return proceso.Invalido("DICTAMEN_INVALIDO", "Seleccione APTO o NO_APTO")
	}
	return s.Repo.Dictaminar(ctx, a, d)
}
