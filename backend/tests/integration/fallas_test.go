package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"serums/backend/internal/composicion"
	integridadpg "serums/backend/internal/integridad/postgres"
	publicacioncu "serums/backend/internal/publicacion/casosdeuso"
	publicacionpg "serums/backend/internal/publicacion/postgres"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	accesopg "serums/backend/internal/acceso/postgres"
	"serums/backend/internal/antivirus"
	cargacu "serums/backend/internal/carga/casosdeuso"
	cargapg "serums/backend/internal/carga/postgres"
	correccionpg "serums/backend/internal/correccion/postgres"
	"serums/backend/internal/httpapi"
	"serums/backend/internal/proceso"
	"serums/backend/tests/testutil"
)

// apiConFallas es la API completa sobre un pool que puede hacer fallar una consulta concreta.
type apiConFallas struct {
	*api
	f    *testutil.Fallas
	pool *pgxpool.Pool
}

func nuevaAPIConFallas(t *testing.T) *apiConFallas {
	t.Helper()
	b := testutil.Postgres(t)
	pool, f := b.PoolConFallas(t)
	publico := &testutil.DestinoMemoria{}
	h, err := composicion.NuevoServidor(composicion.Dependencias{
		Pool: pool, Cifrador: testutil.Cifrador(t), Config: httpapi.ConfigPrueba(),
		Firmante: testutil.Firmante(t), Publico: publico, Antivirus: &antivirus.Simulado{},
	})
	if err != nil {
		t.Fatal(err)
	}
	return &apiConFallas{api: &api{t: t, base: b, h: h, publico: publico}, f: f, pool: pool}
}

// tablasSinFoto no forman parte de la foto: la auditoría registra también los intentos fallidos y
// la sesión renueva su último uso en cada petición.
var tablasSinFoto = map[string]bool{"auditoria": true, "sesion": true, "inicio_sesion": true, "goose_db_version": true}

// foto resume el contenido de todas las tablas de datos.
func (a *apiConFallas) foto() string {
	a.t.Helper()
	ctx := context.Background()
	filas, err := a.base.Duenio.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public' ORDER BY 1`)
	if err != nil {
		a.t.Fatal(err)
	}
	var tablas []string
	for filas.Next() {
		var n string
		_ = filas.Scan(&n)
		if !tablasSinFoto[n] {
			tablas = append(tablas, n)
		}
	}
	filas.Close()
	var b strings.Builder
	for _, n := range tablas {
		var h *string
		if err := a.base.Duenio.QueryRow(ctx, fmt.Sprintf(`SELECT md5(string_agg(t::text, '|' ORDER BY t::text)) FROM %q t`, n)).Scan(&h); err != nil {
			a.t.Fatal(err)
		}
		if h != nil {
			fmt.Fprintf(&b, "%s=%s ", n, *h)
		}
	}
	return b.String()
}

func distintas(antes, despues string) string {
	a := map[string]bool{}
	for _, x := range strings.Fields(antes) {
		a[x] = true
	}
	var out []string
	for _, x := range strings.Fields(despues) {
		if !a[x] {
			out = append(out, strings.SplitN(x, "=", 2)[0])
		}
	}
	return strings.Join(out, ", ")
}

// paso ejecuta hacer() haciendo fallar cada una de sus consultas, una por vez: cada falla debe
// responder 500 sin dejar nada a medias; al final se ejecuta sin fallas y debe responder esperado.
// Devuelve la última respuesta.
func (a *apiConFallas) paso(nombre string, esperado int, hacer func() (int, map[string]any, []byte)) map[string]any {
	a.t.Helper()
	antes := a.foto()
	var ultima map[string]any
	n := testutil.RecorrerFallas(a.t, a.f, func() error {
		code, m, cuerpo := hacer()
		ultima = m
		if a.f.Ocurrio() {
			if code != http.StatusInternalServerError {
				a.t.Logf("%s: con la falla respondió %d: %s", nombre, code, cuerpo)
				return nil // RecorrerFallas lo informa: la falla no se propagó
			}
			return fmt.Errorf("%d", code)
		}
		if code != esperado {
			a.t.Fatalf("%s sin fallas: esperaba %d, obtuve %d: %s", nombre, esperado, code, cuerpo)
		}
		return nil
	}, func() {
		if despues := a.foto(); despues != antes {
			a.t.Fatalf("%s: la falla de %q dejó cambios a medias en: %s", nombre, a.f.SQL(), distintas(antes, despues))
		}
	})
	a.t.Logf("%s: %d consultas, cada una probada con falla", nombre, n)
	return ultima
}

