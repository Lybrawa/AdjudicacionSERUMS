# Genera los gráficos de k6 y el JSON de contenido del informe final (skill informes-unsch).
import glob
import json
import os

import matplotlib

matplotlib.use("Agg")
import matplotlib.pyplot as plt

AQUI = os.path.dirname(os.path.abspath(__file__))
RES = os.path.join(AQUI, "..", "deploy", "k6", "resultados")
FIG = os.path.join(AQUI, "figuras")
ESC = ["humo", "carga", "pico", "estres"]
NOMBRE = {"humo": "Humo", "carga": "Carga promedio", "pico": "Pico", "estres": "Estrés"}
REC = ["portada", "estatico", "api", "merito", "sala"]
NOMBRE_REC = {"portada": "Portada (CDN)", "estatico": "Estático JS (CDN)", "api": "API /me (OCI)",
              "merito": "Mérito público (OCI)", "sala": "Sala pública (OCI)"}


def ultimo(esc):
    archivos = sorted(glob.glob(os.path.join(RES, f"{esc}-*.json")))
    archivos = [a for a in archivos if json.load(open(a, encoding="utf-8"))["metrics"].get("reto_cloudflare", {}).get("values", {}).get("rate", 1) == 0]
    return json.load(open(archivos[-1], encoding="utf-8")) if archivos else None


def coma(v, d=1):
    return f"{v:,.{d}f}".replace(",", " ").replace(".", ",")


datos = {e: ultimo(e) for e in ESC}
datos = {e: d for e, d in datos.items() if d}

# Primera prueba sin la excepción (reto de Cloudflare)
reto = None
for a in sorted(glob.glob(os.path.join(RES, "humo-*.json"))):
    d = json.load(open(a, encoding="utf-8"))
    if d["metrics"].get("reto_cloudflare", {}).get("values", {}).get("rate", 0) == 1:
        reto = d
        break


def m(d, k, s):
    x = d["metrics"].get(k)
    return x["values"].get(s) if x else None


def rec(d, r, s):
    return m(d, f"http_req_duration{{recurso:{r}}}", s)


# Gráfico 1: p95 por recurso y escenario
fig, ax = plt.subplots(figsize=(10, 5.2), dpi=200)
ancho = 0.8 / len(datos)
colores = ["#94a3b8", "#1d4ed8", "#ea580c", "#b91c1c"]
for i, (e, d) in enumerate(datos.items()):
    vals = [rec(d, r, "p(95)") or 0 for r in REC]
    xs = [j + i * ancho for j in range(len(REC))]
    ax.bar(xs, vals, ancho, label=NOMBRE[e], color=colores[i % 4])
ax.set_xticks([j + ancho * (len(datos) - 1) / 2 for j in range(len(REC))])
ax.set_xticklabels([NOMBRE_REC[r] for r in REC], fontsize=9)
ax.set_ylabel("p95 (ms, escala logarítmica)")
ax.set_yscale("log")
ax.set_xlim(-1.0, len(REC) - 0.1)
ax.axhline(1000, color="#475569", ls="--", lw=1)
ax.text(-0.95, 870, "umbral CDN 1 000 ms", fontsize=8, color="#475569", ha="left", va="top")
ax.axhline(1500, color="#475569", ls=":", lw=1)
ax.text(-0.95, 1560, "umbral API 1 500 ms", fontsize=8, color="#475569", ha="left")
ax.legend(frameon=False, fontsize=9)
ax.spines[["top", "right"]].set_visible(False)
ax.grid(axis="y", alpha=0.3)
fig.tight_layout()
fig.savefig(os.path.join(FIG, "k6-p95.png"))
plt.close(fig)

# Gráfico 2: rendimiento y usuarios máximos por escenario
fig, ax1 = plt.subplots(figsize=(10, 4.2), dpi=200)
es = list(datos)
rps = [m(datos[e], "http_reqs", "rate") for e in es]
vus = [m(datos[e], "vus_max", "max") for e in es]
ax1.bar([NOMBRE[e] for e in es], rps, color="#1d4ed8", width=0.5, label="Peticiones por segundo")
for i, v in enumerate(rps):
    ax1.text(i, v + 2, coma(v), ha="center", fontsize=9)
ax1.set_ylabel("peticiones/s")
ax2 = ax1.twinx()
ax2.plot([NOMBRE[e] for e in es], vus, color="#ea580c", marker="o", lw=2, label="Usuarios virtuales máx.")
ax2.set_ylabel("usuarios virtuales")
ax1.spines[["top"]].set_visible(False)
ax2.spines[["top"]].set_visible(False)
h1, l1 = ax1.get_legend_handles_labels()
h2, l2 = ax2.get_legend_handles_labels()
ax1.legend(h1 + h2, l1 + l2, frameon=False, fontsize=9, loc="upper left")
fig.tight_layout()
fig.savefig(os.path.join(FIG, "k6-rendimiento.png"))
plt.close(fig)

# Tablas de resultados
filas_resumen = []
for e, d in datos.items():
    filas_resumen.append([
        NOMBRE[e], str(int(m(d, "vus_max", "max"))), f"{int(m(d, 'http_reqs', 'count')):,}".replace(",", " "),
        coma(m(d, "http_reqs", "rate")), coma(m(d, "http_req_duration", "avg")), coma(m(d, "http_req_duration", "p(95)")),
        coma(m(d, "http_req_duration", "p(99)")), coma(m(d, "http_req_failed", "rate") * 100, 3) + " %",
        coma(m(d, "checks", "rate") * 100, 1) + " %",
    ])
filas_rec = []
for r in REC:
    fila = [NOMBRE_REC[r]]
    for e in datos:
        v = rec(datos[e], r, "p(95)")
        fila.append(coma(v) if v is not None else "-")
    filas_rec.append(fila)

umbrales_ok = {}
for e, d in datos.items():
    ok = all(t["ok"] for v in d["metrics"].values() if v.get("thresholds") for t in v["thresholds"].values())
    umbrales_ok[e] = ok

total_pet = sum(int(m(d, "http_reqs", "count")) for d in datos.values())
c = datos.get("carga")
p = datos.get("pico")
s = datos.get("estres")
cache_total = sum(int(m(d, "cache_hit", "count") or 0) for d in datos.values())


def frase_esc(nombre, d):
    if not d:
        return f"El escenario de {nombre} no se ejecutó."
    n = f"{int(m(d, 'http_reqs', 'count')):,}".replace(",", " ")
    return (f"atendió {n} peticiones "
            f"a {coma(m(d, 'http_reqs', 'rate'))} peticiones por segundo con hasta {int(m(d, 'vus_max', 'max'))} usuarios virtuales, "
            f"con un p95 global de {coma(m(d, 'http_req_duration', 'p(95)'))} ms, un p99 de {coma(m(d, 'http_req_duration', 'p(99)'))} ms "
            f"y {coma(m(d, 'http_req_failed', 'rate') * 100, 3)} % de respuestas con error")


def y_lista(xs):
    return xs[0] if len(xs) == 1 else ", ".join(xs[:-1]) + " y " + xs[-1]


def peor_recurso(d):
    vals = {r: rec(d, r, "p(95)") for r in REC if rec(d, r, "p(95)") is not None}
    r = max(vals, key=vals.get)
    return NOMBRE_REC[r], vals[r]


