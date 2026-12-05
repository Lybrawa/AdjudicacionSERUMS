package oferta

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// AccionCargar es la acción de auditoría de una carga de oferta.
const AccionCargar = "OFERTA_CARGAR"

// GanchoAntesDeInsertar, si no es nil, se llama dentro de la transacción principal justo antes de
// insertar. Solo lo usan las pruebas para simular un corte a mitad de la carga (T068).
var GanchoAntesDeInsertar func()

// Entrada es una carga de oferta recibida.
type Entrada struct {
	ProcesoID     string
	VersionVista  int // versión del proceso que el usuario estaba viendo (If-Match, R-09)
	NombreArchivo string
	Contenido     []byte // nil si el archivo superó los 20 MB
	Tamano        int64
	Auditoria     auditoria.Entrada // usuario, rol e IP de quien carga
	// Institucion es la institución ofertante que carga sus propias plazas (historia 6); vacía para
	// la oferta nacional del Administrador funcional.
	Institucion string
}

// ambito es el de la versión que crea la carga: NACIONAL o la institución que carga.
func (in Entrada) ambito() string {
	if in.Institucion != "" {
		return in.Institucion
	}
	return AmbitoNacional
}

// Resultado es el esquema ResultadoCarga del contrato (común con el padrón).
type Resultado = carga.Resultado

// Cargador registra cargas de oferta.
type Cargador struct {
	Pool     *pgxpool.Pool
	Cifrador *plataforma.Cifrador
	// Antivirus analiza cada archivo antes de procesarlo (FR-083); nil: queda pendiente.
	Antivirus antivirus.Escaner
}

func (c Cargador) nuevaCarga(in Entrada) *carga.Carga {
	return &carga.Carga{ProcesoID: in.ProcesoID, Tipo: "OFERTA", InstitucionID: in.Institucion, NombreArchivo: in.NombreArchivo,
		TamanoBytes: in.Tamano, Contenido: in.Contenido, SubidoPor: in.Auditoria.Usuario}
}

func (c Cargador) entrada(in Entrada, resultado string, detalle map[string]any) auditoria.Entrada {
	e := in.Auditoria
	e.Accion, e.ElementoTipo, e.ElementoID, e.Resultado, e.Detalle = AccionCargar, "proceso", in.ProcesoID, resultado, detalle
	return e
}

// registrarRechazada guarda el intento como RECHAZADA en su propia transacción (RN-029). La
// auditoría del rechazo la hace quien responde (httpapi.ResponderRechazo).
func (c Cargador) registrarRechazada(ctx context.Context, in Entrada, r *proceso.Rechazo) error {
	k := c.nuevaCarga(in)
	k.Estado, k.MotivoEstado = carga.EstadoRechazada, r.Codigo+": "+r.Detalle
	return plataforma.EnTransaccion(ctx, c.Pool, func(tx pgx.Tx) error {
		return carga.RegistrarCarga(ctx, tx, c.Cifrador, k, nil)
	})
}

// controlPrevio bloquea el proceso, compara la versión vista y exige que la oferta pueda cambiar
// (R-18 paso 1). Devuelve el proceso.
func controlPrevio(ctx context.Context, tx pgx.Tx, in Entrada) (*proceso.Proceso, error) {
	p, err := proceso.BloquearProceso(ctx, tx, in.ProcesoID, 0)
	if err != nil {
		return nil, err
	}
	if in.VersionVista != p.Version {
		return nil, proceso.NuevoRechazo(http.StatusConflict, "VERSION_DESACTUALIZADA",
			fmt.Sprintf("El proceso cambió (versión %d); vuelva a cargar los datos", p.Version))
	}
	if err := proceso.ExigirModificable(ctx, tx, p, proceso.ElementoOferta); err != nil {
		return nil, err
	}
	return p, nil
}

