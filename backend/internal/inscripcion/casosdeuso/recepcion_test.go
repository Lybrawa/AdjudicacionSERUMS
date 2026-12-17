package casosdeuso

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/integridad"
	"serums/backend/internal/proceso"
)

type repoDocumentalFalso struct {
	errTitular   error
	errGuardar   error
	errConfirmar error
	guardados    int
	confirmados  int
}

func (r *repoDocumentalFalso) VerificarTitular(context.Context, AccionExpediente) error {
	return r.errTitular
}
func (r *repoDocumentalFalso) GuardarArchivo(_ context.Context, _ AccionExpediente, tipo string, _ []byte) (Archivo, int, error) {
	if r.errGuardar != nil {
		return Archivo{}, 0, r.errGuardar
	}
	r.guardados++
	return Archivo{ID: "6f1c1b7e-0000-4000-8000-000000000001", Tipo: tipo, Estado: "VALIDADO"}, r.guardados + 1, nil
}
func (r *repoDocumentalFalso) Subsanar(context.Context, AccionExpediente, []string) (Recepcion, int, error) {
	return Recepcion{}, 0, nil
}
func (r *repoDocumentalFalso) Confirmar(context.Context, AccionExpediente, Confirmacion) (Recepcion, int, error) {
	if r.errConfirmar != nil {
		return Recepcion{}, 0, r.errConfirmar
	}
	r.confirmados++
	return Recepcion{ID: "6f1c1b7e-0000-4000-8000-000000000099", Instante: time.Date(2026, 12, 16, 18, 0, 0, 0, time.UTC), Clase: "CARGO"}, 4, nil
}
func (r *repoDocumentalFalso) Cargo(context.Context, AccionExpediente, string) ([]byte, error) {
	return nil, nil
}
func (r *repoDocumentalFalso) Archivo(context.Context, AccionExpediente, string, bool, bool) ([]byte, error) {
	return nil, nil
}

type escanerFalso struct {
	infectado bool
	err       error
}

func (e *escanerFalso) Analizar(context.Context, []byte) (antivirus.Resultado, error) {
	if e.err != nil {
		return antivirus.Resultado{}, e.err
	}
	return antivirus.Resultado{Infectado: e.infectado}, nil
}