# ----------------------------------------------------------------------------------------------
P = lambda t: {"tipo": "p", "texto": t, "sangria": True}
H2 = lambda t: {"tipo": "h2", "texto": t}
H3 = lambda t: {"tipo": "h3", "texto": t}
L = lambda *it: {"tipo": "lista", "items": list(it), "numerada": False}
T = lambda titulo, enc, filas, nota: {"tipo": "tabla", "titulo": titulo, "encabezados": enc, "filas": filas, "nota": nota}
F = lambda titulo, img, nota, ancho=15.5: {"tipo": "figura", "titulo": titulo, "imagen": "figuras/" + img, "nota": nota, "ancho_cm": ancho}

pe, pv = peor_recurso(s) if s else ("-", 0)

cuerpo = [
    {"tipo": "capitulo", "numero": "I", "titulo": "Planteamiento del problema"},
    H2("1.1 Realidad problemática"),
    P("El Servicio Rural y Urbano Marginal de Salud (SERUMS) es requisito para que los profesionales de la salud ocupen cargos en el sector público, y la adjudicación de sus plazas se rige por el reglamento de la Ley 23330 y sus modificaciones (Ministerio de Salud, 1997). En cada proceso se ofertan miles de plazas remuneradas y equivalentes de distintas instituciones (MINSA, gobiernos regionales, EsSalud, Sanidades), y los postulantes las eligen en estricto orden de mérito durante sesiones de adjudicación con turnos de pocos minutos."),
    P("Desde 2020 la adjudicación se realiza en forma virtual por videoconferencia en Zoom. El postulante recibe por correo el enlace y la contraseña de la reunión, se conecta desde una computadora con cámara, se registra con su número de DNI y sus nombres completos, y debe mantener la cámara encendida para ser identificado; además, el equipo adjudicador lo llama por teléfono y toda la sesión queda grabada (Dirección de Redes Integradas de Salud Lima Centro [DIRIS Lima Centro], 2020). El esquema se mantiene en el proceso 2026-II: se exige una computadora con cámara, micrófono y conexión estable a internet, y al ser llamado el postulante se identifica mostrando su DNI a la cámara (Diario Oficial El Peruano, 2026)."),
    P("Esta solución, adoptada como respuesta de emergencia durante la pandemia, presenta cuatro problemas. Primero, hace depender la adjudicación de la conexión de cada postulante: en zonas con internet inestable, un corte de video o audio en el momento del llamado puede hacer perder el turno. Segundo, expone datos personales, porque el DNI y el rostro se muestran ante todos los participantes de la sala y quedan en una grabación. Tercero, la elección se comunica de viva voz y se registra a mano, sin un control automático que impida adjudicar dos veces una misma plaza o adjudicar fuera de turno, y sin una bitácora verificable. Cuarto, la capacidad de cada reunión limita cuántas personas pueden seguir la sala, y la oferta y el padrón se siguen consolidando con hojas de cálculo y cargas manuales."),
    P("Las soluciones actuales son sistemas integrados en los que el postulante se autentica con su cuenta, ve la oferta y el estado de la sala en tiempo real y adjudica con un clic, sin necesidad de cámara ni de mostrar su documento. El sistema valida el turno y la disponibilidad de la plaza en una sola transacción, emite la constancia y deja la bitácora como evidencia. Ese es el enfoque que adopta este trabajo, con la condición adicional de soportar el pico de tráfico del día de adjudicación, cuando miles de postulantes, familiares y veedores siguen la sala en vivo."),
    H2("1.2 Formulación del problema"),
    P("¿Cómo diseñar e implementar un sistema web de adjudicación de plazas SERUMS que garantice la integridad de cada adjudicación, sostenga entre 3 000 y 4 000 usuarios concurrentes con alta disponibilidad y opere con un costo de infraestructura de USD 0?"),
    H2("1.3 Objetivos"),
    H3("1.3.1 Objetivo general"),
    P("Diseñar, implementar y desplegar en el dominio adjudicacionserums.site un sistema de adjudicación de plazas SERUMS con una arquitectura de alto y bajo nivel documentada, desarrollada mediante especificaciones, verificada con pruebas automáticas y de carga, y operada sobre servicios gratuitos."),
    H3("1.3.2 Objetivos específicos"),
    L("Identificar los requisitos funcionales y no funcionales a partir de la normativa SERUMS y del procedimiento vigente.",
      "Definir una arquitectura de alto nivel (despliegue en Cloudflare y Oracle Cloud) y de bajo nivel (Clean Architecture por módulo) que cumpla los atributos de calidad exigidos.",
      "Desarrollar el sistema con la metodología de desarrollo dirigido por especificaciones (SDD) en cinco funcionalidades.",
      "Verificar el sistema con pruebas unitarias, de integración, de extremo a extremo y de carga con k6 contra el dominio público.",
      "Configurar el dominio, el DNS, la CDN, la caché y la integración y el despliegue continuos (CI/CD)."),
    H2("1.4 Requerimientos"),
    P("Los requerimientos se derivaron de la normativa SERUMS y se registraron en la constitución del proyecto y en las especificaciones de cada funcionalidad. La Tabla 1 resume los requisitos funcionales por funcionalidad y la Tabla 2, los no funcionales más relevantes para la arquitectura."),
    T("Requisitos funcionales por funcionalidad",
      ["Spec", "Funcionalidad", "Requisitos principales"],
      [["001", "Proceso, oferta y padrón", "Crear el proceso y su configuración, cargar la oferta (.xlsx/.csv) por institución con validación por fila, cargar el padrón con doble carga y comparación, aprobar en dos pasos, cerrar con huellas y publicar una página pública firmada"],
       ["002", "Interfaz y sistema de diseño", "Sistema de diseño con tres temas (claro, oscuro, alto contraste), proceso en seis pasos, tablas paginadas, diseño adaptable a 360 px"],
       ["003", "Inscripción y revisión", "Borrador de inscripción, carga de PDF con antivirus y doble copia cifrada, revisión documental, subsanación y cierre"],
       ["004", "Mérito, sorteo y turnos", "Cálculo del orden de mérito, sorteo verificable de desempate, programación de salas y turnos sin solapamientos"],
       ["005", "Sala de adjudicación", "Conducción de sala, adjudicación y desistimiento atómicos e idempotentes, difusión en vivo, bitácora encadenada, acta y control posterior"]],
      "Resumen de las especificaciones specs/001 a specs/005 del repositorio."),
    T("Requisitos no funcionales que guían la arquitectura",
      ["ID", "Atributo", "Criterio de aceptación"],
      [["RNF-01", "Integridad", "0 adjudicaciones duplicadas, fuera de turno o perdidas"],
       ["RNF-02", "Concurrencia", "4 000 usuarios conectados viendo la sala en vivo; 99,9 % mantiene la conexión"],
       ["RNF-03", "Rendimiento", "Confirmación de adjudicación en menos de 200 ms (p95) y 500 ms (p99)"],
       ["RNF-04", "Tiempo real", "Cambios de la sala en 1 s o menos (p95); 7 s en modo de respaldo"],
       ["RNF-05", "Alta disponibilidad", "Sin pérdida de datos y recuperación en 30 s o menos ante la caída de un servidor"],
       ["RNF-07", "Confiabilidad", "Menos de 0,1 % de respuestas con error en la prueba de carga"],
       ["RNF-14", "Accesibilidad", "WCAG 2.2 nivel AA"],
       ["RNF-16", "Costo", "USD 0 de infraestructura"],
       ["RNF-18", "Seguridad", "0 vulnerabilidades altas o críticas del OWASP Top 10"]],
      "Extracto de los 22 requisitos no funcionales de la constitución del proyecto (versión 1.2.0)."),
    H2("1.5 Justificación y alcance"),
    P("El sistema elimina la dependencia de la cámara y la exposición del DNI en la adjudicación, reduce los errores de consolidación, deja evidencia verificable de cada decisión y soporta el pico de tráfico del día de adjudicación sin costo de infraestructura. Es un prototipo académico que imita el procedimiento real: utiliza únicamente datos sintéticos, simula los sistemas del Estado y no usa la marca de servicios oficiales. Se consideraron 11 roles derivados de la normativa: administrador funcional, aprobador DIGEP, institución ofertante, auditor, postulante, revisor, comité central, veedor, conductor de sala, registrador y coordinador regional."),

    {"tipo": "capitulo", "numero": "II", "titulo": "Marco teórico"},
    H2("2.1 Arquitectura de software"),
    P("La arquitectura de software es el conjunto de estructuras de un sistema, sus elementos y las relaciones entre ellos, y permite razonar sobre atributos de calidad como la disponibilidad, el rendimiento y la seguridad (Bass et al., 2021). Para comunicarla se emplearon vistas en distintos niveles de detalle, siguiendo los niveles de contexto, contenedores y componentes del modelo C4 (Brown, s. f.)."),
    H2("2.2 Clean Architecture"),
    P("Clean Architecture organiza el código en anillos concéntricos (entidades, casos de uso, adaptadores de interfaz y marcos) y establece la regla de dependencias, según la cual el código fuente solo puede depender de los anillos interiores (Martin, 2017). Así, la regla de negocio no conoce la base de datos ni el protocolo HTTP y puede probarse de forma aislada."),
    H2("2.3 Desarrollo dirigido por especificaciones"),
    P("El desarrollo dirigido por especificaciones (SDD, por sus siglas en inglés) convierte la especificación en el artefacto principal del que se derivan el plan técnico, las tareas y la implementación. Spec Kit implementa este flujo con los pasos de constitución, especificación, plan, tareas e implementación (GitHub, s. f.)."),
    H2("2.4 Pruebas de software"),
    P("La pirámide de pruebas propone una base amplia de pruebas unitarias, una capa intermedia de pruebas de servicio y una cima reducida de pruebas de interfaz de usuario, equivalentes en este proyecto a las pruebas de integración y de extremo a extremo (Cohn, 2009). Las pruebas de rendimiento se clasifican en pruebas de humo, de carga promedio, de estrés, de pico, de resistencia y de punto de quiebre, y k6 permite ejecutarlas como código (Grafana Labs, s. f.)."),
    H2("2.5 Integración y despliegue continuos"),
    P("La integración continua exige que cada cambio se integre con frecuencia a la rama principal y se verifique con una compilación y pruebas automáticas (Fowler, 2024). El despliegue continuo extiende esta práctica con un pipeline que automatiza la compilación, la prueba y la publicación de cada versión (Humble y Farley, 2010)."),
    H2("2.6 Caché HTTP, CDN y cómputo en el borde"),
    P("Una caché HTTP reutiliza respuestas almacenadas y las revalida con validadores como ETag, de modo que el servidor puede responder 304 Not Modified sin volver a enviar el cuerpo (Fielding et al., 2022). En Cloudflare Workers, los archivos estáticos se sirven desde la red global sin ejecutar el código del Worker, salvo en las rutas configuradas para ejecutarlo primero (Cloudflare, s. f.-c); el plan gratuito limita el uso a 100 000 solicitudes diarias (Cloudflare, s. f.-b)."),
    H2("2.7 Alta disponibilidad de la base de datos"),
    P("En la replicación síncrona de PostgreSQL, el primario confirma una transacción solo después de que las réplicas síncronas configuradas escriben el registro de transacciones en disco, por lo que una transacción confirmada no se pierde si cae solo el primario (PostgreSQL Global Development Group, s. f.). Patroni automatiza la elección del líder y la promoción de una réplica usando un almacén de consenso distribuido como etcd (Patroni contributors, s. f.)."),
    H2("2.8 Seguridad y accesibilidad"),
    P("Los riesgos de seguridad de aplicaciones web se evaluaron según el OWASP Top 10 (OWASP Foundation, 2021), y los errores de la API siguen el formato estandarizado de detalle de problema para APIs HTTP (Nottingham et al., 2023). La interfaz se verificó contra el nivel AA de las Pautas de Accesibilidad para el Contenido Web 2.2 (World Wide Web Consortium, 2024)."),

    {"tipo": "capitulo", "numero": "III", "titulo": "Metodología"},
    H2("3.1 Enfoque de desarrollo"),
    P("Se aplicó desarrollo dirigido por especificaciones con Spec Kit. Primero se redactó una constitución del proyecto (versión 1.2.0) con siete principios no negociables: integridad de la adjudicación, alta disponibilidad demostrable, cumplimiento normativo trazable, protección de datos personales, costo USD 0, pruebas primero con evidencia medible y seguridad por diseño. Luego, por cada funcionalidad se generó la especificación (spec.md), el plan técnico (plan.md con research.md, data-model.md, contratos OpenAPI y quickstart.md), las tareas (tasks.md) y la implementación, y cada artefacto fue aprobado antes de pasar al siguiente."),
    T("Avance de las tareas por especificación",
      ["Spec", "Funcionalidad", "Tareas", "Completadas"],
      [["001", "Proceso, oferta y padrón", "196", "195"], ["002", "Interfaz y sistema de diseño", "128", "126"],
       ["003", "Inscripción y revisión", "21", "21"], ["004", "Mérito, sorteo y turnos", "33", "33"],
       ["005", "Sala de adjudicación", "23", "23"], ["Total", "", "401", "398"]],
      "Conteo de las casillas de tarea de cada specs/*/tasks.md del repositorio."),
    H2("3.2 Tecnologías"),
    P("La Tabla 4 resume las tecnologías elegidas para cada capa; todas son de código abierto o tienen un nivel gratuito permanente, en cumplimiento del principio de costo USD 0."),
    T("Tecnologías empleadas",
      ["Capa", "Tecnología"],
      [["Frontend", "React 19, TypeScript, Vite, React Router 7, TanStack Query, sistema de diseño propio con Inter"],
       ["Backend", "Go 1.27 (net/http), pgx v5, goose para migraciones, kin-openapi, go-oidc"],
       ["Base de datos", "PostgreSQL 17 con Patroni, etcd, HAProxy y pgBackRest"],
       ["Identidad", "Keycloak (OIDC) con patrón Backend for Frontend (BFF) y tema propio"],
       ["Archivos", "Cloudflare R2 y Backblaze B2 con cifrado; ClamAV como antivirus"],
       ["Borde", "Cloudflare DNS, WAF, Workers, Workers Assets, VPC Services y Pages"],
       ["Cómputo", "Oracle Cloud Infrastructure, 3 VM ARM Always Free en sa-bogota-1"],
       ["Pruebas", "go test con testcontainers, Vitest, Testing Library, Playwright con axe, OWASP ZAP, k6"],
       ["CI/CD", "GitHub Actions, gitleaks, govulncheck, gosec, npm audit, Wrangler"]],
      "Versiones tomadas de backend/go.mod y frontend/package.json."),
    H2("3.3 Procedimiento de las pruebas de carga"),
    P("Las pruebas de carga se escribieron en deploy/k6/dominio.js y se ejecutaron con la imagen oficial grafana/k6 en Docker contra https://adjudicacionserums.site. Cada usuario virtual simuló a un postulante que consulta: pidió la portada y un paquete JavaScript con hash servidos por la CDN, el endpoint /api/v1/me que atraviesa el Worker y el VPC Service hasta la API en OCI, el orden de mérito publicado y el estado público de una sala abierta, con una pausa aleatoria de 1 a 3 segundos entre iteraciones."),
    P("Se definieron cuatro escenarios: humo (1 usuario por 30 s), carga promedio (rampa a 50 usuarios y meseta de 3 min), pico (salto de 10 a 200 usuarios en 10 s, sostenido 1 min) y estrés (rampa escalonada hasta 250 usuarios). Los umbrales de aceptación fueron menos de 0,1 % de errores (RNF-07), p95 global menor de 2 s, p95 de la CDN menor de 1 s y p95 de la API menor de 1,5 s. Los escenarios se dimensionaron para no superar el límite diario gratuito de Workers (Cloudflare, s. f.-b)."),
    P("La zona del dominio tiene activos el nivel de seguridad Under Attack, Bot Fight Mode y el bloqueo de tráfico fuera del Perú, por lo que todo cliente automatizado recibe un reto. Para medir la aplicación y no el reto, se creó con la CLI de Cloudflare una regla de configuración temporal que reduce el nivel de seguridad solo para las peticiones que traen una cabecera X-Prueba-Carga con un valor secreto, guardado fuera del repositorio (Cloudflare, s. f.-a). La regla se eliminó al terminar las pruebas."),

    {"tipo": "capitulo", "numero": "IV", "titulo": "Implementación y resultados"},
    H2("4.1 Análisis y diseño del sistema"),
    P("El proceso de adjudicación se modeló en seis pasos: preparación del proceso, oferta de plazas, padrón de postulantes, inscripción y revisión, orden de mérito con sorteo y programación de salas, y adjudicación en sala con control posterior. El modelo de datos se construyó de forma incremental con 24 migraciones versionadas (desde 00001_catalogos.sql hasta 00024_actas_control_posterior.sql), y cada funcionalidad publicó su contrato OpenAPI. La separación de funciones se aplicó desde el diseño: quien carga la oferta no la aprueba y quien administra la infraestructura no decide sobre el proceso."),
    H2("4.2 Arquitectura de alto nivel"),
    P("La Figura 1 muestra la arquitectura de despliegue. El usuario entra por HTTPS al dominio adjudicacionserums.site, registrado en Namecheap y delegado a los servidores de nombres de Cloudflare. En el borde, el WAF aplica el bloqueo geográfico y la protección contra bots; luego el Worker serums-oci-entrada decide la ruta: la SPA y los estáticos se sirven desde Workers Assets, y las rutas /api/*, /realms/* y /resources/* viajan por un VPC Service a la red privada de Oracle Cloud."),
    F("Arquitectura de alto nivel y despliegue del sistema SERUMS", "diagrama-alto.png",
      "El diagrama muestra los contenedores del sistema: el borde de Cloudflare (DNS, WAF, Worker, CDN, R2 y Pages), las tres VM de Oracle Cloud con la API Go replicada, Keycloak, ClamAV y el clúster PostgreSQL 17 con Patroni, etcd y HAProxy, la copia independiente en Backblaze B2 y el pipeline de GitHub Actions."),
    P("En Oracle Cloud se usaron tres VM ARM del nivel Always Free en la región sa-bogota-1. Cada VM ejecuta una instancia sin estado de la API Go, un HAProxy local que siempre apunta al primario y un nodo de PostgreSQL 17 administrado por Patroni con un miembro de etcd. Keycloak y ClamAV se alojan en la VM 3. Los documentos de los postulantes se guardan cifrados en Cloudflare R2 con una réplica en Backblaze B2 de otra cuenta, y los respaldos de pgBackRest se envían cifrados a R2."),
    P("La Figura 2 detalla la secuencia de una adjudicación. La API valida la sesión, el rol y los límites de peticiones; abre una transacción que bloquea el turno y la plaza con SELECT ... FOR UPDATE; registra la adjudicación con su evento encadenado por hash y emite un NOTIFY. Cada instancia de la API escucha el canal sala_eventos con LISTEN y reenvía el evento por Server-Sent Events (SSE) a los participantes conectados, sin necesidad de Redis ni de un bus de mensajes adicional."),
    F("Secuencia de una adjudicación y difusión en tiempo real", "diagrama-secuencia.png",
      "Se observa el recorrido de la petición POST /api/v1/salas/{salaId}/adjudicar desde la SPA hasta PostgreSQL y la difusión del evento a las otras instancias de la API mediante LISTEN/NOTIFY y SSE; la clave de idempotencia evita duplicados en los reintentos."),
    H2("4.3 Arquitectura de bajo nivel"),
    P("El servidor adoptó Clean Architecture aplicada dentro de cada módulo del dominio, decisión registrada en el ADR 0001 (Martin, 2017). Como muestra la Figura 3, las entidades viven en internal/<módulo>, los casos de uso y sus puertos en internal/<módulo>/casosdeuso, los adaptadores en internal/<módulo>/postgres e internal/httpapi, y los marcos en internal/plataforma y cmd/api, que actúa como raíz de composición."),
    F("Arquitectura de bajo nivel del servidor", "diagrama-bajo.png",
      "A la izquierda se ven los cuatro anillos de Clean Architecture con la regla de dependencias hacia adentro; a la derecha, los 18 módulos del servidor agrupados por especificación y las reglas que verifica la integración continua."),
    P("La regla de dependencias no depende de la disciplina del equipo: la prueba backend/tests/arquitectura_test.go falla si un caso de uso importa pgx, net/http, plataforma o un adaptador. Las transacciones se controlan con una unidad de trabajo, de modo que el caso de uso decide qué entra en la transacción sin ver pgx.Tx. Los rechazos de negocio se devuelven por tipo y httpapi los traduce a respuestas de detalle de problema (Nottingham et al., 2023). La prueba TestRutasCoincidenConElContrato asegura que cada ruta del contrato OpenAPI tenga su manejador y viceversa."),
    P("En el frontend, la SPA se organizó por funcionalidad (src/features), con una capa de acceso a la API (src/api) cuyos tipos se generan desde los contratos OpenAPI con openapi-typescript, el armazón y las rutas en src/app y el sistema de diseño en src/diseno. El servidor actúa como Backend for Frontend: la SPA nunca maneja tokens de Keycloak, solo una cookie de sesión."),
    H2("4.4 Desarrollo basado en SDD"),
    P("El repositorio conserva toda la línea de artefactos: .specify/memory/constitution.md y, por funcionalidad, spec.md, plan.md, research.md, data-model.md, contracts/, quickstart.md, tasks.md, checklists/ y evidencia/. Cada plan incluye una verificación contra la constitución antes de generar tareas, y la Tabla 3 muestra que se completaron 398 de 401 tareas. Las tareas pendientes de la 001 y la 002 corresponden a mediciones con usuarios y lectores de pantalla que no se automatizaron."),
    H2("4.5 Pruebas unitarias y de integración"),
    P("El backend tiene 128 archivos de prueba en Go. Las pruebas que tocan la base usan PostgreSQL 17 real con testcontainers, sin simulaciones, y la integración continua exige una cobertura de sentencias de al menos 90 % en el total y en cada paquete. En la validación de la 003 se alcanzó 94,4 % total con 42 paquetes sobre el umbral, y en la 005 los paquetes de adjudicación llegaron a 98,7 % (entidades), 100 % (casos de uso) y 91,3 % (adaptador PostgreSQL)."),
    P("Entre las pruebas de integración destacan la de concurrencia, en la que 10 gorrutinas compiten por una sola vacante y se obtiene exactamente una adjudicación, y TestAdjudicacionConcurrenciaHub4k, que suscribió 4 000 clientes SSE concurrentes. El frontend acumula 337 pruebas en 53 archivos con Vitest y Testing Library, con 94,48 % de cobertura de sentencias. La Tabla 5 resume los resultados de todas las suites automáticas."),
    T("Resultados de las pruebas automáticas",
      ["Suite", "Herramienta", "Resultado"],
      [["Backend unitarias, integración y contrato", "go test + testcontainers (PostgreSQL 17)", "Aprobadas; 94,4 % total, todos los paquetes ≥ 90 %"],
       ["Frontend unitarias", "Vitest + Testing Library", "337/337 aprobadas; 94,48 % de sentencias"],
       ["Extremo a extremo", "Playwright + axe", "320 aprobadas en 3 temas y 2 anchos"],
       ["Regresión visual", "Playwright (12 pantallas × 3 temas × 2 anchos)", "72/72 dentro del 0,1 % de diferencia"],
       ["Seguridad", "gitleaks, govulncheck, gosec, npm audit, OWASP ZAP", "Sin hallazgos altos ni críticos"]],
      "Datos de specs/003-inscripcion-revision/evidencia/validacion.md y specs/005-sala-adjudicacion/evidencia/validacion.md."),
    H2("4.6 Pruebas de extremo a extremo"),
    P("Las pruebas de extremo a extremo se escribieron con Playwright en frontend/tests/e2e y recorren la aplicación real contra una API de pruebas levantada con backend/tests/e2e sobre PostgreSQL real. Cubren el acceso con Keycloak, la preparación del proceso, la carga por institución, las correcciones, la integridad, los pasos del proceso, las tablas grandes y la seguridad, e incluyen verificaciones de accesibilidad con axe, contraste sobre el vidrio, diseño adaptable, zoom y movimiento reducido. Se ejecutan en los tres temas y en anchos de 1 280 y 360 píxeles."),
    H2("4.7 Interfaz y experiencia de usuario"),
    P("La interfaz se diseñó y validó antes de programarla, en tres pasos. Primero se diseñaron en Figma las pantallas principales: el tablero en los tres temas, el inicio de sesión, la oferta, el detalle del proceso, la carga con errores, el padrón y la vista de celular. Después, la especificación 002 fijó las reglas del sistema de diseño y se construyó un prototipo navegable en HTML, CSS y JavaScript sin dependencias, con datos sintéticos y un panel para cambiar de rol (carpeta prototipo/ del repositorio). El prototipo se aprobó en dos etapas: la primera cubrió el sistema de diseño, los tableros por rol, el inicio de sesión y las pantallas de la funcionalidad 001; la segunda, los flujos de inscripción, revisión, mérito y sala de adjudicación."),
    P("Antes de aprobar cada etapa, el prototipo se verificó con axe-core contra WCAG 2.2 nivel AA (World Wide Web Consortium, 2024): 318 vistas en tres temas, dos anchos (360 y 1 280 píxeles) y cinco roles, con 0 fallas y sin desplazamiento horizontal. También se calcularon el contraste de los colores (al menos 5,7:1 en el tema claro, 7,2:1 en el oscuro y 9,4:1 en alto contraste) y la opacidad mínima del vidrio sobre las fotografías para mantener 4,5:1. El prototipo se apartó de Figma en tres decisiones que fijó la especificación: no usar amarillo ni ámbar, usar el logotipo propio y emplear tablas sólidas en lugar de vidrio. Recién con el prototipo aprobado se implementó el frontend en React, que lo tomó como referencia. La Figura 4 muestra esa evolución en la pantalla de oferta de plazas."),
    F("Evolución de la pantalla de oferta de plazas: diseño en Figma, prototipo navegable y versión final", "prototipado-evolucion.png",
      "De izquierda a derecha: captura del diseño en Figma (prototipo/referencia-figma), prototipo navegable aprobado (prototipo/index.html#oferta) y pantalla implementada en React tomada de la regresión visual. Se conservan la estructura, la búsqueda, los filtros y la densidad cómoda o compacta; las insignias amarillas de Figma se reemplazaron por insignias neutras.", 16),
    P("La interfaz final se construyó con el sistema de diseño de la 002: tipografía Inter, tinta azul marino, superficies de vidrio y tres temas (claro, oscuro y alto contraste). Los avisos usan colores sólidos con texto blanco y no se usa amarillo en ningún tema, regla que verifica un script en la integración continua. La Figura 5 muestra el tablero del administrador funcional, la Figura 6 la oferta de plazas en tema oscuro y la Figura 7 la vista adaptable en un ancho de 360 píxeles."),
    F("Tablero del administrador funcional en tema claro", "ui-tablero-administrador-claro-1280.png",
      "Se observan el menú lateral por rol, los indicadores de procesos en preparación, cargas con errores y aprobaciones pendientes, y la tarjeta del proceso 2026-II en el paso 5 de 6.", 15),
    F("Oferta de plazas en tema oscuro", "ui-oferta-oscuro-1280.png",
      "La tabla paginada muestra 60 filas sintéticas con búsqueda, filtros por región y profesión, orden por columna y densidad cómoda o compacta.", 11),
    F("Tablero de la institución ofertante en un ancho de 360 píxeles", "ui-tablero-institucion-claro-360.png",
      "La vista demuestra el diseño adaptable para celulares: el menú se contrae y las tarjetas se apilan en una sola columna.", 5),
    P("En producción, el acceso se realiza con el tema propio de Keycloak, como se aprecia en la Figura 8. Todas las pantallas muestran el aviso de que se trata de un prototipo académico y no de un servicio oficial del Estado."),
    F("Pantalla de acceso en el dominio de producción", "web-acceso-produccion.png",
      "Captura tomada de https://adjudicacionserums.site; la SPA servida por la CDN solicita iniciar sesión con la cuenta institucional mediante Keycloak.", 14),
    H2("4.8 Escalabilidad del frontend y del backend"),
    P("El frontend escala horizontalmente sin servidores propios: la SPA compilada se distribuye por la red global de Cloudflare y sus archivos con hash se almacenan en caché como inmutables, por lo que la carga de la portada no llega a Oracle Cloud. El backend es sin estado: la sesión está en la base y la difusión en vivo se coordina con LISTEN/NOTIFY, por lo que cualquier instancia de la API puede atender cualquier petición y se pueden añadir instancias sin cambiar el código. Las tres instancias se despliegan con el mismo binario estático compilado para Linux."),
    P("Para proteger la capacidad, httpapi aplica límites por usuario, por origen y por cargas por minuto (RNF-19), y la idempotencia evita que los reintentos multipliquen el trabajo. La ruta de escalamiento documentada para 40 000 usuarios consiste en añadir instancias de API, réplicas de lectura y ampliar la difusión, sin cambiar la arquitectura de bajo nivel."),
    H2("4.9 Escalabilidad de la base de datos"),
    P("La base usa un clúster de tres nodos PostgreSQL 17 con Patroni, quórum de etcd de 2 de 3 y replicación síncrona estricta. En el ensayo real en las tres VM de OCI se insertaron 4 000 filas sintéticas, se detuvo el líder con su miembro de etcd y Patroni promovió otro nodo; HAProxy encaminó la siguiente escritura en 24,35 s, por debajo del objetivo de 30 s, sin pérdida de datos y con la misma huella. Al reiniciarse, el nodo caído se reincorporó como réplica con retraso cero."),
    P("La recuperación ante desastres se verificó con un respaldo completo cifrado de pgBackRest (4 536 320 bytes) subido a R2 en 7,47 s y restaurado en otra VM en 5,74 s con las 4 001 filas intactas. El pool de conexiones de cada API se limitó a 20 conexiones para no agotar el primario, y los listados grandes usan paginación en el servidor."),
    H2("4.10 Dominio, DNS y CDN"),
    P("El dominio adjudicacionserums.site se compró en Namecheap y sus servidores de nombres se delegaron a Cloudflare. El Worker serums-oci-entrada se publicó con la ruta adjudicacionserums.site/*, rechaza otros nombres de host con 404, redirige HTTP a HTTPS con un 308 y entrega la SPA desde Workers Assets con manejo de rutas de aplicación de una sola página. Solo /api/*, /realms/* y /resources/* ejecutan el Worker primero y llegan a OCI por el VPC Service, sin exponer puertos públicos en las VM. La página pública de huellas firmadas se sirve en Cloudflare Pages."),
    H2("4.11 Implementación de caché"),
    P("La caché se aplicó en tres niveles. En el borde, la CDN sirve los estáticos con hash sin tocar el origen. En la API, el tipo CachePublico de internal/httpapi/cache_publico.go guarda en memoria las lecturas públicas sin datos personales con un tiempo de vida y un número máximo de entradas: 2 s para el estado de una sala y 15 s para el orden de mérito publicado. Cada respuesta lleva un ETag calculado con SHA-256, y si el cliente envía If-None-Match coincidente se responde 304 Not Modified (Fielding et al., 2022). La cabecera X-Cache indica si la respuesta fue HIT o MISS."),
    P(f"En las pruebas de carga se contaron {f'{cache_total:,}'.replace(',', ' ')} respuestas servidas desde la caché de la API entre las consultas al mérito y a la sala, lo que evitó igual número de consultas a PostgreSQL."),
    H2("4.12 Integración y despliegue continuos"),
    P("El flujo CI de GitHub Actions se ejecuta en cada push y pull request con cinco trabajos: backend (pruebas con testcontainers, puerta de cobertura de 90 %, govulncheck y gosec), secretos (gitleaks sobre todo el historial), frontend (verificación del sistema de diseño, Vitest con cobertura, npm audit y Playwright con axe en tres temas y dos anchos), visual (regresión visual en la imagen oficial de Playwright) y zap (análisis pasivo con OWASP ZAP). Cualquier fallo bloquea la integración (Fowler, 2024)."),
    P("El flujo CD se ejecuta con cada push a main: compila la SPA y la publica en Cloudflare con wrangler deploy, y compila el binario estático de la API para Linux y lo copia por SSH a las tres VM, donde reemplaza el proceso en ejecución (Humble y Farley, 2010). Los secretos de despliegue viven en GitHub Secrets y los pasos se omiten si no están configurados."),
    H2("4.13 Pruebas de carga con k6"),
]