// Cargar sigue el orden de R-18: control previo, lectura y validación fuera de toda transacción,
// registro de la carga con errores o, sin errores, transacción principal que repite el control,
// registra la carga, crea la versión BORRADOR con sus plazas y reemplaza la anterior.
func (c Cargador) Cargar(ctx context.Context, in Entrada) (*Resultado, error) {
	rechazar := func(err error) (*Resultado, error) {
		if r, ok := proceso.ComoRechazo(err); ok && r.Status != http.StatusNotFound {
			if errReg := c.registrarRechazada(ctx, in, r); errReg != nil {
				return nil, errReg
			}
		}
		return nil, err
	}

	// 1. Control previo en una transacción corta.
	var p *proceso.Proceso
	err := plataforma.EnTransaccion(ctx, c.Pool, func(tx pgx.Tx) error {
		var err error
		p, err = controlPrevio(ctx, tx, in)
		return err
	})
	if err != nil {
		return rechazar(err)
	}
	admitidas, err := proceso.ProfesionesAdmitidas(ctx, c.Pool, in.ProcesoID)
	if err != nil {
		return nil, err
	}
	if len(admitidas) == 0 {
		return rechazar(proceso.NuevoRechazo(http.StatusConflict, "CONFIGURACION_INCOMPLETA",
			"Registre las profesiones admitidas en la configuración antes de cargar la oferta"))
	}
	if in.Contenido == nil {
		e := carga.ErrorTamano()
		r := proceso.NuevoRechazo(http.StatusRequestEntityTooLarge, e.Codigo, e.Motivo)
		return rechazar(r)
	}

	// 2. Lectura segura y validación, fuera de toda transacción.
	k := c.nuevaCarga(in)
	k.SHA256Archivo = carga.SHA256(in.Contenido)
	// FR-083: antivirus antes de procesar; infectado se rechaza completo.
	var tabla *carga.Tabla
	var errArchivo *carga.ErrorArchivo
	k.AnalisisAntivirus, errArchivo = carga.AnalizarAntivirus(ctx, c.Antivirus, in.Contenido)
	if errArchivo == nil {
		tabla, errArchivo = carga.Leer(in.NombreArchivo, in.Contenido, Columnas)
	}
	var errs []carga.ErrorFila
	var plazas []Plaza
	if errArchivo != nil {
		k.Estado, k.MotivoEstado = carga.EstadoRechazada, errArchivo.Codigo+": "+errArchivo.Motivo
		errs = []carga.ErrorFila{{Codigo: errArchivo.Codigo, Motivo: errArchivo.Motivo}}
	} else {
		k.FilasTotales = len(tabla.Filas)
		k.Formato = tabla.Formato
		cat, err := CargarCatalogo(ctx, c.Pool, in.ProcesoID)
		if err != nil {
			return nil, err
		}
		plazas, errs = Validar(cat, p.Nombre(), tabla.Filas)
		if in.Institucion != "" {
			errs = unirErrores(errs, ValidarInstitucion(cat, tabla.Filas, in.Institucion))
		}
		if len(errs) > 0 {
			k.Estado, k.MotivoEstado = carga.EstadoConErrores, fmt.Sprintf("%d errores de validación", len(errs))
		}
	}

	// 3. Con errores: se registra la carga y su auditoría; no se incorpora nada (RN-014).
	if len(errs) > 0 {
		err := plataforma.EnTransaccion(ctx, c.Pool, func(tx pgx.Tx) error {
			if err := carga.RegistrarCarga(ctx, tx, c.Cifrador, k, errs); err != nil {
				return err
			}
			return auditoria.Registrar(ctx, tx, c.entrada(in, auditoria.Rechazado, map[string]any{
				"codigo": k.Estado, "carga_id": k.ID, "errores": len(errs), "sha256": k.SHA256Archivo}))
		})
		if err != nil {
			return nil, err
		}
		return carga.ResultadoConErrores(k, errs), nil
	}

	// 4. Sin errores: transacción principal.
	var v *Version
	err = plataforma.EnTransaccion(ctx, c.Pool, func(tx pgx.Tx) error {
		p, err := controlPrevio(ctx, tx, in)
		if err != nil {
			return err
		}
		if GanchoAntesDeInsertar != nil {
			GanchoAntesDeInsertar()
		}
		var reapertura *string
		if p.Estado == proceso.EnCorreccion {
			if reapertura, err = proceso.ReaperturaActiva(ctx, tx, in.ProcesoID); err != nil {
				return err
			}
			if reapertura != nil {
				k.ReaperturaID = *reapertura
			}
		}
		k.Estado = carga.EstadoAceptada
		if err := carga.RegistrarCarga(ctx, tx, c.Cifrador, k, nil); err != nil {
			return err
		}
		origen := "NORMAL"
		if p.Estado == proceso.EnCorreccion {
			origen = "CORRECCION"
		}
		if v, err = insertarVersion(ctx, tx, in.ProcesoID, in.ambito(), origen, k.ID, in.Auditoria.Usuario, reapertura, plazas); err != nil {
			return err
		}
		if err := proceso.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, c.entrada(in, auditoria.Permitido, map[string]any{
			"carga_id": k.ID, "version": v.Numero, "ambito": v.Ambito, "filas": k.FilasTotales, "sha256": k.SHA256Archivo}))
	})
	if err != nil {
		return rechazar(err)
	}
	return &Resultado{CargaID: k.ID, Estado: k.Estado, FilasTotales: k.FilasTotales, SHA256: k.SHA256Archivo,
		VersionID: &v.ID, Totales: &v.Totales, Errores: []carga.ErrorJSON{}}, nil
}
