/*
 * SC-010 (T103, T104): tiempo hasta el contenido principal (LCP) medido con Lighthouse.
 *
 *  personal  → tablero y oferta con 10 Mbps y 40 ms (escritorio). Necesita la web de producción
 *              (`npm run build && npx vite preview --port 4173`) y la API de pruebas en :8080.
 *  acceso    → acceso de Keycloak (tema «sigap») con el perfil Slow 4G de Lighthouse. Necesita
 *              Keycloak en :8081 (deploy/docker-compose.dev.yml).
 *
 * Uso: node scripts/medir-carga.mjs personal|acceso [veces=3]. Imprime la mediana de cada pantalla.
 * Lighthouse no es dependencia del proyecto: se ejecuta con npx en la versión fijada abajo.
 */
import { execSync } from 'node:child_process';
import { existsSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { chromium } from '@playwright/test';

const LIGHTHOUSE = 'lighthouse@13.8.0';
const WEB = process.env.WEB_URL ?? 'http://localhost:4173';
const API = 'http://127.0.0.1:8080/api/v1';
const KC = process.env.KC_URL ?? 'http://localhost:8081';
const [modo = 'personal', vecesTexto = '3'] = process.argv.slice(2);
const veces = Number(vecesTexto);
const dir = mkdtempSync(path.join(tmpdir(), 'medir-carga-'));
let ultimoElemento = '';
let ultimaCarga = [];
const npx = 'npx';

function lighthouse(url, banderas, chrome = '') {
  const salida = path.join(dir, 'informe.json');
  const args = ['--yes', LIGHTHOUSE, url, '--quiet', '--only-categories=performance', '--output=json', `--output-path=${salida}`, `--chrome-flags=--headless=new ${chrome}`.trim(), ...banderas];
  // Entre comillas: la URL lleva «&», que el shell de Windows tomaría como separador.
  rmSync(salida, { force: true });
  try {
    execSync(`${npx} ${args.map((a) => `"${a}"`).join(" ")}`, { stdio: process.env.MEDIR_DETALLE ? 'inherit' : 'ignore', env: { ...process.env, CHROME_PATH: chromium.executablePath() } });
  } catch (e) {
    // En Windows Lighthouse puede salir con error al borrar el perfil temporal de Chrome, ya escrito el informe.
    if (!existsSync(salida)) throw e;
  }
  const r = JSON.parse(readFileSync(salida, 'utf8'));
  const nodo = r.audits['lcp-breakdown-insight']?.details?.items?.find((i) => i.type === 'node');
  ultimoElemento = nodo ? `${nodo.selector} «${(nodo.nodeLabel ?? '').replace(/\s+/g, ' ').slice(0, 50)}»` : '?';
  // «load» espera también las imágenes (SC-010: «incluidas sus imágenes»).
  ultimaCarga.push(r.audits.metrics.details.items[0].observedLoad / 1000);
  return r.audits['largest-contentful-paint'].numericValue / 1000;
}

const mediana = (xs) => [...xs].sort((a, b) => a - b)[Math.floor(xs.length / 2)];

async function sesion(usuario) {
  const r = await fetch(`${API}/e2e/sesion`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ usuario }) });
  if (!r.ok) throw new Error(`sesión de prueba: ${r.status}`);
  const { nombre, valor } = await r.json();
  return `${nombre}=${valor}`;
}