if reto:
    cuerpo.append(P(f"En una primera ejecución de humo sin la cabecera de prueba, el 100 % de las {int(m(reto, 'http_reqs', 'count'))} peticiones recibió el reto de Cloudflare (respuesta 403 con la cabecera Cf-Mitigated: challenge) en un promedio de {coma(m(reto, 'http_req_duration', 'avg'))} ms. Esto confirmó que la protección contra bots del borde frena el tráfico automatizado antes de que llegue a Oracle Cloud; las mediciones siguientes se hicieron con la excepción temporal descrita en el capítulo III."))

cuerpo += [
    P(f"La Tabla 6 resume los cuatro escenarios. En conjunto se enviaron {f'{total_pet:,}'.replace(',', ' ')} peticiones al dominio. La carga promedio {frase_esc('carga', c)}. El escenario de pico {frase_esc('pico', p)}. El escenario de estrés {frase_esc('estrés', s)}."),
    T("Resultados globales de k6 por escenario",
      ["Escenario", "VU máx.", "Peticiones", "Pet./s", "Prom. (ms)", "p95 (ms)", "p99 (ms)", "Errores", "Checks"],
      filas_resumen,
      "Mediciones de k6 contra https://adjudicacionserums.site desde Ayacucho, Perú, el 17 de diciembre de 2026. VU: usuarios virtuales. El pico corresponde a su segunda ejecución, con desglose por código de estado. Los resúmenes completos están en deploy/k6/resultados."),
    P("La Tabla 7 y la Figura 9 desglosan el percentil 95 por recurso. Los recursos de la CDN responden más rápido porque se sirven desde el nodo de Cloudflare más cercano, mientras que las rutas de la API suman el viaje por el VPC Service hasta Bogotá. La Figura 10 compara el rendimiento alcanzado y los usuarios simultáneos de cada escenario."),
    T("Percentil 95 por recurso y escenario (ms)",
      ["Recurso"] + [NOMBRE[e] for e in datos], filas_rec,
      "La API sin sesión responde 401 en /api/v1/me, respuesta esperada que se contó como correcta."),
    F("Percentil 95 del tiempo de respuesta por recurso", "k6-p95.png",
      "Las barras comparan el p95 de cada recurso en los cuatro escenarios; las líneas punteadas marcan los umbrales de 1 000 ms para la CDN y 1 500 ms para la API."),
    F("Rendimiento y usuarios virtuales por escenario", "k6-rendimiento.png",
      "Las barras muestran las peticiones por segundo alcanzadas y la línea, el máximo de usuarios virtuales simultáneos de cada escenario."),
    P("Se cumplieron todos los umbrales en " + y_lista([NOMBRE[e].lower() for e, ok in umbrales_ok.items() if ok])
      + (". " if all(umbrales_ok.values()) else f"; en {y_lista([NOMBRE[e].lower() for e, ok in umbrales_ok.items() if not ok])} no se cumplieron los de errores ni el p95 global. ")
      + (f"En el estrés, el recurso más lento fue {pe} con un p95 de {coma(pv)} ms. " if s else "")
      + "Las pruebas midieron la ruta pública de lectura; el tiempo de confirmación de una adjudicación autenticada (RNF-03) y los 4 000 espectadores SSE (RNF-02) se verificaron en las pruebas de integración descritas en la sección 4.5."),
    P(f"El análisis de los escenarios de pico y estrés mostró dos causas ajenas a los servidores. La primera fue el ancho de banda de la máquina de prueba: cada iteración descarga el paquete JavaScript de 506 KB, y con 200 a 250 usuarios virtuales k6 recibió en promedio {coma(m(p, 'data_received', 'rate') / 1e6) if p else '-'} MB/s en el pico y {coma(m(s, 'data_received', 'rate') / 1e6) if s else '-'} MB/s en el estrés, el límite práctico de su conexión doméstica. Por eso el p95 del estático subió a {coma(rec(p, 'estatico', 'p(95)') / 1000) if p else '-'} s en el pico, mientras la API, el mérito y la sala se mantuvieron entre {coma(min(rec(p, x, 'p(95)') for x in ('api', 'merito', 'sala'))) if p else '-'} y {coma(max(rec(p, x, 'p(95)') for x in ('api', 'merito', 'sala'))) if p else '-'} ms."),
    P(f"La segunda causa fue el límite de peticiones por IP. Todo el tráfico de k6 sale de una sola dirección pública y la API admite 30 peticiones por segundo por IP (RNF-19). Para confirmarlo, el escenario de pico se repitió con un contador por código de estado: los {int(m(p, 'estado_inesperado', 'count') or 0) if p else 0} errores fueron respuestas 429 Too Many Requests del limitador, sin ningún 5xx ni tiempo de espera del origen. El sistema rechazó el exceso de forma controlada en lugar de degradarse, que es el comportamiento exigido; con usuarios reales, cada uno con su propia IP, ese límite no se alcanza. En el estrés, ejecutado antes de añadir el contador, la tasa de errores fue de {coma(m(s, 'http_req_failed', 'rate') * 100, 3) if s else '-'} %, apenas sobre el umbral de 0,1 %."),
    H2("4.14 Código fuente y base de datos en GitHub"),
    P("El código fuente, las migraciones, las semillas de catálogos, los generadores de datos sintéticos, las especificaciones, los diagramas, los scripts de k6 y las evidencias se versionan en el repositorio https://github.com/Lybrawa/AdjudicacionSERUMS. La base de datos se reconstruye desde cero con go -C backend run ./cmd/migrate up, ./cmd/seed y ./cmd/gen-datos. Los archivos .env y las claves privadas están en .gitignore y gitleaks verifica en cada cambio que no se suban secretos (RNF-20)."),
    T("Cumplimiento de los criterios del trabajo final",
      ["N.°", "Criterio", "Evidencia en el proyecto"],
      [["1", "Problema y requerimientos", "Capítulo I; constitución y spec.md de 001 a 005"],
       ["2", "Análisis y diseño", "data-model.md, contratos OpenAPI, 24 migraciones"],
       ["3", "Arquitectura de alto y bajo nivel", "Figuras 1 a 3, ADR 0001, arquitectura_test.go"],
       ["4", "Desarrollo basado en SDD", "Spec Kit: 5 funcionalidades, 398 de 401 tareas"],
       ["5", "Pruebas unitarias e integración", "go test + testcontainers, Vitest; cobertura ≥ 90 %"],
       ["6", "Pruebas de extremo a extremo", "Playwright + axe en 3 temas y 2 anchos"],
       ["7", "Interfaz y experiencia de usuario", "Figma, prototipo navegable aprobado, sistema de diseño 002, WCAG 2.2 AA, regresión visual"],
       ["8", "Escalabilidad de frontend y backend", "SPA en CDN; API sin estado en 3 VM; LISTEN/NOTIFY"],
       ["9", "Escalabilidad de base de datos", "Patroni + etcd + HAProxy; failover en 24,35 s"],
       ["10", "Dominio, DNS y CDN", "adjudicacionserums.site en Cloudflare, Worker y Workers Assets"],
       ["11", "Caché", "CDN + CachePublico con TTL y ETag/304"],
       ["12", "CI/CD", ".github/workflows/ci.yml y cd.yml"],
       ["13", "Pruebas de carga k6", "deploy/k6/dominio.js; Tablas 6 y 7"],
       ["14", "Código y base de datos en GitHub", "Lybrawa/AdjudicacionSERUMS con migraciones y semillas"]],
      "Relación entre los criterios de evaluación y las secciones del informe."),
]

