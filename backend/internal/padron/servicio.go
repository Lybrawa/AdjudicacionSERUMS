package padron

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"serums/backend/internal/antivirus"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
)

// Acciones de auditoría del padrón.
const (
	AccionCargar   = "PADRON_CARGAR"
	AccionAprobar  = "PADRON_APROBAR"
	AccionRechazar = "PADRON_RECHAZAR"
)

// Entrada es una copia del padrón recibida.
type Entrada struct {
	ProcesoID       string
	VersionVista    int // versión del proceso (If-Match, R-09)
	NombreArchivo   string
	Contenido       []byte // nil si superó los 20 MB
	Tamano          int64
	SHA256Declarado string // opcional (FR-022)
	Auditoria       auditoria.Entrada
	Quien           carga.Quien
}

// Servicio registra cargas y decisiones del padrón.
type Servicio struct {
	Pool     *pgxpool.Pool
	Cifrador *plataforma.Cifrador
	// Antivirus analiza cada archivo antes de procesarlo (FR-083); nil: queda pendiente.
	Antivirus antivirus.Escaner
}

func (s Servicio) nuevaCarga(in Entrada) *carga.Carga {
	return &carga.Carga{ProcesoID: in.ProcesoID, Tipo: "PADRON", NombreArchivo: in.NombreArchivo, TamanoBytes: in.Tamano,
		Contenido: in.Contenido, SubidoPor: in.Auditoria.Usuario, SHA256Declarado: strings.ToLower(in.SHA256Declarado)}
}

func entradaAuditoria(base auditoria.Entrada, accion, resultado string, detalle map[string]any) auditoria.Entrada {
	e := base
	e.Accion, e.Resultado, e.Detalle = accion, resultado, detalle
	return e
}

// controlPrevio bloquea el proceso, compara la versión vista, exige que el padrón pueda cambiar y
// aplica la doble carga: nada mientras hay una versión pendiente de aprobación (RN-053) y la
// segunda carga de otra persona (RN-025). Devuelve el proceso y la versión en curso, si la hay.
func controlPrevio(ctx context.Context, tx pgx.Tx, in Entrada) (*proceso.Proceso, *Version, error) {
	p, err := proceso.BloquearProceso(ctx, tx, in.ProcesoID, 0)
	if err != nil {
		return nil, nil, err
	}
	if in.VersionVista != p.Version {
		return nil, nil, proceso.NuevoRechazo(http.StatusConflict, "VERSION_DESACTUALIZADA",
			fmt.Sprintf("El proceso cambió (versión %d); vuelva a cargar los datos", p.Version))
	}
	if err := proceso.ExigirModificable(ctx, tx, p, proceso.ElementoPadron); err != nil {
		return nil, nil, err
	}
	v, autorA, err := enCurso(ctx, tx, in.ProcesoID)
	if err != nil {
		return nil, nil, err
	}
	if v != nil && v.Estado == PendienteAprobacion {
		return nil, nil, proceso.NuevoRechazo(http.StatusConflict, "PADRON_EN_REVISION",
			"El padrón espera la decisión del Aprobador; no se aceptan cargas nuevas hasta entonces")
	}
	if v != nil && autorA == in.Auditoria.Usuario {
		return nil, nil, proceso.NuevoRechazo(http.StatusConflict, "MISMA_PERSONA_DOBLE_CARGA",
			"La segunda carga del padrón debe hacerla otro Administrador funcional")
	}
	return p, v, nil
}