/** Proceso 2026-II con la oferta válida cargada, para que la oferta tenga contenido que mostrar. */
async function prepararOferta(cookie) {
  const p = await fetch(`${API}/e2e/proceso-configurado`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ anio: 2026, periodo: 'II' }) });
  if (!p.ok) throw new Error(`proceso: ${await p.text()}`);
  const { id } = await p.json();
  const datos = path.resolve(import.meta.dirname, '../../backend/testdata/generados/e2e');
  const esperado = JSON.parse(readFileSync(path.join(datos, 'esperado.json'), 'utf8'));
  const me = await fetch(`${API}/me`, { headers: { Cookie: cookie } });
  const csrf = me.headers.get('x-csrf-token') ?? '';
  const proc = await (await fetch(`${API}/procesos/${id}`, { headers: { Cookie: cookie } })).json();
  const archivo = path.join(datos, esperado.archivos.oferta_valida);
  const form = new FormData();
  form.append('archivo', new Blob([readFileSync(archivo)]), path.basename(archivo));
  const r = await fetch(`${API}/procesos/${id}/oferta/cargas`, {
    method: 'POST',
    headers: { Cookie: cookie, 'X-CSRF-Token': csrf, 'If-Match': String(proc.version) },
    body: form,
  });
  if (r.status >= 300) throw new Error(`oferta: ${r.status} ${await r.text()}`);
}

const resultados = [];
if (modo === 'personal') {
  const cookie = await sesion('admin1');
  await prepararOferta(cookie);
  const cabeceras = path.join(dir, 'cabeceras.json');
  writeFileSync(cabeceras, JSON.stringify({ Cookie: cookie }));
  const escritorio = [
    '--preset=desktop',
    '--throttling-method=devtools',
    '--throttling.requestLatencyMs=40',
    '--throttling.downloadThroughputKbps=10240',
    '--throttling.uploadThroughputKbps=10240',
    '--throttling.cpuSlowdownMultiplier=1',
    `--extra-headers=${cabeceras}`,
  ];
  for (const [nombre, ruta] of [['tablero', '/tablero'], ['oferta', '/oferta']]) {
    ultimaCarga = [];
    const t = Array.from({ length: veces }, () => lighthouse(WEB + ruta, escritorio));
    resultados.push({ pantalla: nombre, perfil: '10 Mbps, 40 ms', limite: 2, mediciones: t, elemento: ultimoElemento, carga: ultimaCarga });
  }
} else {
  // PKCE fijo: basta para que Keycloak dibuje la pantalla de acceso.
  const url = `${KC}/realms/serums-dev/protocol/openid-connect/auth?client_id=serums-bff&response_type=code&scope=openid&redirect_uri=http%3A%2F%2Flocalhost%3A5173%2Fapi%2Fv1%2Fauth%2Fcallback&code_challenge_method=S256&code_challenge=E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM`;
  // Perfil «Slow 4G» de Lighthouse (150 ms × 3,75 de latencia, 1,6 Mbps × 0,9, CPU × 4), aplicado de
  // verdad con DevTools y no simulado: así el «load» con las imágenes también queda limitado.
  const lento4g = [
    '--form-factor=mobile',
    '--throttling-method=devtools',
    '--throttling.requestLatencyMs=562.5',
    '--throttling.downloadThroughputKbps=1474.56',
    '--throttling.uploadThroughputKbps=675',
    '--throttling.cpuSlowdownMultiplier=4',
  ];
  // Día y noche: cada tema tiene su póster (la primera visita sigue la preferencia del sistema).
  for (const [nombre, esquema] of [['día', 1], ['noche', 0]]) {
    ultimaCarga = [];
    const t = Array.from({ length: veces }, () => lighthouse(url, lento4g, `--blink-settings=preferredColorScheme=${esquema}`));
    resultados.push({ pantalla: `acceso (Keycloak, ${nombre})`, perfil: 'Slow 4G', limite: 3, mediciones: t, elemento: ultimoElemento, carga: ultimaCarga });
  }
}

for (const r of resultados) {
  const m = mediana(r.mediciones);
  console.log(`${r.pantalla}: LCP mediana ${m.toFixed(2)} s (${r.mediciones.map((x) => x.toFixed(2)).join(', ')}) · ${r.perfil} · límite ${r.limite} s · ${m < r.limite ? 'cumple' : 'NO cumple'}\n  elemento LCP: ${r.elemento}\n  load con imágenes: mediana ${mediana(r.carga).toFixed(2)} s (${r.carga.map((x) => x.toFixed(2)).join(', ')})`);
}