conclusiones = [
    {"tipo": "seccion", "titulo": "Conclusiones"},
    L("Se identificaron los requisitos del sistema a partir de la normativa SERUMS y se formalizaron en una constitución con 7 principios y 22 requisitos no funcionales medibles, además de las especificaciones de cinco funcionalidades.",
      "Se definió una arquitectura de alto nivel que combina el borde de Cloudflare (DNS, WAF, Worker, CDN) con tres VM gratuitas de Oracle Cloud, y una arquitectura de bajo nivel con Clean Architecture por módulo cuya regla de dependencias se verifica automáticamente en cada integración.",
      "Se desarrolló el sistema con SDD mediante Spec Kit y se completaron 398 de las 401 tareas planificadas, con trazabilidad desde la especificación hasta la evidencia.",
      f"Se verificó el sistema con pruebas automáticas que superan el 90 % de cobertura por paquete y con pruebas de carga k6 contra el dominio público; en la carga promedio se obtuvo un p95 de {coma(m(c, 'http_req_duration', 'p(95)')) if c else '-'} ms con {coma(m(c, 'http_req_failed', 'rate') * 100, 3) if c else '-'} % de errores, y en el pico y el estrés la API mantuvo su p95 cerca de 1 s, con errores que correspondieron al limitador de peticiones por IP.",
      "Se configuraron el dominio, el DNS, la CDN, la caché con ETag y los flujos de CI y CD, y la base de datos recuperó el servicio en 24,35 s ante la caída del primario sin pérdida de datos, todo con un costo de infraestructura de USD 0."),
    {"tipo": "seccion", "titulo": "Recomendaciones"},
    L("Ejecutar las pruebas de pico y estrés desde varias máquinas o con k6 Cloud, para repartir el ancho de banda y las IP de origen y medir la capacidad real del borde y de la API.",
      "Ejecutar una prueba k6 con sesiones autenticadas y conexiones SSE desde varias regiones del Perú para medir de punta a punta la confirmación de la adjudicación y la difusión en vivo con 4 000 participantes.",
      "Añadir al flujo CD un paso de verificación de salud tras el despliegue y un despliegue escalonado VM por VM, para no detener las tres instancias a la vez.",
      "Automatizar la creación y el borrado de la regla temporal de Cloudflare dentro del propio flujo de prueba de carga, para que la excepción nunca quede activa por olvido.",
      "Distribuir los nodos de base de datos en cuentas o regiones distintas antes de un uso real, ya que las tres VM comparten cuenta y región.",
      "Sustituir la firma no cualificada de las actas por un certificado de la infraestructura oficial de firma digital antes de pasar a producción."),
]