// Cargar sigue el orden de R-18 (como la oferta) y la doble carga de R-17.
func (s Servicio) Cargar(ctx context.Context, in Entrada) (*carga.Resultado, error) {
	in.Auditoria.ElementoTipo, in.Auditoria.ElementoID = "proceso", in.ProcesoID
	rechazar := func(err error) (*carga.Resultado, error) {
		if r, ok := proceso.ComoRechazo(err); ok && r.Status != http.StatusNotFound {
			k := s.nuevaCarga(in)
			k.Estado, k.MotivoEstado = carga.EstadoRechazada, r.Codigo+": "+r.Detalle
			if errReg := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
				return carga.RegistrarCarga(ctx, tx, s.Cifrador, k, nil)
			}); errReg != nil {
				return nil, errReg
			}
		}
		return nil, err
	}

	// 1. Control previo.
	var p *proceso.Proceso
	if err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		var err error
		p, _, err = controlPrevio(ctx, tx, in)
		return err
	}); err != nil {
		return rechazar(err)
	}
	admitidas, err := proceso.ProfesionesAdmitidas(ctx, s.Pool, in.ProcesoID)
	if err != nil {
		return nil, err
	}
	notaMin, notaMax, err := proceso.RangoNotas(ctx, s.Pool, in.ProcesoID)
	if err != nil {
		return nil, err
	}
	if len(admitidas) == 0 || notaMin == "" || notaMax == "" {
		return rechazar(proceso.NuevoRechazo(http.StatusConflict, "CONFIGURACION_INCOMPLETA",
			"Registre las profesiones admitidas y el rango de notas antes de cargar el padrón"))
	}
	if in.Contenido == nil {
		e := carga.ErrorTamano()
		return rechazar(proceso.NuevoRechazo(http.StatusRequestEntityTooLarge, e.Codigo, e.Motivo))
	}

	// 2. Huella declarada, lectura segura y validación, fuera de toda transacción.
	k := s.nuevaCarga(in)
	k.SHA256Archivo = carga.SHA256(in.Contenido)
	var errs []carga.ErrorFila
	var registros []Postulante
	estadoAnalisis, infectado := carga.AnalizarAntivirus(ctx, s.Antivirus, in.Contenido)
	k.AnalisisAntivirus = estadoAnalisis
	switch {
	case infectado != nil: // FR-083: antivirus antes de procesar
		k.Estado, k.MotivoEstado = carga.EstadoRechazada, infectado.Codigo+": "+infectado.Motivo
		errs = []carga.ErrorFila{{Codigo: infectado.Codigo, Motivo: infectado.Motivo}}
	case k.SHA256Declarado != "" && k.SHA256Declarado != k.SHA256Archivo:
		motivo := "El SHA-256 del archivo no coincide con el declarado: el archivo pudo alterarse"
		k.Estado, k.MotivoEstado = carga.EstadoRechazada, "HASH_NO_COINCIDE: "+motivo
		errs = []carga.ErrorFila{{Codigo: "HASH_NO_COINCIDE", Motivo: motivo}}
	default:
		tabla, errArchivo := carga.Leer(in.NombreArchivo, in.Contenido, Columnas)
		if errArchivo != nil {
			k.Estado, k.MotivoEstado = carga.EstadoRechazada, errArchivo.Codigo+": "+errArchivo.Motivo
			errs = []carga.ErrorFila{{Codigo: errArchivo.Codigo, Motivo: errArchivo.Motivo}}
			break
		}
		k.FilasTotales, k.Formato = len(tabla.Filas), tabla.Formato
		cat, err := catalogoDe(ctx, s.Pool, admitidas, notaMin, notaMax)
		if err != nil {
			return nil, err
		}
		registros, errs = Validar(cat, p.Nombre(), tabla.Filas)
		if len(errs) > 0 {
			k.Estado, k.MotivoEstado = carga.EstadoConErrores, fmt.Sprintf("%d errores de validación", len(errs))
		}
	}

	// 3. Con errores o rechazada por el contenido: se registra y no cuenta como carga (RN-053).
	if len(errs) > 0 {
		err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
			if err := carga.RegistrarCarga(ctx, tx, s.Cifrador, k, errs); err != nil {
				return err
			}
			return auditoria.Registrar(ctx, tx, entradaAuditoria(in.Auditoria, AccionCargar, auditoria.Rechazado,
				map[string]any{"codigo": errs[0].Codigo, "estado": k.Estado, "carga_id": k.ID, "errores": len(errs), "sha256": k.SHA256Archivo}))
		})
		if err != nil {
			return nil, err
		}
		return carga.ResultadoConErrores(k, errs), nil
	}

	// 4. Transacción principal: repite los controles, registra la carga y crea o completa la versión.
	var v *Version
	err = plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		p, curso, err := controlPrevio(ctx, tx, in)
		if err != nil {
			return err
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
		if err := carga.RegistrarCarga(ctx, tx, s.Cifrador, k, nil); err != nil {
			return err
		}
		if err := insertarPostulantes(ctx, tx, k.ID, registros); err != nil {
			return err
		}
		origen := "NORMAL"
		if p.Estado == proceso.EnCorreccion {
			origen = "CORRECCION"
		}
		if curso == nil {
			v, err = escanearVersion(tx.QueryRow(ctx, `INSERT INTO padron_version (proceso_id, numero, estado, origen, carga_a_id, reapertura_id)
				VALUES ($1, (SELECT coalesce(max(numero), 0) + 1 FROM padron_version WHERE proceso_id = $1), $2, $3, $4, $5)
				RETURNING `+columnasVersion, in.ProcesoID, EsperandoSegundaCarga, origen, k.ID, reapertura))
		} else {
			v, err = comparar(ctx, tx, curso, k.ID, registros)
		}
		if err != nil {
			return err
		}
		if err := proceso.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		if err := completar(ctx, tx, in.Quien, v); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, entradaAuditoria(in.Auditoria, AccionCargar, auditoria.Permitido, map[string]any{
			"carga_id": k.ID, "padron_version_id": v.ID, "estado_version": v.Estado, "filas": k.FilasTotales, "sha256": k.SHA256Archivo}))
	})
	if err != nil {
		return rechazar(err)
	}
	tot := TotalesDe(registros)
	return &carga.Resultado{CargaID: k.ID, Estado: k.Estado, FilasTotales: k.FilasTotales, SHA256: k.SHA256Archivo,
		VersionID: &v.ID, PadronVersion: v, Totales: tot, Errores: []carga.ErrorJSON{}}, nil
}