// T186: ante cualquier falla de PostgreSQL, cada operación de la funcionalidad responde 500, no
// deja cambios a medias y se puede repetir después (principio I de la constitución).
func TestFallasDeLaBaseEnLaPreparacion(t *testing.T) {
	a := nuevaAPIConFallas(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")

	p := a.paso("crear proceso", http.StatusCreated, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, "/procesos", map[string]any{"anio": 2026, "periodo": "II"}, admin)
	})
	id := p["id"].(string)
	for _, ruta := range []string{"/procesos", "/procesos/" + id, "/claves-regla", "/hitos-cronograma", "/procesos/" + id + "/preparacion"} {
		a.paso("GET "+ruta, http.StatusOK, func() (int, map[string]any, []byte) { return a.pedir(http.MethodGet, ruta, nil, auditor) })
	}
	a.paso("guardar configuración", http.StatusCreated, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPut, "/procesos/"+id+"/configuracion", proceso.ConfiguracionDeEjemplo(), admin, "If-Match", "0")
	})
	for _, ruta := range []string{"/procesos/" + id + "/configuracion", "/procesos/" + id + "/configuracion/versiones"} {
		a.paso("GET "+ruta, http.StatusOK, func() (int, map[string]any, []byte) { return a.pedir(http.MethodGet, ruta, nil, auditor) })
	}
}

// servicio ejecuta op (una tarea sin HTTP) haciendo fallar cada consulta, como paso.
func (a *apiConFallas) servicio(nombre string, op func() error) {
	a.t.Helper()
	antes := a.foto()
	n := testutil.RecorrerFallas(a.t, a.f, op, func() {
		if despues := a.foto(); despues != antes {
			a.t.Fatalf("%s: la falla de %q dejó cambios a medias en: %s", nombre, a.f.SQL(), distintas(antes, despues))
		}
	})
	a.t.Logf("%s: %d consultas, cada una probada con falla", nombre, n)
}

// publicarConFallas: el enviador absorbe las fallas y reintenta en la pasada siguiente (R-21). Se
// hace fallar cada consulta de una pasada y se exige que, al final, la copia pública tenga todas
// las filas del proceso, sin huecos.
func (a *apiConFallas) publicarConFallas(env *publicacioncu.Enviador, procesoID string) {
	a.t.Helper()
	ctx := context.Background()
	for n := 1; n < 200; n++ {
		a.base.EjecutarSQL(a.t, `DELETE FROM publicacion_envio`)
		a.f.Armar(n)
		_ = env.EnviarPendientes(ctx)
		ocurrio := a.f.Ocurrio()
		a.f.Armar(0)
		if !ocurrio {
			break
		}
		if err := env.EnviarPendientes(ctx); err != nil {
			a.t.Fatalf("la pasada siguiente a la falla %d: %v", n, err)
		}
	}
	b, err := a.publico.Leer(ctx, "procesos/2026-II.json")
	if err != nil {
		a.t.Fatal(err)
	}
	var filas []any
	_ = json.Unmarshal(b, &filas)
	if esperado := a.contar(`SELECT count(*) FROM publicacion WHERE proceso_id = $1`, procesoID); len(filas) != esperado {
		a.t.Fatalf("la copia pública tiene %d filas; la base, %d", len(filas), esperado)
	}
}

// lote prueba una tarea por lotes que avanza elemento por elemento: cada falla se informa como
// error y la pasada siguiente, sin fallas, deja en cero lo que cuenta pendientes.
func (a *apiConFallas) lote(nombre string, preparar func(), op func() error, pendientes string) {
	a.t.Helper()
	for n := 1; n < 500; n++ {
		preparar()
		a.f.Armar(n)
		err := op()
		ocurrio := a.f.Ocurrio()
		a.f.Armar(0)
		if ocurrio && err == nil {
			a.t.Fatalf("%s: la falla de %q no se informó", nombre, a.f.SQL())
		}
		if !ocurrio && err != nil {
			a.t.Fatalf("%s sin fallas: %v", nombre, err)
		}
		if ocurrio {
			if err := op(); err != nil {
				a.t.Fatalf("%s: la pasada siguiente a la falla %d: %v", nombre, n, err)
			}
		}
		if q := a.contar(pendientes); q != 0 {
			a.t.Fatalf("%s: quedaron %d pendientes tras la falla %d", nombre, q, n)
		}
		if !ocurrio {
			a.t.Logf("%s: %d consultas, cada una probada con falla", nombre, n-1)
			return
		}
	}
}