referencias = [
    "Diario Oficial El Peruano. (2026, 8 de septiembre). *Minsa publica Programa de Adjudicación de Plazas Remuneradas del Serums 2026-II*. https://elperuano.pe/noticia/304314-minsa-publica-programa-de-adjudicacion-de-plazas-remuneradas-del-serums-2026-ii",
    "Dirección de Redes Integradas de Salud Lima Centro. (2020). *Adjudicación virtual del proceso SERUMS 2020-2: Cartilla informativa*. https://cdn.www.gob.pe/uploads/document/file/7590669/6441291-adjudicacion-virtual-del-proceso-serums-2020-2.pdf",
    "Bass, L., Clements, P. y Kazman, R. (2021). *Software architecture in practice* (4.ª ed.). Addison-Wesley.",
    "Brown, S. (s. f.). *The C4 model for visualising software architecture*. https://c4model.com/",
    "Cloudflare. (s. f.-a). *Configuration Rules*. Cloudflare Rules docs. https://developers.cloudflare.com/rules/configuration-rules/",
    "Cloudflare. (s. f.-b). *Limits*. Cloudflare Workers docs. https://developers.cloudflare.com/workers/platform/limits/",
    "Cloudflare. (s. f.-c). *Static Assets*. Cloudflare Workers docs. https://developers.cloudflare.com/workers/static-assets/",
    "Cohn, M. (2009). *Succeeding with agile: Software development using Scrum*. Addison-Wesley.",
    "Fielding, R., Nottingham, M. y Reschke, J. (Eds.). (2022). *HTTP caching* (RFC 9111). Internet Engineering Task Force. https://doi.org/10.17487/RFC9111",
    "Fowler, M. (2024, 18 de enero). *Continuous integration*. martinfowler.com. https://martinfowler.com/articles/continuousIntegration.html",
    "GitHub. (s. f.). *Spec Kit* [Repositorio]. GitHub. https://github.com/github/spec-kit",
    "Grafana Labs. (s. f.). *Load test types*. Grafana k6 documentation. https://grafana.com/docs/k6/latest/testing-guides/test-types/",
    "Humble, J. y Farley, D. (2010). *Continuous delivery: Reliable software releases through build, test, and deployment automation*. Addison-Wesley.",
    "Martin, R. C. (2017). *Clean architecture: A craftsman's guide to software structure and design*. Prentice Hall.",
    "Ministerio de Salud. (1997). *Decreto Supremo N.° 005-97-SA: Aprueban el Reglamento de la Ley N.° 23330, Ley del Servicio Rural y Urbano Marginal de Salud (SERUMS)* (con modificaciones). https://www.gob.pe/institucion/minsa/normas-legales/256674-005-97-sa",
    "Nottingham, M., Wilde, E. y Dalal, S. (2023). *Problem details for HTTP APIs* (RFC 9457). Internet Engineering Task Force. https://doi.org/10.17487/RFC9457",
    "OWASP Foundation. (2021). *OWASP Top 10:2021*. https://top10.owasp.org/2021/",
    "Patroni contributors. (s. f.). *Patroni: A template for PostgreSQL HA with ZooKeeper, etcd or Consul*. https://patroni.readthedocs.io/en/latest/",
    "PostgreSQL Global Development Group. (s. f.). *Log-shipping standby servers: Synchronous replication*. PostgreSQL 17 documentation. https://www.postgresql.org/docs/17/warm-standby.html#SYNCHRONOUS-REPLICATION",
    "World Wide Web Consortium. (2024). *Web Content Accessibility Guidelines (WCAG) 2.2*. https://www.w3.org/TR/WCAG22/",
]

