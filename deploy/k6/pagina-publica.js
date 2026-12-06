// Prueba de carga de la página pública de huellas (SC-017, T164).
//
// 50 peticiones por segundo durante 5 minutos, repartidas entre la portada y el JSON de un proceso,
// mientras en paralelo se sube un padrón de 40 000 registros a la API (T165). Se ejecuta contra la
// página desplegada en Cloudflare Pages (deploy/pagina-publica.md), nunca contra la API.
//
// Uso:
//   k6 run -e URL_PAGINA=https://<proyecto>.pages.dev -e PROCESO=2026-II deploy/k6/pagina-publica.js
//
// Criterio: p95 < 2 s y menos de 0,1 % de errores. k6 termina con código distinto de 0 si no se
// cumple algún umbral.
import http from 'k6/http';
import { check } from 'k6';

const URL_PAGINA = (__ENV.URL_PAGINA || '').replace(/\/+$/, '');
const PROCESO = __ENV.PROCESO || '2026-II';

if (!URL_PAGINA) {
  throw new Error('Defina URL_PAGINA, por ejemplo -e URL_PAGINA=https://<proyecto>.pages.dev');
}
if (!/^\d{4}-(I|II)$/.test(PROCESO)) {
  throw new Error('PROCESO debe tener la forma <anio>-<periodo>, por ejemplo 2026-II');
}

export const options = {
  scenarios: {
    pagina_publica: {
      executor: 'constant-arrival-rate',
      rate: 50,
      timeUnit: '1s',
      duration: '5m',
      preAllocatedVUs: 50,
      maxVUs: 200,
    },
  },
  thresholds: {
    http_req_duration: ['p(95)<2000'],
    http_req_failed: ['rate<0.001'],
    'http_req_duration{recurso:portada}': ['p(95)<2000'],
    'http_req_duration{recurso:proceso}': ['p(95)<2000'],
  },
  summaryTrendStats: ['avg', 'min', 'med', 'p(90)', 'p(95)', 'p(99)', 'max'],
};

// Mitad portada, mitad JSON del proceso: es lo que pide quien consulta las huellas. La portada se
// pide en "/" porque Cloudflare Pages redirige /index.html a "/" con un 308.
export default function () {
  if (__ITER % 2 === 0) {
    const r = http.get(`${URL_PAGINA}/`, { tags: { recurso: 'portada' } });
    check(r, {
      'portada 200': (x) => x.status === 200,
      'portada con CSP': (x) => !!x.headers['Content-Security-Policy'],
    });
  } else {
    const r = http.get(`${URL_PAGINA}/procesos/${PROCESO}.json`, { tags: { recurso: 'proceso' } });
    check(r, {
      'proceso 200': (x) => x.status === 200,
      'proceso es JSON': (x) => {
        try {
          return Array.isArray(x.json());
        } catch {
          return false;
        }
      },
    });
  }
}
