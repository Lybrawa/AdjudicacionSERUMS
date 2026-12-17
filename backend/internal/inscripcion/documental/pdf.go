// Package documental implements PDF validation, storage and academic receipts for the demo.
package documental

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func ValidarPDF(ctx context.Context, contenido []byte) error {
	if !bytes.HasPrefix(contenido, []byte("%PDF-")) {
		return errors.New("cabecera PDF inválida")
	}
	ctx, cancelar := context.WithTimeout(ctx, 3*time.Second)
	defer cancelar()
	conf := model.NewStatelessConfiguration()
	conf.ValidationMode = model.ValidationStrict
	doc, err := api.ReadAndValidate(ctx, bytes.NewReader(contenido), conf)
	if err != nil {
		return err
	}
	if doc.Encrypt != nil || doc.PageCount < 1 || doc.PageCount > 25 || len(doc.Table) > 5000 {
		return errors.New("documento cifrado o fuera de los límites de la demostración")
	}
	for _, obj := range doc.Table {
		if obj != nil && !obj.Free && activo(obj.Object, 0) {
			return errors.New("el PDF contiene contenido activo")
		}
	}
	return nil
}

func activo(obj types.Object, profundidad int) bool {
	if profundidad > 64 {
		return true
	}
	switch v := obj.(type) {
	case types.Dict:
		for k, o := range v {
			switch k {
			case "AA", "OpenAction", "JS", "JavaScript", "EmbeddedFiles", "EF", "AcroForm", "XFA", "RichMedia", "Launch":
				return true
			}
			if activo(o, profundidad+1) {
				return true
			}
		}
	case types.Array:
		for _, o := range v {
			if activo(o, profundidad+1) {
				return true
			}
		}
	case types.StreamDict:
		return activo(v.Dict, profundidad+1)
	case types.Name:
		switch string(v) {
		case "JavaScript", "Launch", "SubmitForm", "ImportData", "RichMedia", "FileAttachment":
			return true
		}
	}
	return false
}

type Firmante struct{ clave ed25519.PrivateKey }

func NuevoFirmante(semillaB64 string) (Firmante, error) {
	b, err := base64.StdEncoding.DecodeString(semillaB64)
	if err != nil || len(b) != ed25519.SeedSize {
		return Firmante{}, errors.New("la semilla del cargo debe tener 32 bytes en base64")
	}
	return Firmante{clave: ed25519.NewKeyFromSeed(b)}, nil
}

func (f Firmante) Cargo(id, proceso, expediente, profesion, colegiatura, ppp string, instante time.Time) ([]byte, error) {
	return f.recibo("SERUMS - Cargo academico de inscripcion", id, proceso, expediente, profesion, colegiatura, ppp, instante)
}

func (f Firmante) Constancia(id, proceso, expediente, profesion, colegiatura, ppp string, instante time.Time) ([]byte, error) {
	return f.recibo("SERUMS - Constancia de subsanacion", id, proceso, expediente, profesion, colegiatura, ppp, instante)
}

func (f Firmante) recibo(titulo, id, proceso, expediente, profesion, colegiatura, ppp string, instante time.Time) ([]byte, error) {
	if len(f.clave) != ed25519.PrivateKeySize {
		return nil, errors.New("falta la clave de firma")
	}
	campos := []string{titulo, "Recepcion: " + id, "Proceso: " + proceso,
		"Expediente: " + expediente, "Profesion: " + profesion, "Fecha UTC: " + instante.UTC().Format(time.RFC3339Nano),
		"SHA-256 colegiatura: " + colegiatura, "SHA-256 PPP: " + ppp}
	carga := strings.Join(campos, "\n")
	firma := base64.StdEncoding.EncodeToString(ed25519.Sign(f.clave, []byte(carga)))
	publica := base64.StdEncoding.EncodeToString(f.clave.Public().(ed25519.PublicKey))
	return paginaPDF(append(campos, "Clave Ed25519: "+publica, "Firma Ed25519:", firma)), nil
}

func paginaPDF(lineas []string) []byte {
	var contenido strings.Builder
	contenido.WriteString("BT /F1 9 Tf 44 780 Td 15 TL\n")
	for _, l := range lineas {
		texto := strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)").Replace(l)
		fmt.Fprintf(&contenido, "(%s) Tj T*\n", texto)
	}
	contenido.WriteString("ET")
	objetos := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Courier >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", contenido.Len(), contenido.String()),
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objetos))
	for i, obj := range objetos {
		offsets[i] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objetos)+1)
	for _, off := range offsets {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objetos)+1, xref)
	return pdf.Bytes()
}