func (a *apiConFallas) version(id string) string {
	_, p, _ := a.pedir(http.MethodGet, "/procesos/"+id, nil, testutil.Sesion(a.t, a.base.API, "auditor1"))
	return strconv.Itoa(int(p["version"].(float64)))
}

func (a *apiConFallas) get(s testutil.SesionPrueba, rutas ...string) {
	a.t.Helper()
	for _, ruta := range rutas {
		a.paso("GET "+ruta, http.StatusOK, func() (int, map[string]any, []byte) { return a.pedir(http.MethodGet, ruta, nil, s) })
	}
}

func (a *apiConFallas) subirConFallas(nombre, ruta, archivo string, contenido []byte, s testutil.SesionPrueba, id string) map[string]any {
	a.t.Helper()
	return a.subirEsperando(http.StatusCreated, nombre, ruta, archivo, contenido, s, id)
}

func (a *apiConFallas) subirEsperando(esperado int, nombre, ruta, archivo string, contenido []byte, s testutil.SesionPrueba, id string) map[string]any {
	a.t.Helper()
	v, _ := strconv.Atoi(a.version(id))
	return a.paso(nombre, esperado, func() (int, map[string]any, []byte) { return a.subir(ruta, archivo, contenido, s, v) })
}

// T186: el ciclo completo de la funcionalidad, con cada consulta fallando una vez.
func TestFallasDeLaBaseEnElCicloCompleto(t *testing.T) {
	usuarioDoble(t)
	a := nuevaAPIConFallas(t)
	admin := testutil.Sesion(t, a.base.API, "admin1")
	admin2 := testutil.Sesion(t, a.base.API, "admin2")
	aprobador := testutil.Sesion(t, a.base.API, "aprobador1")
	auditor := testutil.Sesion(t, a.base.API, "auditor1")
	id := testutil.ProcesoConfigurado(t, a.base.API, 2026, "II")
	pr := "/procesos/" + id

	// Oferta: carga, devolución, nueva carga y aprobación (historias 2 y 4).
	oferta := testutil.Leer(t, testutil.Testdata("oferta_tildes.csv"))
	r := a.subirConFallas("cargar oferta", pr+"/oferta/cargas", "oferta.csv", oferta, admin, id)
	v1 := r["version_id"].(string)
	a.paso("devolver oferta", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/oferta/versiones/"+v1+"/devolver", map[string]any{"observaciones": "Falta EsSalud"}, aprobador)
	})
	r = a.subirConFallas("cargar oferta corregida", pr+"/oferta/cargas", "oferta.csv", oferta, admin, id)
	v2 := r["version_id"].(string)
	cargaOferta := r["carga_id"].(string)
	a.paso("aprobar oferta", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/oferta/versiones/"+v2+"/aprobar", map[string]any{"resolucion": "RD 001-2026"}, aprobador)
	})
	r = a.subirEsperando(http.StatusUnprocessableEntity, "oferta con errores", pr+"/oferta/cargas", "oferta.csv", []byte("proceso,x\n2026-II,1\n"), admin, id)
	a.get(auditor, "/cargas/"+r["carga_id"].(string)+"/reporte")
	a.get(auditor, pr+"/oferta", pr+"/oferta/versiones", pr+"/oferta/versiones/"+v2+"/plazas", pr+"/cargas",
		"/cargas/"+cargaOferta+"/archivo", "/plantillas/oferta", "/plantillas/padron")

	// Padrón: doble carga que no coincide y se rechaza; luego coincide y se aprueba (historia 3).
	distinto := strings.Replace(testutil.PadronMinimo, "14.2500", "15.0000", 1)
	r = a.subirConFallas("primera carga del padrón", pr+"/padron/cargas", "padron.csv", []byte(testutil.PadronMinimo), admin, id)
	r = a.subirConFallas("segunda carga distinta", pr+"/padron/cargas", "padron.csv", []byte(distinto), admin2, id)
	pv := r["padron_version"].(map[string]any)["id"].(string)
	a.get(aprobador, pr+"/padron/versiones", pr+"/padron/versiones/"+pv+"/comparacion")
	a.paso("rechazar padrón", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/padron/versiones/"+pv+"/rechazar", map[string]any{"motivo": "No coinciden"}, aprobador)
	})
	a.subirConFallas("primera carga del padrón (2)", pr+"/padron/cargas", "padron.csv", []byte(testutil.PadronMinimo), admin, id)
	r = a.subirConFallas("segunda carga igual", pr+"/padron/cargas", "padron.csv", []byte(testutil.PadronMinimo), admin2, id)
	pv = r["padron_version"].(map[string]any)["id"].(string)
	a.paso("aprobar padrón", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/padron/versiones/"+pv+"/aprobar", nil, aprobador)
	})
	a.get(aprobador, pr+"/padron", pr+"/preparacion", pr+"/cargas")

	// Cierre, huellas y publicación (historias 5 y 8).
	vp := a.version(id)
	a.paso("marcar listo para convocar", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/listo-para-convocar", nil, admin, "If-Match", vp)
	})
	a.get(auditor, pr+"/huellas", pr+"/publicaciones")
	a.paso("verificar huellas", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/huellas/verificar", nil, auditor)
	})
	_, publica, _ := testutil.Firmante(t).PEM()
	env := &publicacioncu.Enviador{Envios: publicacionpg.Envios{Pool: a.pool}, Destino: a.publico, ClavePublica: publica, Espera: func(int) time.Duration { return 0 }}
	a.publicarConFallas(env, id)

	// Corrección por resolución: registrar, editar, rechazar, solicitar, confirmar, corregir y
	// cerrar; luego cancelar otra (historia 7).
	cambio := []alcance{{"PADRON", "90000001|MEDICINA", "MODIFICAR"}}
	datos := func(numero string) map[string]string {
		b, _ := json.Marshal(map[string]any{"numero": numero, "fecha": "2026-12-05", "tipo": "RECTIFICACION", "motivo": "Corrige una nota", "alcance": cambio})
		return map[string]string{"datos": string(b)}
	}
	res := a.paso("registrar resolución", http.StatusCreated, func() (int, map[string]any, []byte) {
		return a.enviarMultipart(http.MethodPost, pr+"/resoluciones", datos("RD 045-2026"), "documento", "r.pdf", pdfPrueba, admin)
	})["id"].(string)
	a.paso("editar resolución", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.enviarMultipart(http.MethodPut, "/resoluciones/"+res, datos("RD 045-2026"), "documento", "r.pdf", pdfPrueba, admin)
	})
	a.get(aprobador, pr+"/resoluciones", "/resoluciones/"+res, "/resoluciones/"+res+"/documento")
	reap := a.paso("solicitar reapertura", http.StatusCreated, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/reaperturas", map[string]any{"resolucion_id": res}, admin)
	})["id"].(string)
	a.paso("rechazar reapertura", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, "/reaperturas/"+reap+"/rechazar", map[string]any{"motivo": "Falta firmar"}, aprobador)
	})
	reap = a.paso("solicitar de nuevo", http.StatusCreated, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/reaperturas", map[string]any{"resolucion_id": res}, admin)
	})["id"].(string)
	vp = a.version(id)
	a.paso("confirmar reapertura", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, "/reaperturas/"+reap+"/confirmar", nil, aprobador, "If-Match", vp)
	})
	exacto := strings.Replace(testutil.PadronMinimo, "14.2500", "15.0000", 1)
	a.subirConFallas("padrón corregido A", pr+"/padron/cargas", "padron.csv", []byte(exacto), admin, id)
	r = a.subirConFallas("padrón corregido B", pr+"/padron/cargas", "padron.csv", []byte(exacto), admin2, id)
	pv = r["padron_version"].(map[string]any)["id"].(string)
	a.paso("aprobar padrón corregido", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/padron/versiones/"+pv+"/aprobar", nil, aprobador)
	})
	a.get(admin, "/reaperturas/"+reap+"/informe-cambios", pr+"/reaperturas")
	vp = a.version(id)
	a.paso("cerrar la corrección", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, pr+"/listo-para-convocar", nil, admin, "If-Match", vp)
	})
	a.get(auditor, "/reaperturas/"+reap+"/informe-cambios")

	res2 := a.registrarResolucion(id, "RD 046-2026", cambio, admin)
	_, m, _ := a.pedir(http.MethodPost, pr+"/reaperturas", map[string]any{"resolucion_id": res2}, admin)
	reap2 := m["id"].(string)
	vp = a.version(id)
	a.pedir(http.MethodPost, "/reaperturas/"+reap2+"/confirmar", nil, aprobador, "If-Match", vp)
	a.corregirPadron(id, testutil.PadronMinimo)
	a.paso("cancelar la corrección", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.enviarMultipart(http.MethodPost, "/reaperturas/"+reap2+"/cancelar", map[string]string{"motivo": "Se anuló la resolución"},
			"documento", "anulacion.pdf", pdfPrueba, aprobador)
	})

	// Tareas periódicas.
	cif := testutil.Cifrador(t)
	pendientes := func() {
		a.base.EjecutarSQL(t, `ALTER TABLE carga DISABLE TRIGGER USER`, `UPDATE carga SET analisis_antivirus = 'PENDIENTE'`,
			`ALTER TABLE carga ENABLE TRIGGER USER`, `ALTER TABLE resolucion DISABLE TRIGGER USER`,
			`UPDATE resolucion SET documento_analisis = 'PENDIENTE'`, `ALTER TABLE resolucion ENABLE TRIGGER USER`)
	}
	a.lote("reanalizar cargas", pendientes, func() error {
		_, err := (&cargacu.Servicio{UT: cargapg.UnidadDeTrabajo{Pool: a.pool}, Cifrador: cif, Escaner: &antivirus.Simulado{}}).Reanalizar(context.Background(), 50)
		return err
	}, `SELECT count(*) FROM carga WHERE analisis_antivirus = 'PENDIENTE'`)
	a.lote("reanalizar documentos", pendientes, func() error {
		_, err := correccionpg.ReanalizarDocumentos(context.Background(), a.pool, cif, &antivirus.Simulado{}, 50)
		return err
	}, `SELECT count(*) FROM resolucion WHERE documento_analisis = 'PENDIENTE'`)
	a.servicio("purgar sesiones", func() error { return accesopg.NuevoAlmacen(a.pool, cif).Purgar(context.Background()) })

	// Alteración: incidente, avisos, restauración y resolución (historia 8).
	a.base.EjecutarSQL(t, `UPDATE postulante_habilitado SET nota = 20 WHERE numero_documento = '90000001'`)
	ver := integridadpg.NuevoServicio(a.pool, cif, testutil.Firmante(t), a.publico, nil)
	// Cada proceso se verifica por separado: la pasada informa la falla y la siguiente abre un
	// solo incidente, nunca dos.
	a.lote("verificación periódica", func() {}, func() error { _, _, err := ver.VerificarTodos(context.Background()); return err },
		`SELECT abs(count(*) - 1) FROM incidente WHERE proceso_id = '`+id+`'`)
	_, incs, _ := a.pedirLista(auditor, pr+"/incidentes")
	inc := incs[0].(map[string]any)["id"].(string)
	a.get(auditor, pr+"/incidentes", "/incidentes/"+inc, "/avisos", pr+"/auditoria")
	_, avisos, _ := a.pedirLista(auditor, "/avisos")
	aviso := avisos[0].(map[string]any)["id"].(string)
	a.paso("marcar aviso leído", http.StatusNoContent, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, "/avisos/"+aviso+"/leer", nil, auditor)
	})
	a.paso("restaurar", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, "/incidentes/"+inc+"/restaurar", nil, aprobador)
	})
	a.paso("resolver incidente", http.StatusOK, func() (int, map[string]any, []byte) {
		return a.pedir(http.MethodPost, "/incidentes/"+inc+"/resolver",
			map[string]any{"resolucion_numero": "RD 050-2026", "descripcion": "Se restauró"}, aprobador)
	})
	a.servicio("tarea periódica de integridad", func() error { return ver.TareaPeriodica(context.Background()) })
}
