// Package composicion es la raíz de composición (ADR 0001): une cada caso de uso con su adaptador
// PostgreSQL y entrega a httpapi solo los casos de uso. Es el único paquete, junto con cmd/, que
// conoce a la vez la base de datos y la API.
package composicion

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	accesopg "serums/backend/internal/acceso/postgres"
	accesoweb "serums/backend/internal/acceso/web"
	"serums/backend/internal/adjudicacion"
	adjcu "serums/backend/internal/adjudicacion/casosdeuso"
	adjpg "serums/backend/internal/adjudicacion/postgres"
	"serums/backend/internal/antivirus"
	auditoriacu "serums/backend/internal/auditoria/casosdeuso"
	auditoriapg "serums/backend/internal/auditoria/postgres"
	cargacu "serums/backend/internal/carga/casosdeuso"
	cargapg "serums/backend/internal/carga/postgres"
	correccionpg "serums/backend/internal/correccion/postgres"
	"serums/backend/internal/httpapi"
	httpapipg "serums/backend/internal/httpapi/postgres"
	inscripcioncu "serums/backend/internal/inscripcion/casosdeuso"
	inscripcionpg "serums/backend/internal/inscripcion/postgres"
	integridadcu "serums/backend/internal/integridad/casosdeuso"
	integridadpg "serums/backend/internal/integridad/postgres"
	meritocu "serums/backend/internal/merito/casosdeuso"
	meritopg "serums/backend/internal/merito/postgres"
	ofertapg "serums/backend/internal/oferta/postgres"
	padronpg "serums/backend/internal/padron/postgres"
	"serums/backend/internal/plataforma"
	procesopg "serums/backend/internal/proceso/postgres"
	"serums/backend/internal/publicacion"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
	publicacionpg "serums/backend/internal/publicacion/postgres"
)

// Dependencias son la base, las claves y los servicios externos con que se arma la API.
type Dependencias struct {
	Pool     *pgxpool.Pool
	Cifrador *plataforma.Cifrador
	Config   httpapi.ConfigServidor
	// BFF es opcional: sin él, /auth/login y /auth/callback no se registran (pruebas).
	BFF *accesoweb.BFF
	// Extensiones registran rutas adicionales.
	Extensiones           []func(*httpapi.Servidor)
	DocumentosInscripcion *inscripcioncu.Documentos
	// Firmante firma las filas públicas; nil: los cierres no se publican.
	Firmante *publicacion.Firmante
	// Publico es la copia pública contra la que se verifica; nil: solo contra lo guardado.
	Publico publicacioncu.Destino
	// Adjudicaciones la implementa la funcionalidad 005; nil: integridadcu.SinAdjudicaciones.
	Adjudicaciones integridadcu.Adjudicaciones
	// Antivirus analiza cada archivo subido (FR-083); nil: los archivos quedan pendientes de análisis.
	Antivirus antivirus.Escaner
	// Cargas son los casos de uso del registro de archivos; nil: se arman con Pool, Cifrador y Antivirus.
	Cargas *cargacu.Servicio
	// Sesiones es el almacén de sesiones; nil: se arma con Pool y Cifrador.
	Sesiones *accesopg.Almacen
	// HubSSE difunde eventos SSE de la sala de adjudicación (005); nil: se crea uno local.
	HubSSE *adjudicacion.HubSSE
}

// NuevoServicioCargas une los casos de uso de las cargas con su adaptador PostgreSQL.
func NuevoServicioCargas(pool *pgxpool.Pool, cif *plataforma.Cifrador, esc antivirus.Escaner) *cargacu.Servicio {
	return &cargacu.Servicio{UT: cargapg.UnidadDeTrabajo{Pool: pool}, Cifrador: cif, Escaner: esc}
}