// comparar completa la versión con la carga B y compara ambas (R-17): si las huellas canónicas son
// iguales, coinciden; si no, guarda cada diferencia. La versión pasa a PENDIENTE_APROBACION.
func comparar(ctx context.Context, tx pgx.Tx, v *Version, cargaB string, b []Postulante) (*Version, error) {
	a, err := postulantesDe(ctx, tx, v.CargaAID)
	if err != nil {
		return nil, err
	}
	textoA, err := proceso.CanonicoPadron(Canonicos(a))
	if err != nil {
		return nil, err
	}
	textoB, err := proceso.CanonicoPadron(Canonicos(b))
	if err != nil {
		return nil, err
	}
	coinciden := proceso.Huella(textoA) == proceso.Huella(textoB)
	if !coinciden {
		if _, err := tx.Exec(ctx, sqlDiferencias, v.ID, v.CargaAID, cargaB); err != nil {
			return nil, err
		}
	}
	return escanearVersion(tx.QueryRow(ctx, `UPDATE padron_version SET carga_b_id = $2, coinciden = $3, estado = $4
		WHERE id = $1 RETURNING `+columnasVersion, v.ID, cargaB, coinciden, PendienteAprobacion))
}

// HuellasCargas devuelve la huella canónica de la carga A y de la B de una versión.
func HuellasCargas(ctx context.Context, q plataforma.Consultor, v *Version) (string, string, error) {
	huella := func(id string) (string, error) {
		ps, err := postulantesDe(ctx, q, id)
		if err != nil {
			return "", err
		}
		t, err := proceso.CanonicoPadron(Canonicos(ps))
		return proceso.Huella(t), err
	}
	a, err := huella(v.CargaAID)
	if err != nil || v.CargaBID == nil {
		return a, "", err
	}
	b, err := huella(*v.CargaBID)
	return a, b, err
}