func TestRecepcionValidacionesArchivoAntivirusYConfirmacion(t *testing.T) {
	ctx := context.Background()
	repo := &repoDocumentalFalso{}
	escaner := &escanerFalso{}
	svc := Documentos{
		Repo:    repo,
		Escaner: escaner,
		ValidarPDF: func(_ context.Context, b []byte) error {
			if !bytes.HasPrefix(b, []byte("%PDF-1.7")) {
				return errors.New("pdf inválido")
			}
			return nil
		},
	}
	a := AccionExpediente{Proceso: "p1", Expediente: "e1", Version: 1, Clave: "k1"}

	if _, _, err := svc.Adjuntar(ctx, a, "OTRO", bytes.NewBufferString("%PDF-1.7")); err == nil {
		t.Fatal("debió rechazar tipo de documento inválido")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "TIPO_INVALIDO" {
		t.Fatalf("esperaba TIPO_INVALIDO, obtuve %v", err)
	}

	grande := bytes.Repeat([]byte("A"), MaximoPDFDemo+1)
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewReader(grande)); err == nil {
		t.Fatal("debió rechazar archivo mayor a 1 MB decimal")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "ARCHIVO_DEMASIADO_GRANDE" {
		t.Fatalf("esperaba ARCHIVO_DEMASIADO_GRANDE, obtuve %v", err)
	}

	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("no-es-pdf")); err == nil {
		t.Fatal("debió rechazar PDF inválido")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "PDF_INVALIDO" {
		t.Fatalf("esperaba PDF_INVALIDO, obtuve %v", err)
	}

	escaner.infectado = true
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); err == nil {
		t.Fatal("debió rechazar archivo infectado por antivirus")
	} else if r, ok := proceso.ComoRechazo(err); !ok || r.Codigo != "ARCHIVO_RECHAZADO" {
		t.Fatalf("esperaba ARCHIVO_RECHAZADO, obtuve %v", err)
	}
	escaner.infectado = false

	escaner.err = errors.New("clamav caído")
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); !errors.Is(err, antivirus.ErrNoDisponible) {
		t.Fatalf("esperaba ErrNoDisponible cuando falla ClamAV, obtuve %v", err)
	}
	escaner.err = nil

	// Doble copia con fallo transitorio y reintento exitoso.
	repo.errGuardar = ErrCustodia
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); !errors.Is(err, ErrCustodia) {
		t.Fatalf("esperaba ErrCustodia cuando falla una copia, obtuve %v", err)
	}
	repo.errGuardar = nil
	if doc, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7 ok")); err != nil || doc.Estado != "VALIDADO" {
		t.Fatalf("reintento válido falló: %+v %v", doc, err)
	}

	// Confirmación exige declaración y autorización separadas y dos UUID distintos.
	u1 := "6f1c1b7e-0000-4000-8000-000000000001"
	u2 := "6f1c1b7e-0000-4000-8000-000000000002"
	if _, _, err := svc.Confirmar(ctx, a, Confirmacion{Declaracion: true, Autoriza: false, Documentos: []string{u1, u2}}); err == nil {
		t.Fatal("debió exigir autorización de correo independiente")
	}
	if _, _, err := svc.Confirmar(ctx, a, Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{u1, u1}}); err == nil {
		t.Fatal("debió rechazar documentos repetidos")
	}
	if rec, _, err := svc.Confirmar(ctx, a, Confirmacion{Declaracion: true, Autoriza: true, Documentos: []string{u1, u2}}); err != nil || rec.Clase != "CARGO" {
		t.Fatalf("confirmación válida falló: %+v %v", rec, err)
	}

	repo.errTitular = SinBorrador()
	if _, _, err := svc.Adjuntar(ctx, a, Colegiatura, bytes.NewBufferString("%PDF-1.7")); err == nil {
		t.Fatal("debió propagar error de titular")
	}
}

type repoRevisionFalso struct {
	dictaminado Decision
	reasignado  Reasignacion
}

func (r *repoRevisionFalso) Resumen(context.Context, string) (ResumenRevision, error) {
	return ResumenRevision{}, nil
}
func (r *repoRevisionFalso) Cerrar(context.Context, AccionExpediente) (Cierre, error) {
	return Cierre{}, nil
}
func (r *repoRevisionFalso) MisProcesos(context.Context, string) ([]ProcesoParaRevision, error) {
	return nil, nil
}
func (r *repoRevisionFalso) Bandeja(context.Context, string, string, bool, string, string) (Bandeja, error) {
	return Bandeja{}, nil
}
func (r *repoRevisionFalso) Detalle(context.Context, AccionExpediente) (DetalleRevision, error) {
	return DetalleRevision{}, nil
}
func (r *repoRevisionFalso) RegistrarRevision(context.Context, AccionExpediente, Revision) error {
	return nil
}
func (r *repoRevisionFalso) Devolver(context.Context, AccionExpediente) error { return nil }
func (r *repoRevisionFalso) Dictaminar(_ context.Context, _ AccionExpediente, d Decision) error {
	r.dictaminado = d
	return nil
}
func (r *repoRevisionFalso) Reasignar(_ context.Context, _ AccionExpediente, re Reasignacion) (EntradaBandeja, error) {
	r.reasignado = re
	return EntradaBandeja{Revisor: re.Revisor}, nil
}

