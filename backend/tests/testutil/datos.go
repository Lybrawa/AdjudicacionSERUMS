package testutil

import (
	"bytes"
	"context"
	"mime/multipart"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	esquema "serums/backend/db"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/gendatos"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

// Generados crea los archivos sintéticos en una carpeta temporal (T013) y devuelve la carpeta y lo
// esperado. Con oferta = 15000 y padron = 40000 reproduce los volúmenes de la especificación.
func Generados(t testing.TB, oferta, erroresOferta, padron, erroresPadron int) (string, *gendatos.Esperado) {
	t.Helper()
	dir := t.TempDir()
	esp, err := gendatos.Generar(gendatos.Opciones{
		Semilla: 2026, Proceso: "2026-II", Oferta: oferta, ErroresOferta: erroresOferta,
		Padron: padron, ErroresPadron: erroresPadron, Salida: dir,
	}, esquema.Semillas)
	if err != nil {
		t.Fatalf("generar datos: %v", err)
	}
	return dir, esp
}

// Leer devuelve el contenido de un archivo.
func Leer(t testing.TB, ruta string) []byte {
	t.Helper()
	b, err := os.ReadFile(ruta) // #nosec G304 -- utilidad de pruebas que lee testdata
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Testdata devuelve la ruta de un archivo de backend/testdata.
func Testdata(nombre string) string {
	_, archivo, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(archivo), "..", "..", "testdata", nombre)
}

// ProcesoConfigurado crea el proceso con la configuración de ejemplo (versión 1) y devuelve su id.
func ProcesoConfigurado(t testing.TB, pool *pgxpool.Pool, anio int, periodo string) string {
	t.Helper()
	ctx := context.Background()
	e := auditoria.Entrada{Usuario: "admin1", Rol: "administrador_funcional", IP: "127.0.0.1"}
	p, err := procesopg.NuevoServicio(pool, nil).Crear(ctx, anio, periodo, e)
	if err != nil {
		t.Fatalf("crear proceso: %v", err)
	}
	e.Accion = proceso.AccionGuardarConfiguracion
	if _, err := procesopg.NuevoServicio(pool, nil).GuardarConfiguracion(ctx, p.ID, proceso.ConfiguracionDeEjemplo(), 0, e); err != nil {
		t.Fatalf("configurar proceso: %v", err)
	}
	return p.ID
}

// Multipart arma un cuerpo multipart/form-data con el campo "archivo".
func Multipart(t testing.TB, nombre string, contenido []byte) ([]byte, string) {
	return MultipartCampos(t, nombre, contenido, nil)
}

// MultipartCampos arma el multipart con el archivo y campos de texto adicionales.
func MultipartCampos(t testing.TB, nombre string, contenido []byte, campos map[string]string) ([]byte, string) {
	t.Helper()
	return MultipartCampo(t, "archivo", nombre, contenido, campos)
}

// MultipartCampo arma el multipart con el archivo en el campo dado y campos de texto adicionales.
func MultipartCampo(t testing.TB, campoArchivo, nombre string, contenido []byte, campos map[string]string) ([]byte, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for k, v := range campos {
		if err := w.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	parte, err := w.CreateFormFile(campoArchivo, nombre)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parte.Write(contenido); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes(), w.FormDataContentType()
}
