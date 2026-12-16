// Comando demo-correccion crea, solo en desarrollo, un proceso sintético para ver la corrección por
// resolución (historia 7): el proceso 2025-II con oferta y padrón aprobados y marcado listo para
// convocar; una resolución cuya reapertura se rechazó y otra cuya reapertura se confirmó, de modo
// que el proceso queda en corrección. Usa los mismos servicios que la API, con usuarios de prueba
// (admin1, admin2, aprobador1, aprobador2). Todos los datos son sintéticos.
//
// Uso, desde backend/ y con el mismo entorno que la API: go run ./cmd/demo-correccion [anio periodo]
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"serums/backend/internal/acceso"
	"serums/backend/internal/auditoria"
	"serums/backend/internal/carga"
	"serums/backend/internal/correccion"
	correccionpg "serums/backend/internal/correccion/postgres"
	ofertacu "serums/backend/internal/oferta/casosdeuso"
	ofertapg "serums/backend/internal/oferta/postgres"
	padroncu "serums/backend/internal/padron/casosdeuso"
	padronpg "serums/backend/internal/padron/postgres"
	"serums/backend/internal/plataforma"
	"serums/backend/internal/proceso"
	procesopg "serums/backend/internal/proceso/postgres"
)

// padronMinimo es un padrón sintético de dos postulantes (el mismo de las pruebas).
const padronMinimo = "proceso,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion,nota,nacio_en_extranjero\n" +
	"PROCESO,DNI,90000001,QUISPE,HUAMAN,ANA,MEDICINA,14.2500,NO\n" +
	"PROCESO,CE,X12345678,PEREZ,,JUAN,ENFERMERIA,12.7000,SI\n"

// pdf es un PDF mínimo válido para el documento de cada resolución.
var pdf = []byte("%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n")