func TestDictamenReasignacionYErroresCasosDeUso(t *testing.T) {
	ctx := context.Background()
	repo := &repoRevisionFalso{}
	rev := Revisores{Repo: repo}
	a := AccionExpediente{Proceso: "p1", Expediente: "e1", Version: 1}

	if err := rev.Dictaminar(ctx, a, Decision{Resultado: "OTRO"}); err == nil {
		t.Fatal("debió rechazar resultado desconocido")
	}
	if err := rev.Dictaminar(ctx, a, Decision{Resultado: "APTO", PPP: "21.0000"}); err == nil {
		t.Fatal("debió rechazar PPP mayor a 20")
	}
	if err := rev.Dictaminar(ctx, a, Decision{Resultado: "APTO", PPP: "15.5000", Causal: "SIN_SUBSANACION"}); err == nil {
		t.Fatal("APTO no puede llevar causal")
	}
	if err := rev.Dictaminar(ctx, a, Decision{Resultado: "APTO", PPP: "15.5000"}); err != nil || repo.dictaminado.PPP != "15.5000" {
		t.Fatalf("APTO válido falló: %v", err)
	}
	if err := rev.Dictaminar(ctx, a, Decision{Resultado: "NO_APTO", Causal: "OTRA", Fundamento: "x"}); err == nil {
		t.Fatal("debió rechazar causal inválida")
	}
	if err := rev.Dictaminar(ctx, a, Decision{Resultado: "NO_APTO", Causal: "SIN_SUBSANACION", Fundamento: "  "}); err == nil {
		t.Fatal("debió exigir fundamento")
	}
	if err := rev.Dictaminar(ctx, a, Decision{Resultado: "NO_APTO", Causal: "SIN_SUBSANACION", Fundamento: "No subsanó a tiempo"}); err != nil {
		t.Fatalf("NO_APTO válido falló: %v", err)
	}

	if _, err := rev.Reasignar(ctx, a, Reasignacion{Revisor: "", Motivo: "x"}); err == nil {
		t.Fatal("debió exigir revisor")
	}
	if _, err := rev.Reasignar(ctx, a, Reasignacion{Revisor: "rev2", Motivo: ""}); err == nil {
		t.Fatal("debió exigir motivo")
	}
	if ent, err := rev.Reasignar(ctx, a, Reasignacion{Revisor: " rev2 ", Motivo: " carga "}); err != nil || ent.Revisor != "rev2" {
		t.Fatalf("reasignación válida falló: %+v %v", ent, err)
	}
	if ExpedienteNoAsignado() == nil || ProcesoNoDisponible() == nil || SinBorrador() == nil {
		t.Fatal("errores de dominio no pueden ser nil")
	}
}

type procFalso struct {
	p   *proceso.Proceso
	err error
}

func (f procFalso) Obtener(context.Context, string) (*proceso.Proceso, error) { return f.p, f.err }

type verifFalso struct {
	res []integridad.Resultado
	inc *string
	err error
}

func (v verifFalso) Verificar(context.Context, string, string, auditoria.Entrada) ([]integridad.Resultado, *string, error) {
	return v.res, v.inc, v.err
}

type repoAperturaFalso struct {
	fecha *time.Time
	err   error
}

func (r repoAperturaFalso) FechaApertura(context.Context, string) (*time.Time, error) {
	return r.fecha, r.err
}
func (r repoAperturaFalso) Abrir(_ context.Context, id string, v int, _ auditoria.Entrada) (Apertura, error) {
	return Apertura{ProcesoID: id, Version: v + 1}, r.err
}

type repoPostulanteFalso struct{ err error }

func (r repoPostulanteFalso) MisProcesos(context.Context, string) ([]ProcesoParaRevision, error) {
	return nil, nil
}
func (r repoPostulanteFalso) Perfil(context.Context, string, string) (Perfil, error) {
	return Perfil{Nombre: "Ana"}, r.err
}
func (r repoPostulanteFalso) Borrador(context.Context, string, string) (Borrador, error) {
	return Borrador{ID: "e1"}, r.err
}
func (r repoPostulanteFalso) Guardar(context.Context, string, string, Datos, int, string) (Borrador, error) {
	return Borrador{ID: "e1", Version: 1}, r.err
}

