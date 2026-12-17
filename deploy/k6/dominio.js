// Pruebas de carga contra el dominio público https://adjudicacionserums.site (criterio 13).
//
// Recorre la ruta real de producción: Cloudflare (DNS + CDN + Worker) → SPA desde Workers Assets,
// y /api/* y /realms/* por el VPC Service hacia las 3 VM de OCI (API Go, Keycloak).
//
// Escenarios (ESCENARIO=humo | carga | pico | estres):
//   humo    1 usuario, 30 s: comprueba que todo responde antes de cargar.
//   carga   rampa hasta 50 usuarios virtuales y meseta de 3 min (uso normal de consulta).
//   pico    salto brusco de 10 a 200 usuarios (apertura de la sala / publicación del mérito).
//   estres  rampa escalonada hasta 250 usuarios para ver dónde se degrada.
//
// Recursos pedidos en cada iteración (mezcla de un postulante que consulta):
//   portada  GET /                      SPA servida desde el CDN
//   estatico GET /assets/<js>           paquete JS con hash, inmutable en el CDN
//   api      GET /api/v1/me             API Go en OCI (sin sesión responde 401: se cuenta como éxito)
//   merito   GET /api/v1/publico/procesos/{PROCESO_ID}/merito   (opcional, caché 15 s + ETag)
//   sala     GET /api/v1/publico/salas/{SALA_ID}/estado         (opcional, caché 2 s + ETag)
//
// Uso con Docker (no hace falta instalar k6):
//   docker run --rm -v "$PWD/deploy/k6:/k6" -e ESCENARIO=humo grafana/k6 run /k6/dominio.js
//
// Cloudflare aplica un reto anti-bot a los clientes automatizados. Para medir la aplicación y no el
// reto, el dueño del dominio crea una regla WAF temporal «Skip» que se cumple cuando llega la cabecera
// X-Prueba-Carga con un valor secreto, y la pasa con -e CABECERA_PRUEBA=<secreto>. Al terminar la
// prueba, la regla se borra. Sin esa cabecera, el resultado mide el reto (403), no la aplicación.
//
// Límite USD 0: el plan gratuito de Workers admite 100 000 invocaciones por día. Los estáticos de
// Workers Assets no invocan el Worker; solo /api/* y /realms/* cuentan. Los tres escenarios juntos
// quedan por debajo de ~60 000 invocaciones.
import http from 'k6/http';
import { check, group, sleep } from 'k6';
import { Counter, Rate } from 'k6/metrics';

const BASE = (__ENV.BASE_URL || 'https://adjudicacionserums.site').replace(/\/+$/, '');
const ESCENARIO = __ENV.ESCENARIO || 'humo';
const PROCESO_ID = __ENV.PROCESO_ID || '';
const SALA_ID = __ENV.SALA_ID || '';
const SALIDA = __ENV.SALIDA || '/k6/resultados';

const cabeceras = { 'User-Agent': 'serums-k6/1.0 (prueba de carga academica)' };
if (__ENV.CABECERA_PRUEBA) cabeceras['X-Prueba-Carga'] = __ENV.CABECERA_PRUEBA;

const retoCloudflare = new Rate('reto_cloudflare');
const aciertosCache = new Counter('cache_hit');
const estadosFallidos = new Counter('estado_inesperado');

const ESCENARIOS = {
  humo: { executor: 'constant-vus', vus: 1, duration: '30s' },
  carga: {
    executor: 'ramping-vus',
    startVUs: 0,
    stages: [
      { duration: '1m', target: 50 },
      { duration: '3m', target: 50 },
      { duration: '30s', target: 0 },
    ],
    gracefulRampDown: '10s',
  },
  pico: {
    executor: 'ramping-vus',
    startVUs: 10,
    stages: [
      { duration: '30s', target: 10 },
      { duration: '10s', target: 200 },
      { duration: '1m', target: 200 },
      { duration: '10s', target: 10 },
      { duration: '30s', target: 10 },
    ],
    gracefulRampDown: '10s',
  },
  estres: {
    executor: 'ramping-vus',
    startVUs: 0,
    stages: [
      { duration: '45s', target: 50 },
      { duration: '45s', target: 100 },
      { duration: '45s', target: 175 },
      { duration: '45s', target: 250 },
      { duration: '30s', target: 0 },
    ],
    gracefulRampDown: '10s',
  },
};

if (!ESCENARIOS[ESCENARIO]) {
  throw new Error(`ESCENARIO debe ser uno de: ${Object.keys(ESCENARIOS).join(', ')}`);
}