func main() {
	if err := ejecutar(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func entrada(usuario, rol string) auditoria.Entrada {
	return auditoria.Entrada{Usuario: usuario, Rol: rol, IP: "127.0.0.1"}
}

func ejecutar() error {
	anio, periodo := 2025, "II"
	if len(os.Args) == 3 {
		n, err := strconv.Atoi(os.Args[1])
		if err != nil {
			return fmt.Errorf("año inválido: %w", err)
		}
		anio, periodo = n, os.Args[2]
	}
	nombre := fmt.Sprintf("%d-%s", anio, periodo)

	cfg, err := plataforma.LeerConfig()
	if err != nil {
		return err
	}
	cif, err := plataforma.NuevoCifrador(cfg.CifradoClaveDatos, cfg.CifradoClaveID)
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := plataforma.NuevoPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	procesos := procesopg.NuevoServicio(pool, cif)
	version := func(id string) (int, error) {
		p, err := procesopg.Obtener(ctx, pool, id)
		if err != nil {
			return 0, err
		}
		return p.Version, nil
	}
	admin1, admin2 := entrada("admin1", acceso.RolAdministrador), entrada("admin2", acceso.RolAdministrador)
	aprob1, aprob2 := entrada("aprobador1", acceso.RolAprobador), entrada("aprobador2", acceso.RolAprobador)

	// 1. Proceso configurado.
	p, err := procesos.Crear(ctx, anio, periodo, admin1)
	if err != nil {
		return fmt.Errorf("crear el proceso %s (¿ya existe?): %w", nombre, err)
	}
	id := p.ID
	fmt.Println("proceso", nombre, id)
	e := admin1
	e.Accion = proceso.AccionGuardarConfiguracion
	if _, err := procesos.GuardarConfiguracion(ctx, id, proceso.ConfiguracionDeEjemplo(), 0, e); err != nil {
		return fmt.Errorf("configurar: %w", err)
	}

	// 2. Oferta cargada por admin1 y aprobada por aprobador1.
	base, err := os.ReadFile("testdata/oferta_tildes.csv")
	if err != nil {
		return fmt.Errorf("leer la oferta de ejemplo (ejecute desde backend/): %w", err)
	}
	oferta := []byte(strings.ReplaceAll(string(base), "2026-II", nombre))
	v, err := version(id)
	if err != nil {
		return err
	}
	ofertas := ofertapg.NuevoServicio(pool, cif, nil)
	ro, err := ofertas.Cargar(ctx, ofertacu.Entrada{ProcesoID: id, VersionVista: v, NombreArchivo: "oferta-" + nombre + ".csv",
		Contenido: oferta, Tamano: int64(len(oferta)), Auditoria: admin1})
	if err != nil || !ro.Aceptada() {
		return errors.Join(err, errors.New("cargar la oferta"))
	}
	if _, err := ofertas.Aprobar(ctx, id, *ro.VersionID, "RD 001-"+nombre+"-DIGEP", aprob1); err != nil {
		return fmt.Errorf("aprobar la oferta: %w", err)
	}

	// 3. Padrón cargado dos veces (admin1 y admin2) y aprobado por aprobador1.
	padron := []byte(strings.ReplaceAll(padronMinimo, "PROCESO", nombre))
	padrones := padronpg.NuevoServicio(pool, cif, nil)
	var versionPadron string
	for _, a := range []auditoria.Entrada{admin1, admin2} {
		v, err := version(id)
		if err != nil {
			return err
		}
		rp, err := padrones.Cargar(ctx, padroncu.Entrada{ProcesoID: id, VersionVista: v, NombreArchivo: "padron-" + nombre + ".csv",
			Contenido: padron, Tamano: int64(len(padron)), Auditoria: a,
			Quien: carga.Quien{Usuario: a.Usuario, Roles: []string{a.Rol}}})
		if err != nil || !rp.Aceptada() {
			return errors.Join(err, fmt.Errorf("cargar el padrón (%s)", a.Usuario))
		}
		versionPadron = rp.PadronVersion.(*padroncu.VersionJSON).ID
	}
	if _, err := padrones.Aprobar(ctx, id, versionPadron, aprob1,
		carga.Quien{Usuario: aprob1.Usuario, Roles: []string{aprob1.Rol}}); err != nil {
		return fmt.Errorf("aprobar el padrón: %w", err)
	}

	// 4. Listo para convocar: se congelan las huellas.
	if v, err = version(id); err != nil {
		return err
	}
	e = admin1
	e.Accion, e.ElementoTipo, e.ElementoID = proceso.AccionMarcarListo, "proceso", id
	if _, _, err := procesos.MarcarListo(ctx, id, v, e); err != nil {
		return fmt.Errorf("marcar listo: %w", err)
	}

	// 5. Corrección: una reapertura rechazada y otra confirmada.
	correcciones := correccionpg.NuevoServicio(pool, cif, nil)
	alcance := []proceso.Cambio{{Elemento: proceso.ElementoPadron, Clave: "90000001|MEDICINA", Accion: proceso.AccionModificar}}
	doc := func(n string) *correccion.Documento {
		return &correccion.Documento{Nombre: n, Contenido: pdf, Tamano: int64(len(pdf))}
	}
	r1, err := correcciones.Registrar(ctx, id, correccion.EntradaResolucion{Numero: "RD 049-" + nombre + "-DIGEP", Fecha: fmt.Sprintf("%d-12-01", anio),
		Tipo: "RECTIFICACION", Motivo: "Rectificación de la nota de una postulante (ejemplo sintético)", Alcance: alcance},
		doc("resolucion-049.pdf"), admin1)
	if err != nil {
		return fmt.Errorf("registrar la primera resolución: %w", err)
	}
	x1, err := correcciones.Solicitar(ctx, id, r1.ID, admin1)
	if err != nil {
		return fmt.Errorf("solicitar la primera reapertura: %w", err)
	}
	if _, err := correcciones.Rechazar(ctx, x1.ID, "El documento no indica la nota correcta (ejemplo sintético)", aprob2); err != nil {
		return fmt.Errorf("rechazar la primera reapertura: %w", err)
	}

	r2, err := correcciones.Registrar(ctx, id, correccion.EntradaResolucion{Numero: "RD 050-" + nombre + "-DIGEP", Fecha: fmt.Sprintf("%d-12-05", anio),
		Tipo: "RECTIFICACION", Motivo: "Rectificación de la nota de QUISPE HUAMAN, Ana: 14,25 → 15,00 (ejemplo sintético)", Alcance: alcance},
		doc("resolucion-050.pdf"), admin1)
	if err != nil {
		return fmt.Errorf("registrar la segunda resolución: %w", err)
	}
	x2, err := correcciones.Solicitar(ctx, id, r2.ID, admin1)
	if err != nil {
		return fmt.Errorf("solicitar la segunda reapertura: %w", err)
	}
	if v, err = version(id); err != nil {
		return err
	}
	if _, err := correcciones.Confirmar(ctx, x2.ID, v, aprob1); err != nil {
		return fmt.Errorf("confirmar la segunda reapertura: %w", err)
	}
	fmt.Println("listo: el proceso", nombre, "quedó en corrección con la resolución", r2.Numero)
	return nil
}
