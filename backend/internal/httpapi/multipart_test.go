package httpapi

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"serums/backend/internal/carga"
	"serums/backend/internal/correccion"
	"serums/backend/internal/proceso"
)

type parteForm struct {
	campo, archivo string
	contenido      []byte
}

// formulario arma un multipart/form-data; si cortar > 0, se quitan esos bytes del final (cuerpo
// truncado, como una conexión que se cae a mitad de la subida).
func formulario(t *testing.T, cortar int, partes ...parteForm) *http.Request {
	t.Helper()
	var b bytes.Buffer
	mw := multipart.NewWriter(&b)
	for _, p := range partes {
		var err error
		var w interface{ Write([]byte) (int, error) }
		if p.archivo != "" {
			w, err = mw.CreateFormFile(p.campo, p.archivo)
		} else {
			w, err = mw.CreateFormField(p.campo)
		}
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(p.contenido)
	}
	_ = mw.Close()
	cuerpo := b.Bytes()[:b.Len()-cortar]
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(cuerpo))
	r.Header.Set("Content-Type", mw.FormDataContentType())
	return r
}

func esDatosInvalidos(err error) bool {
	r, ok := proceso.ComoRechazo(err)
	return ok && r.Codigo == "DATOS_INVALIDOS"
}

// RN-024: el archivo se lee sin pasar de 20 MB y con los campos de texto del formulario.
func TestLeerArchivo(t *testing.T) {
	w := httptest.NewRecorder()
	a, err := LeerArchivo(w, formulario(t, 0,
		parteForm{campo: "motivo", contenido: []byte("corrige")},
		parteForm{campo: "largo", contenido: bytes.Repeat([]byte("x"), 2000)},
		parteForm{campo: "archivo", archivo: "vacio.csv"},
		parteForm{campo: "archivo", archivo: "segundo.csv", contenido: []byte("ignorado")}))
	if err != nil || a.Nombre != "vacio.csv" || a.Contenido == nil || len(a.Contenido) != 0 ||
		a.Campos["motivo"] != "corrige" || a.Campos["largo"] != "" {
		t.Fatalf("formulario válido: %+v %v", a, err)
	}

	grande := make([]byte, carga.TamanoMaximo+10)
	if a, err = LeerArchivo(w, formulario(t, 0, parteForm{campo: "archivo", archivo: "g.csv", contenido: grande})); err != nil ||
		a.Contenido != nil || a.Tamano != int64(len(grande)) {
		t.Fatalf("archivo grande: %v %v", a.Tamano, err)
	}

	sinMultipart := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}"))
	if _, err := LeerArchivo(w, sinMultipart); !esDatosInvalidos(err) {
		t.Errorf("sin multipart: %v", err)
	}
	if _, err := LeerArchivo(w, formulario(t, 0, parteForm{campo: "motivo", contenido: []byte("x")})); !esDatosInvalidos(err) {
		t.Errorf("sin archivo: %v", err)
	}
	// Cuerpos truncados en cada parte: el error de lectura se propaga.
	for nombre, r := range map[string]*http.Request{
		"cierre":        formulario(t, 10, parteForm{campo: "archivo", archivo: "a.csv", contenido: []byte("a")}),
		"campo":         formulario(t, 60, parteForm{campo: "motivo", contenido: []byte("x")}),
		"archivo":       formulario(t, 60, parteForm{campo: "archivo", archivo: "a.csv", contenido: []byte("abc")}),
		"archivoGrande": formulario(t, 60, parteForm{campo: "archivo", archivo: "g.csv", contenido: grande}),
	} {
		if _, err := LeerArchivo(w, r); err == nil || esDatosInvalidos(err) && nombre != "cierre" {
			t.Errorf("%s truncado: %v", nombre, err)
		}
	}
}

func TestLeerDocumento(t *testing.T) {
	w := httptest.NewRecorder()
	doc, campos, err := leerDocumento(w, formulario(t, 0,
		parteForm{campo: "datos", contenido: []byte(`{}`)},
		parteForm{campo: "documento", archivo: "r.pdf", contenido: []byte("%PDF")},
		parteForm{campo: "documento", archivo: "otro.pdf", contenido: []byte("%PDF")}), "documento")
	if err != nil || doc.Nombre != "r.pdf" || string(doc.Contenido) != "%PDF" || campos["datos"] != "{}" {
		t.Fatalf("formulario válido: %+v %v", doc, err)
	}

	grande := make([]byte, correccion.TamanoMaximoDocumento+5)
	if doc, _, err = leerDocumento(w, formulario(t, 0, parteForm{campo: "documento", archivo: "g.pdf", contenido: grande}), "documento"); err != nil ||
		doc.Contenido != nil || doc.Tamano != int64(len(grande)) {
		t.Fatalf("documento grande: %v", err)
	}
	if _, _, err := leerDocumento(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{}")), "documento"); !esDatosInvalidos(err) {
		t.Errorf("sin multipart: %v", err)
	}
	campoGrande := formulario(t, 0, parteForm{campo: "datos", contenido: make([]byte, LimiteCampoDocumento+1)})
	if _, _, err := leerDocumento(w, campoGrande, "documento"); !esDatosInvalidos(err) {
		t.Errorf("campo grande: %v", err)
	}
	for nombre, r := range map[string]*http.Request{
		"cierre":          formulario(t, 10, parteForm{campo: "documento", archivo: "a.pdf", contenido: []byte("a")}),
		"campo":           formulario(t, 60, parteForm{campo: "datos", contenido: []byte("x")}),
		"documento":       formulario(t, 60, parteForm{campo: "documento", archivo: "a.pdf", contenido: []byte("abc")}),
		"documentoGrande": formulario(t, 60, parteForm{campo: "documento", archivo: "g.pdf", contenido: grande}),
	} {
		if _, _, err := leerDocumento(w, r, "documento"); err == nil {
			t.Errorf("%s truncado debía fallar", nombre)
		}
	}
}

func TestDatosResolucionRechazaJSONInvalido(t *testing.T) {
	for _, datos := range []string{"", "{", `{"desconocido":1}`} {
		if _, err := datosResolucion(map[string]string{"datos": datos}); !esDatosInvalidos(err) {
			t.Errorf("%q: %v", datos, err)
		}
	}
}