// Aprobar aprueba un padrón pendiente cuyas cargas coinciden, por un Aprobador que no hizo ninguna
// de ellas (RN-027, RN-056). El aprobado anterior pasa a REEMPLAZADO.
func (s Servicio) Aprobar(ctx context.Context, procesoID, versionID string, e auditoria.Entrada, quien carga.Quien) (*Version, error) {
	var v *Version
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := proceso.BloquearProceso(ctx, tx, procesoID, 0)
		if err != nil {
			return err
		}
		if err := proceso.ExigirModificable(ctx, tx, p, proceso.ElementoPadron); err != nil {
			return err
		}
		if v, err = VersionDe(ctx, tx, procesoID, versionID, true); err != nil {
			return err
		}
		if v.Estado != PendienteAprobacion {
			return proceso.NuevoRechazo(http.StatusConflict, "VERSION_NO_PENDIENTE",
				"Solo se aprueba un padrón pendiente de aprobación; revise la versión vigente")
		}
		var autores int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM carga WHERE id IN ($1, $2) AND subido_por = $3`,
			v.CargaAID, v.CargaBID, e.Usuario).Scan(&autores); err != nil {
			return err
		}
		if autores > 0 {
			return proceso.NuevoRechazo(http.StatusForbidden, "AUTOR_NO_PUEDE_APROBAR",
				"Quien hizo una de las cargas del padrón no puede aprobarlo")
		}
		if v.Coinciden == nil || !*v.Coinciden {
			return proceso.NuevoRechazo(http.StatusConflict, "CARGAS_NO_COINCIDEN",
				"Las dos cargas del padrón no coinciden; revise la comparación y rechácelo")
		}
		if _, err := tx.Exec(ctx, `UPDATE padron_version SET estado = 'REEMPLAZADO'
			WHERE proceso_id = $1 AND estado = 'APROBADO'`, procesoID); err != nil {
			return err
		}
		if v, err = escanearVersion(tx.QueryRow(ctx, `UPDATE padron_version SET estado = 'APROBADO', decidido_por = $2,
			decidido_en = now() WHERE id = $1 RETURNING `+columnasVersion, versionID, e.Usuario)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE carga SET estado = 'APROBADA' WHERE id IN ($1, $2)`, v.CargaAID, v.CargaBID); err != nil {
			return err
		}
		if err := proceso.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		if err := completar(ctx, tx, quien, v); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, entradaAuditoria(e, AccionAprobar, auditoria.Permitido,
			map[string]any{"proceso_id": procesoID, "numero": v.Numero}))
	})
	return v, err
}

// Rechazar deja la versión y sus dos cargas no aprobadas, con el motivo (RN-028).
func (s Servicio) Rechazar(ctx context.Context, procesoID, versionID, motivo string, e auditoria.Entrada, quien carga.Quien) (*Version, error) {
	motivo = strings.TrimSpace(motivo)
	if len([]rune(motivo)) < 5 {
		return nil, proceso.NuevoRechazo(http.StatusUnprocessableEntity, "DATOS_INVALIDOS",
			"El motivo del rechazo es obligatorio (al menos 5 caracteres)")
	}
	var v *Version
	err := plataforma.EnTransaccion(ctx, s.Pool, func(tx pgx.Tx) error {
		p, err := proceso.BloquearProceso(ctx, tx, procesoID, 0)
		if err != nil {
			return err
		}
		if err := proceso.ExigirModificable(ctx, tx, p, proceso.ElementoPadron); err != nil {
			return err
		}
		if v, err = VersionDe(ctx, tx, procesoID, versionID, true); err != nil {
			return err
		}
		if v.Estado != PendienteAprobacion {
			return proceso.NuevoRechazo(http.StatusConflict, "VERSION_NO_PENDIENTE",
				"Solo se rechaza un padrón pendiente de aprobación")
		}
		if v, err = escanearVersion(tx.QueryRow(ctx, `UPDATE padron_version SET estado = 'NO_APROBADO', decidido_por = $2,
			decidido_en = now(), motivo_rechazo = $3 WHERE id = $1 RETURNING `+columnasVersion, versionID, e.Usuario, motivo)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE carga SET estado = 'NO_APROBADA', motivo_estado = $3
			WHERE id IN ($1, $2)`, v.CargaAID, v.CargaBID, "Padrón rechazado: "+motivo); err != nil {
			return err
		}
		if err := proceso.IncrementarVersion(ctx, tx, p); err != nil {
			return err
		}
		if err := completar(ctx, tx, quien, v); err != nil {
			return err
		}
		return auditoria.Registrar(ctx, tx, entradaAuditoria(e, AccionRechazar, auditoria.Permitido,
			map[string]any{"proceso_id": procesoID, "numero": v.Numero, "motivo": motivo}))
	})
	return v, err
}

// catalogoDe arma el catálogo de validación con las profesiones del sistema y las admitidas.
func catalogoDe(ctx context.Context, q plataforma.Consultor, admitidas []string, notaMin, notaMax string) (*Catalogo, error) {
	cat := NuevoCatalogo(notaMin, notaMax)
	filas, err := q.Query(ctx, `SELECT codigo, nombre FROM profesion`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	for filas.Next() {
		var c, n string
		if err := filas.Scan(&c, &n); err != nil {
			return nil, err
		}
		cat.AgregarProfesion(c, n)
	}
	cat.Admitir(admitidas...)
	return cat, filas.Err()
}