// NuevosServicios arma los casos de uso de la API sobre PostgreSQL.
func NuevosServicios(d Dependencias) httpapi.Servicios {
	if d.Cargas == nil {
		d.Cargas = NuevoServicioCargas(d.Pool, d.Cifrador, d.Antivirus)
	}
	if d.Sesiones == nil {
		d.Sesiones = accesopg.NuevoAlmacen(d.Pool, d.Cifrador)
	}
	return httpapi.Servicios{
		Procesos:      procesopg.NuevoServicio(d.Pool, d.Cifrador),
		Oferta:        ofertapg.NuevoServicio(d.Pool, d.Cifrador, d.Antivirus),
		Padron:        padronpg.NuevoServicio(d.Pool, d.Cifrador, d.Antivirus),
		Correccion:    correccionpg.NuevoServicio(d.Pool, d.Cifrador, d.Antivirus),
		Cargas:        d.Cargas,
		Integridad:    integridadpg.NuevoServicio(d.Pool, d.Cifrador, d.Firmante, d.Publico, d.Adjudicaciones),
		Publicaciones: &publicacioncu.Consultas{Registro: publicacionpg.Registro{Pool: d.Pool}},
		Auditoria:     &auditoriacu.Servicio{Repo: auditoriapg.Repositorio{DB: d.Pool}},
		Sesiones:      d.Sesiones,
		Rechazos:      auditoriapg.NuevoRegistrador(d.Pool),
		Idempotencia:  httpapipg.Idempotencia{Pool: d.Pool},
	}
}

// NuevoServidor arma la API completa. Conecta además la publicación con el cierre: cada cierre
// encola su fila pública en la misma transacción (T122).
func NuevoServidor(d Dependencias) (http.Handler, error) {
	publicacionpg.Activar(d.Firmante)
	extensiones := append([]func(*httpapi.Servidor){}, d.Extensiones...)
	if d.BFF != nil {
		extensiones = append(extensiones, func(s *httpapi.Servidor) {
			httpapi.RegistrarAperturaInscripcion(s, inscripcioncu.Aperturas{Procesos: s.Dep.Servicios.Procesos, Verificador: s.Integridad, Repo: inscripcionpg.Aperturas{Pool: d.Pool}})
			httpapi.RegistrarPostulantes(s, inscripcioncu.Postulantes{Repo: inscripcionpg.Postulantes{Pool: d.Pool, Cifrador: d.Cifrador}})
			httpapi.RegistrarRevisionInscripcion(s, inscripcioncu.Revisores{Repo: inscripcionpg.Revisores{Pool: d.Pool}})
			httpapi.RegistrarMerito(s, meritocu.Servicio{Almacen: meritopg.Almacen{Pool: d.Pool}})
			hubSSE := d.HubSSE
			if hubSSE == nil {
				hubSSE = adjudicacion.NuevoHubSSE()
			}
			httpapi.RegistrarAdjudicacion(s, adjcu.Servicio{Almacen: adjpg.Almacen{Pool: d.Pool, Hub: hubSSE}, Hub: hubSSE})
			if d.DocumentosInscripcion != nil {
				httpapi.RegistrarDocumentosInscripcion(s, *d.DocumentosInscripcion)
			}
		})
	}
	return httpapi.NuevoServidor(httpapi.Dependencias{Config: d.Config, BFF: d.BFF, Extensiones: extensiones,
		Servicios: NuevosServicios(d)})
}

// SegundoPlano prepara las tareas periódicas de limpieza: sesiones vencidas e idempotencia.
func SegundoPlano(pool *pgxpool.Pool, sesiones *accesopg.Almacen) *httpapi.SegundoPlano {
	return &httpapi.SegundoPlano{Tareas: []httpapi.Tarea{
		{Nombre: "purgar-sesiones", Cada: 10 * time.Minute, Ejecutar: sesiones.Purgar},
		{Nombre: "repartir-revision-inscripcion", Cada: 15 * time.Second, Ejecutar: inscripcionpg.Reparto{Pool: pool}.AtenderPendientes},
		{Nombre: "purgar-idempotencia", Cada: time.Hour, Ejecutar: httpapipg.Idempotencia{Pool: pool}.Purgar},
	}}
}