export const options = {
  scenarios: { [ESCENARIO]: ESCENARIOS[ESCENARIO] },
  // Umbrales del proyecto: RNF-07 (< 0,1 % de errores) y SC-017 (p95 < 2 s en lo público).
  thresholds: {
    http_req_failed: ['rate<0.001'],
    http_req_duration: ['p(95)<2000'],
    'http_req_duration{recurso:portada}': ['p(95)<1000'],
    'http_req_duration{recurso:estatico}': ['p(95)<1000'],
    'http_req_duration{recurso:api}': ['p(95)<1500'],
    'http_req_duration{recurso:merito}': ['p(95)<1500'],
    'http_req_duration{recurso:sala}': ['p(95)<1500'],
    checks: ['rate>0.999'],
    // Solo para desglosar en el resumen los códigos inesperados (siempre se cumplen).
    ...Object.fromEntries(
      ['0', '403', '404', '429', '500', '502', '503', '504', '520', '522', '524', '530'].map((c) => [
        `estado_inesperado{estado:${c}}`,
        ['count>=0'],
      ]),
    ),
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
  // 401 de /api/v1/me sin sesión es la respuesta correcta: no es un fallo.
  noConnectionReuse: false,
};

http.setResponseCallback(http.expectedStatuses({ min: 200, max: 399 }, 401));

// Descubre un recurso estático con hash a partir del HTML de la portada.
export function setup() {
  const r = http.get(`${BASE}/`, { headers: cabeceras });
  const m = r.body && r.body.match(/\/assets\/[^"']+\.js/);
  return { estatico: m ? m[0] : null, retoInicial: r.headers['Cf-Mitigated'] === 'challenge' };
}

function marcarReto(r, esperado = 200) {
  retoCloudflare.add(r.headers['Cf-Mitigated'] === 'challenge');
  if (r.status !== esperado) estadosFallidos.add(1, { estado: String(r.status) });
}

export default function (datos) {
  group('portada', () => {
    const r = http.get(`${BASE}/`, { headers: cabeceras, tags: { recurso: 'portada' } });
    marcarReto(r);
    check(r, {
      'portada 200': (x) => x.status === 200,
      'portada es la SPA': (x) => typeof x.body === 'string' && x.body.includes('<div id="root"'),
    });
  });

  if (datos.estatico) {
    group('estatico', () => {
      const r = http.get(`${BASE}${datos.estatico}`, { headers: cabeceras, tags: { recurso: 'estatico' } });
      marcarReto(r);
      check(r, { 'estatico 200': (x) => x.status === 200 });
    });
  }

  group('api', () => {
    const r = http.get(`${BASE}/api/v1/me`, { headers: cabeceras, tags: { recurso: 'api' } });
    marcarReto(r, 401);
    check(r, { 'api responde 401 sin sesion': (x) => x.status === 401 });
  });

  if (PROCESO_ID) {
    group('merito', () => {
      const r = http.get(`${BASE}/api/v1/publico/procesos/${PROCESO_ID}/merito`, {
        headers: cabeceras,
        tags: { recurso: 'merito' },
      });
      marcarReto(r);
      if (r.headers['X-Cache'] === 'HIT') aciertosCache.add(1);
      check(r, { 'merito 200': (x) => x.status === 200 });
    });
  }

  if (SALA_ID) {
    group('sala', () => {
      const r = http.get(`${BASE}/api/v1/publico/salas/${SALA_ID}/estado`, {
        headers: cabeceras,
        tags: { recurso: 'sala' },
      });
      marcarReto(r);
      if (r.headers['X-Cache'] === 'HIT') aciertosCache.add(1);
      check(r, { 'sala 200': (x) => x.status === 200 });
    });
  }

  // Tiempo de lectura de un usuario real entre consultas.
  sleep(1 + Math.random() * 2);
}

export function handleSummary(data) {
  const sello = new Date().toISOString().replace(/[:.]/g, '-');
  return {
    [`${SALIDA}/${ESCENARIO}-${sello}.json`]: JSON.stringify(data, null, 2),
    stdout: textoResumen(data),
  };
}

function textoResumen(data) {
  const m = data.metrics;
  const ms = (v) => (v === undefined ? '-' : `${v.toFixed(1)} ms`);
  const linea = (nombre, met) =>
    met
      ? `${nombre.padEnd(28)} avg ${ms(met.values.avg)} | p90 ${ms(met.values['p(90)'])} | p95 ${ms(
          met.values['p(95)'],
        )} | p99 ${ms(met.values['p(99)'])} | max ${ms(met.values.max)}`
      : `${nombre.padEnd(28)} sin datos`;
  const salida = [
    `\n=== SERUMS k6 · escenario ${ESCENARIO} · ${BASE} ===`,
    `peticiones            ${m.http_reqs.values.count} (${m.http_reqs.values.rate.toFixed(2)}/s)`,
    `iteraciones           ${m.iterations ? m.iterations.values.count : 0}`,
    `usuarios máx          ${m.vus_max ? m.vus_max.values.max : '-'}`,
    `errores HTTP          ${(m.http_req_failed.values.rate * 100).toFixed(3)} %`,
    `checks aprobados      ${(m.checks.values.rate * 100).toFixed(3)} %`,
    `reto Cloudflare       ${m.reto_cloudflare ? (m.reto_cloudflare.values.rate * 100).toFixed(2) : '0'} %`,
    `aciertos de caché     ${m.cache_hit ? m.cache_hit.values.count : 0}`,
    `estados inesperados   ${m.estado_inesperado ? m.estado_inesperado.values.count : 0}`,
    linea('duración (todas)', m.http_req_duration),
  ];
  for (const k of Object.keys(m).filter((k) => k.startsWith('http_req_duration{recurso:'))) {
    salida.push(linea(k.replace('http_req_duration', ''), m[k]));
  }
  for (const k of Object.keys(m).filter((k) => k.startsWith('estado_inesperado{') && m[k].values.count > 0)) {
    salida.push(`  ${k}: ${m[k].values.count}`);
  }
  salida.push('umbrales:');
  for (const [k, v] of Object.entries(m)) {
    if (v.thresholds && !k.startsWith('estado_inesperado')) {
      for (const [t, r] of Object.entries(v.thresholds)) salida.push(`  ${r.ok ? 'OK  ' : 'FALLA'} ${k} ${t}`);
    }
  }
  return salida.join('\n') + '\n';
}