func TestAperturasYPostulantesCasosDeUso(t *testing.T) {
	ctx := context.Background()
	pub := "ok"
	huellasOK := []integridad.Resultado{
		{Elemento: proceso.ElementoConfiguracion, Coincide: true, Publicada: &pub},
		{Elemento: proceso.ElementoOferta, Coincide: true, Publicada: &pub},
		{Elemento: proceso.ElementoPadron, Coincide: true, Publicada: &pub},
	}
	a := Aperturas{
		Procesos:    procFalso{p: &proceso.Proceso{Version: 2, Estado: proceso.ListoParaConvocar}},
		Verificador: verifFalso{res: huellasOK},
		Repo:        repoAperturaFalso{},
	}
	if _, err := a.FechaApertura(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
	if ap, err := a.Abrir(ctx, "p1", 2, auditoria.Entrada{}); err != nil || ap.Version != 3 {
		t.Fatalf("abrir válido falló: %+v %v", ap, err)
	}
	if _, err := a.Abrir(ctx, "p1", 1, auditoria.Entrada{}); err == nil {
		t.Fatal("debió rechazar versión obsoleta")
	}
	a.Procesos = procFalso{p: &proceso.Proceso{Version: 2, Estado: proceso.EnPreparacion}}
	if _, err := a.Abrir(ctx, "p1", 2, auditoria.Entrada{}); err == nil {
		t.Fatal("debió rechazar estado no listo")
	}
	a.Procesos = procFalso{err: errors.New("boom")}
	if _, err := a.FechaApertura(ctx, "p1"); err == nil {
		t.Fatal("debió propagar error en FechaApertura")
	}
	if _, err := a.Abrir(ctx, "p1", 2, auditoria.Entrada{}); err == nil {
		t.Fatal("debió propagar error en Abrir")
	}
	a.Procesos = procFalso{p: &proceso.Proceso{Version: 2, Estado: proceso.ListoParaConvocar}}
	a.Verificador = verifFalso{err: errors.New("verif")}
	if _, err := a.Abrir(ctx, "p1", 2, auditoria.Entrada{}); err == nil {
		t.Fatal("debió propagar error del verificador")
	}
	inc := "inc-1"
	a.Verificador = verifFalso{res: huellasOK, inc: &inc}
	if _, err := a.Abrir(ctx, "p1", 2, auditoria.Entrada{}); err == nil {
		t.Fatal("debió rechazar con incidente")
	}

	uuid := "6f1c1b7e-0000-4000-8000-000000000001"
	post := Postulantes{Repo: repoPostulanteFalso{}}
	if _, err := post.Perfil(ctx, "malo", "u"); err == nil {
		t.Fatal("debió rechazar UUID inválido en Perfil")
	}
	if p, err := post.Perfil(ctx, uuid, "u"); err != nil || p.MaxBytesPPP != MaximoPDFDemo {
		t.Fatalf("Perfil válido falló: %+v %v", p, err)
	}
	if _, err := (Postulantes{Repo: repoPostulanteFalso{err: errors.New("err")}}).Perfil(ctx, uuid, "u"); err == nil {
		t.Fatal("debió propagar error de Perfil")
	}
	if _, err := post.Borrador(ctx, "malo", "u"); err == nil {
		t.Fatal("debió rechazar UUID inválido en Borrador")
	}
	if _, err := post.Borrador(ctx, uuid, "u"); err != nil {
		t.Fatal(err)
	}
	if _, err := post.Guardar(ctx, "malo", "u", Datos{Profesion: "MED", Paso: 1}, 0, "k"); err == nil {
		t.Fatal("debió rechazar UUID inválido en Guardar")
	}
	if _, err := post.Guardar(ctx, uuid, "u", Datos{Profesion: "", Paso: 1}, 0, "k"); err == nil {
		t.Fatal("debió rechazar profesión vacía")
	}
	if _, err := post.Guardar(ctx, uuid, "u", Datos{Profesion: "MED", Paso: 1, Correo: "invalido"}, 0, "k"); err == nil {
		t.Fatal("debió rechazar correo inválido")
	}
	if _, err := post.Guardar(ctx, uuid, "u", Datos{Profesion: "MED", Paso: 1, Celular: "123"}, 0, "k"); err == nil {
		t.Fatal("debió rechazar celular inválido")
	}
	if _, err := post.Guardar(ctx, uuid, "u", Datos{Profesion: "MED", Paso: 1}, 0, " "); err == nil {
		t.Fatal("debió rechazar clave vacía")
	}
	if _, err := post.Guardar(ctx, uuid, "u", Datos{Profesion: "MED", Paso: 2, Correo: "a@b.pe", Celular: "987654321"}, 0, "k1"); err != nil {
		t.Fatalf("Guardar válido falló: %v", err)
	}
}