script_k6 = open(os.path.join(AQUI, "..", "deploy", "k6", "dominio.js"), encoding="utf-8").read()
inicio = script_k6.index("const ESCENARIOS")
fin = script_k6.index("http.setResponseCallback")
anexos = [
    {"tipo": "seccion", "titulo": "Anexos"},
    H2("Anexo A. Escenarios y umbrales del script k6"),
    P("Fragmento de deploy/k6/dominio.js con la definición de los escenarios y de los umbrales de aceptación."),
    {"tipo": "codigo", "texto": script_k6[inicio:fin].strip()},
    H2("Anexo B. Comandos de ejecución"),
    {"tipo": "codigo", "texto": "docker run --rm -v \"$PWD/deploy/k6:/k6\" -e ESCENARIO=carga \\\n  -e CABECERA_PRUEBA=<secreto> -e PROCESO_ID=<uuid> -e SALA_ID=<uuid> \\\n  grafana/k6 run /k6/dominio.js\n\ncf rulesets entrypoint update http_config_settings --zone adjudicacionserums.site \\\n  --rules @regla-config.json     # crea la excepción temporal\ncf rulesets delete <id-del-ruleset> --zone adjudicacionserums.site --force   # la elimina al terminar"},
]

contenido = {
    "tipo": "trabajo_final",
    "portada": {
        "titulo": "Sistema de adjudicación de plazas SERUMS con alta disponibilidad y costo USD 0",
        "subtitulo": "Informe final del proyecto de Arquitectura de Software",
        "asignatura": "IS-488 Arquitectura de Software",
        "docente": "Richard Zapata Casaverde",
        "integrantes": ["Arce Gutiérrez, Rogger Jhoseft"],
        "fecha": "2026",
    },
    "resumen": {
        "texto": (
            "Se diseñó, implementó y desplegó un sistema web de adjudicación de plazas del Servicio Rural y Urbano Marginal de Salud (SERUMS) en el dominio adjudicacionserums.site. El sistema cubre la preparación del proceso, la oferta de plazas, el padrón, la inscripción con revisión documental, el orden de mérito con sorteo verificable y la sala de adjudicación en tiempo real con actas y control posterior.\n\n"
            "Se aplicó desarrollo dirigido por especificaciones con Spec Kit en cinco funcionalidades. La arquitectura de alto nivel combina el borde de Cloudflare (DNS, WAF, Worker y CDN) con una API Go sin estado replicada en tres máquinas virtuales gratuitas de Oracle Cloud y un clúster PostgreSQL 17 con Patroni; la de bajo nivel aplica Clean Architecture por módulo con una regla de dependencias verificada automáticamente.\n\n"
            f"Las pruebas automáticas superaron el 90 % de cobertura por paquete y el clúster recuperó la escritura en 24,35 s tras la caída del primario sin pérdida de datos. Las pruebas de carga con k6 contra el dominio enviaron {f'{total_pet:,}'.replace(',', ' ')} peticiones en cuatro escenarios; en la carga promedio el p95 fue de {coma(m(c, 'http_req_duration', 'p(95)')) if c else '-'} ms con {coma(m(c, 'http_req_failed', 'rate') * 100, 3) if c else '-'} % de errores, con un costo de infraestructura de USD 0."
        ),
        "palabras_clave": ["arquitectura de software", "Clean Architecture", "alta disponibilidad", "k6", "Cloudflare", "SERUMS"],
    },
    "indices": True,
    "cuerpo": cuerpo + conclusiones,
    "referencias": referencias,
    "anexos": anexos,
}
import re
texto = json.dumps(contenido, ensure_ascii=False, indent=1)
texto = re.sub(r"(\d) (%|ms\b|s\b|MB/s|KB|bytes)", "\\1\u00a0\\2", texto)
open(os.path.join(AQUI, "contenido.json"), "w", encoding="utf-8").write(texto)
print("escenarios:", list(datos), "reto:", bool(reto), "peticiones:", total_pet, "umbrales:", umbrales_ok)
