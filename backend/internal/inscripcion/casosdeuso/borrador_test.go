package casosdeuso

import "testing"

func TestValidarDatosBorrador(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		datos  Datos
		valido bool
	}{
		{"parcial", Datos{Profesion: "MED", Paso: 1}, true},
		{"completo", Datos{Profesion: "MED", Paso: 3, Correo: "persona@example.test", Celular: "999123456"}, true},
		{"paso inválido", Datos{Profesion: "MED", Paso: 4}, false},
		{"profesión vacía", Datos{Profesion: " ", Paso: 1}, false},
		{"nombre en correo", Datos{Profesion: "MED", Paso: 1, Correo: "Ana <a@example.test>"}, false},
		{"celular incompleto", Datos{Profesion: "MED", Paso: 1, Celular: "123"}, false},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			if err := validarDatos(caso.datos); (err == nil) != caso.valido {
				t.Fatalf("validación inesperada: %v", err)
			}
		})
	}
}
