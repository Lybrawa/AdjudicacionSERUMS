package composicion

import (
	"testing"

	accesoweb "serums/backend/internal/acceso/web"
	inscripcioncu "serums/backend/internal/inscripcion/casosdeuso"
)

// Las tareas de limpieza: sesiones vencidas cada 10 min e idempotencia cada hora.
func TestSegundoPlanoArmaLasTareasDeLimpieza(t *testing.T) {
	sp := SegundoPlano(nil, nil)
	if len(sp.Tareas) != 3 || sp.Tareas[0].Nombre != "purgar-sesiones" || sp.Tareas[1].Nombre != "repartir-revision-inscripcion" || sp.Tareas[2].Nombre != "purgar-idempotencia" {
		t.Fatalf("%+v", sp.Tareas)
	}
	for _, ta := range sp.Tareas {
		if ta.Cada <= 0 || ta.Ejecutar == nil {
			t.Errorf("tarea incompleta: %+v", ta)
		}
	}
}

func TestNuevoServidorRegistraRutasInscripcionConBFF(t *testing.T) {
	h, err := NuevoServidor(Dependencias{
		BFF:                   &accesoweb.BFF{},
		DocumentosInscripcion: &inscripcioncu.Documentos{},
	})
	if err != nil || h == nil {
		t.Fatalf("NuevoServidor falló: %v %v", h, err)
	}
}
