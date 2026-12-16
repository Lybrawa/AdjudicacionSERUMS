import { expect, test, type Locator, type Page } from '@playwright/test';
import { abrir, archivo, esperado, llenarConfiguracion, pedirApi, sinViolaciones } from './apoyo';
import { nombreCodigo } from '../../src/features/oferta/nombres';

// Escenarios 1 a 20 del quickstart: preparación de un proceso hasta "Listo para convocar".
test.describe.configure({ mode: 'serial' });

let urlProceso = '';
const procesoId = () => urlProceso.split('/').pop()!;

/** Sube un archivo de oferta con el formulario de carga. */
async function subirOferta(page: Page, clave: string) {
  await page.getByLabel('Archivo de oferta').setInputFiles(archivo(clave));
  await page.getByRole('button', { name: 'Cargar oferta' }).click();
}

/** Sube un archivo de padrón, opcionalmente con el SHA-256 declarado. */
async function subirPadron(page: Page, clave: string, sha = '') {
  await page.getByLabel('Archivo de padrón').setInputFiles(archivo(clave));
  if (sha) await page.getByLabel('SHA-256 declarado (opcional)').fill(sha);
  await page.getByRole('button', { name: 'Cargar padrón' }).click();
}

/** Comprueba que la tabla de totales de la sección dada tiene, por cada clave, exactamente su cantidad. */
async function totalesIguales(seccion: Locator, titulo: string, valores: Record<string, number>) {
  const tabla = seccion.getByRole('table', { name: titulo }).first();
  for (const [clave, n] of Object.entries(valores)) {
    const fila = tabla.getByRole('row').filter({ has: seccion.page().getByRole('cell', { name: nombreCodigo(clave), exact: true }) });
    await expect(fila.getByRole('cell').last()).toHaveText(String(n));
  }
}

const seccion = (page: Page, nombre: string) => page.getByRole('region', { name: nombre });

/** 002: el alta va en el diálogo «Crear proceso» y el periodo en la lista del sistema de diseño. */
async function crearProceso(page: Page, anio: string, periodo: string) {
  await page.getByRole('button', { name: 'Nuevo proceso' }).click();
  const dialogo = page.getByRole('dialog', { name: 'Crear proceso' });
  await dialogo.getByLabel('Año').fill(anio);
  await dialogo.getByRole('combobox', { name: 'Periodo' }).click();
  await dialogo.getByRole('option', { name: periodo, exact: true }).click();
  await dialogo.getByRole('button', { name: 'Crear proceso' }).click();
}

test('1. admin1 crea el proceso 2026-II con sus reglas y su cronograma', async ({ page }) => {
  await abrir(page, 'admin1', '/procesos');
  await sinViolaciones(page, 'lista de procesos');
  await crearProceso(page, '2026', 'II');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('SERUMS 2026-II');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('En preparación');
  await expect(page.getByText('Proceso 2026-II creado')).toBeVisible();
  // 002 (FR-023a): al crear, la web abre el paso en curso; se guarda la dirección del proceso.
  urlProceso = new URL(page.url()).pathname.replace(/\/paso\/\d+$/, '');
  await sinViolaciones(page, 'detalle del proceso');

  await llenarConfiguracion(page);
  await page.getByRole('button', { name: 'Guardar versión 1' }).click();
  await expect(page.getByText('Versión vigente: 1 (completa).')).toBeVisible();
});

test('2. admin1 cambia tiempo_turno_segundos con un motivo', async ({ page }) => {
  // La configuración ya está completa: el proceso abre en el paso 2 y se vuelve al paso 1.
  await abrir(page, 'admin1', `${urlProceso}/paso/1`);
  await page.getByLabel('tiempo_turno_segundos', { exact: true }).fill('90');
  await page.getByLabel('Motivo del cambio').fill('Ajuste del tiempo de turno por la nueva sala');
  await page.getByRole('button', { name: 'Guardar versión 2' }).click();
  await expect(page.getByText('Versión vigente: 2 (completa).')).toBeVisible();
  // 002 (FR-023a): el historial está fuera de los pasos, en un enlace del encabezado.
  await page.getByRole('navigation', { name: 'Más del proceso' }).getByRole('link', { name: 'Historial' }).click();
  const historial = page.getByRole('table', { name: 'Versiones de la configuración' });
  await expect(historial.getByRole('row')).toHaveCount(3);
  await expect(historial).toContainText('Ajuste del tiempo de turno por la nueva sala');
});

test('3. admin1 no puede crear otra vez el proceso 2026-II', async ({ page }) => {
  await abrir(page, 'admin1', '/procesos');
  await crearProceso(page, '2026', 'II');
  await expect(page.getByRole('alert').filter({ hasText: 'PROCESO_DUPLICADO' })).toBeVisible();
  await sinViolaciones(page, 'rechazo al crear un proceso');
});

test('4. admin1 sube la oferta con errores: nada se incorpora y el reporte trae los errores sembrados', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await subirOferta(page, 'oferta_errores');
  const resultado = page.getByRole('region', { name: 'Resultado de la carga' });
  await expect(resultado.getByRole('alert')).toContainText('No se incorporó ninguna fila');
  await sinViolaciones(page, 'resultado de una carga con errores');
  const href = await resultado.getByRole('link', { name: /reporte de errores/ }).getAttribute('href');
  const reporte = await (await page.request.get(`${process.env.WEB_URL ?? 'http://localhost:5173'}${href}`)).text();
  // El reporte (fila, columna, valor, motivo) trae exactamente los errores sembrados.
  const lineas = reporte.replace(/^\uFEFF/, '').trim().split(/\r?\n/).slice(1);
  const sembrados = esperado().errores_oferta;
  expect(lineas).toHaveLength(sembrados.length);
  for (const e of sembrados) expect(lineas.some((l) => l.startsWith(`${e.fila},${e.columna},`))).toBe(true);
  await expect(page.getByText('El proceso aún no tiene oferta cargada.')).toBeVisible();
});

test('5. admin1 sube la oferta válida: queda en borrador con los totales esperados', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await subirOferta(page, 'oferta_valida');
  await expect(page.getByRole('region', { name: 'Resultado de la carga' }).getByRole('status')).toContainText('Carga aceptada');
  await totalesIguales(seccion(page, 'Paso 2 de 6: Oferta de plazas'), 'Plazas por profesión', esperado().oferta.por_profesion);
  await expect(page.getByRole('table', { name: 'Versiones de la oferta' })).toContainText('Borrador');
});

test('6. admin1 no puede aprobar la oferta que cargó', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await expect(page.getByRole('button', { name: 'Aprobar oferta' })).toHaveCount(0);
  const vigente = await (await pedirApi(page, 'GET', `/procesos/${procesoId()}/oferta`)).json();
  const r = await pedirApi(page, 'POST', `/procesos/${procesoId()}/oferta/versiones/${vigente.id}/aprobar`, { resolucion: 'RD 1' });
  expect(r.status()).toBe(403);
  expect((await r.json()).codigo).toBe('PERMISO_DENEGADO');
});

test('7. aprobador1 devuelve la oferta; admin1 ve las observaciones y vuelve a cargar', async ({ page }) => {
  await abrir(page, 'aprobador1', urlProceso);
  await sinViolaciones(page, 'revisión de la oferta');
  await page.getByLabel('Observaciones', { exact: true }).fill('Revisar la cantidad de plazas de enfermería');
  await page.getByRole('button', { name: 'Devolver oferta' }).click();
  await expect(page.getByText(/devuelta/i).first()).toBeVisible();

  await abrir(page, 'admin1', urlProceso);
  await expect(page.getByText('Revisar la cantidad de plazas de enfermería').first()).toBeVisible();
  await subirOferta(page, 'oferta_valida');
  await expect(page.getByRole('region', { name: 'Resultado de la carga' }).getByRole('status')).toContainText('Carga aceptada');
  const versiones = page.getByRole('table', { name: 'Versiones de la oferta' });
  await expect(versiones).toContainText('Reemplazada');
  await expect(versiones).toContainText('Borrador');
});

test('8. aprobador1 aprueba la oferta vigente con su resolución', async ({ page }) => {
  await abrir(page, 'aprobador1', urlProceso);
  await page.getByLabel('Número de resolución').fill('RD 045-2026-DIGEP');
  await page.getByRole('button', { name: 'Aprobar oferta' }).click();
  await expect(page.getByRole('table', { name: 'Versiones de la oferta' })).toContainText('Aprobada');
  await expect(page.getByRole('table', { name: 'Versiones de la oferta' })).toContainText('RD 045-2026-DIGEP');
});

test('9. admin1 sube el padrón con errores: nada se incorpora y no cuenta como primera carga', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await subirPadron(page, 'padron_errores');
  await expect(page.getByRole('region', { name: 'Resultado de la carga' }).getByRole('alert')).toContainText('No se incorporó ninguna fila');
  await expect(page.getByRole('region', { name: 'Padrón en curso' })).toHaveCount(0);
  await expect(page.getByText('Esta será la primera de las dos cargas.', { exact: false })).toBeVisible();
});

test('10. admin1 sube el padrón válido con un SHA-256 declarado incorrecto: carga rechazada', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await subirPadron(page, 'padron_valido', '0'.repeat(64));
  const resultado = page.getByRole('region', { name: 'Resultado de la carga' });
  await expect(resultado).toContainText('Rechazada');
  await expect(resultado).toContainText('HASH_NO_COINCIDE');
});

test('11. admin1 sube el padrón válido: espera la segunda carga', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await subirPadron(page, 'padron_valido');
  await expect(page.getByRole('status').filter({ hasText: 'Carga aceptada' })).toContainText('Esperando segunda carga');
  await expect(page.getByRole('region', { name: 'Padrón en curso' })).toBeVisible();
  await sinViolaciones(page, 'padrón esperando la segunda carga');
});

test('12. admin1 no puede subir también la segunda copia', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await subirPadron(page, 'padron_3_diferencias');
  await expect(page.getByRole('alert').filter({ hasText: 'MISMA_PERSONA_DOBLE_CARGA' })).toBeVisible();
});

test('13. admin2 sube la copia con 3 diferencias: la comparación muestra exactamente esas 3', async ({ page }) => {
  await abrir(page, 'admin2', urlProceso);
  await subirPadron(page, 'padron_3_diferencias');
  const enCurso = page.getByRole('region', { name: 'Padrón en curso' });
  await expect(enCurso.getByRole('heading')).toContainText('Pendiente de aprobación');
  await expect(enCurso).toContainText(`Las dos cargas no coinciden: ${esperado().diferencias.length} registros difieren.`);
  const tabla = page.getByRole('table', { name: 'Diferencias entre la carga A y la carga B' });
  const diferencias = esperado().diferencias;
  await expect(tabla.getByRole('row')).toHaveCount(diferencias.length + 1);
  // El documento se muestra enmascarado: solo sus tres últimos dígitos.
  for (const d of diferencias) {
    await expect(tabla.getByRole('row').filter({ hasText: `*****${d.numero_documento.slice(-3)}` })).toContainText(d.profesion);
  }
  await sinViolaciones(page, 'comparación de las dos cargas');
});

test('14. aprobador1 no puede aprobar cargas distintas y las rechaza con un motivo', async ({ page }) => {
  await abrir(page, 'aprobador1', urlProceso);
  await expect(page.getByRole('button', { name: 'Aprobar padrón' })).toBeDisabled();
  const versiones = await (await pedirApi(page, 'GET', `/procesos/${procesoId()}/padron/versiones`)).json();
  const enCurso = versiones.find((v: { estado: string }) => v.estado === 'PENDIENTE_APROBACION');
  const r = await pedirApi(page, 'POST', `/procesos/${procesoId()}/padron/versiones/${enCurso.id}/aprobar`);
  expect((await r.json()).codigo).toBe('CARGAS_NO_COINCIDEN');
  await sinViolaciones(page, 'decisión sobre el padrón');
  await page.getByLabel(/Motivo del rechazo/).fill('Las dos copias no coinciden en tres registros');
  await page.getByRole('button', { name: 'Rechazar padrón' }).click();
  await expect(page.getByRole('table', { name: 'Versiones del padrón' })).toContainText('No aprobado');
});

test('15. admin1 sube el padrón válido y admin2 la copia en otro orden: coinciden', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await subirPadron(page, 'padron_valido');
  await expect(page.getByRole('status').filter({ hasText: 'Carga aceptada' })).toBeVisible();
  await abrir(page, 'admin2', urlProceso);
  await subirPadron(page, 'padron_otro_orden');
  const enCurso = page.getByRole('region', { name: 'Padrón en curso' });
  await expect(enCurso.getByRole('heading')).toContainText('Pendiente de aprobación');
  await expect(enCurso).toContainText('Las dos cargas coinciden registro por registro.');
});

test('16. aprobador1 aprueba el padrón con los totales esperados', async ({ page }) => {
  await abrir(page, 'aprobador1', urlProceso);
  await page.getByRole('button', { name: 'Aprobar padrón' }).click();
  await expect(page.getByText(/aprobada por aprobador1/)).toBeVisible();
  await totalesIguales(seccion(page, 'Paso 5 de 6: Aprobación del padrón'), 'Plazas por profesión', esperado().padron.por_profesion);
});

test('17. admin1, aprobador1 y auditor1 ven todas las cargas en el registro de archivos', async ({ page }) => {
  let total = '';
  for (const u of ['admin1', 'aprobador1', 'auditor1']) {
    await abrir(page, u, `${urlProceso}/archivos`);
    const tabla = page.getByRole('table', { name: /Archivos subidos/ });
    await expect(tabla).toBeVisible();
    const caption = (await tabla.locator('caption').textContent()) ?? '';
    if (total) expect(caption).toBe(total);
    total = caption;
    for (const estado of ['Con errores', 'Rechazada', 'No aprobada', 'Aprobada']) await expect(tabla).toContainText(estado);
    await expect(tabla).toContainText('admin2');
    await sinViolaciones(page, `registro de archivos (${u})`);
  }
  // Escenarios 4 a 16: 3 cargas de oferta y 7 de padrón.
  expect(total).toBe('Archivos subidos (10)');
});

test('18. admin1 no descarga un archivo de padrón; auditor1 sí', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  const cargas = await (await pedirApi(page, 'GET', `/procesos/${procesoId()}/cargas?tamano=200`)).json();
  const padron = cargas.elementos.find((c: { tipo: string; estado: string }) => c.tipo === 'PADRON');
  expect((await pedirApi(page, 'GET', `/cargas/${padron.id}/archivo`)).status()).toBe(403);

  await abrir(page, 'auditor1', `${urlProceso}/archivos`);
  const fila = page.getByRole('table', { name: /Archivos subidos/ }).getByRole('row').filter({ hasText: 'padron_valido.csv' }).filter({ hasText: /Aprobada/ }).first();
  const [descarga] = await Promise.all([page.waitForEvent('download'), fila.getByRole('link', { name: /Descargar/ }).click()]);
  expect(descarga.suggestedFilename()).toMatch(/\.(csv|xlsx)$/);
});

test('19. auditor1 no puede aprobar, cargar ni reabrir', async ({ page }) => {
  await abrir(page, 'auditor1', urlProceso);
  await expect(page.getByLabel('Archivo de oferta')).toHaveCount(0);
  await expect(page.getByLabel('Archivo de padrón')).toHaveCount(0);
  const id = procesoId();
  const oferta = await (await pedirApi(page, 'GET', `/procesos/${id}/oferta`)).json();
  for (const [ruta, cuerpo] of [
    [`/procesos/${id}/oferta/versiones/${oferta.id}/aprobar`, { resolucion: 'RD 1' }],
    [`/procesos/${id}/reaperturas`, {}],
  ] as const) {
    const r = await pedirApi(page, 'POST', ruta, cuerpo);
    expect(r.status(), ruta).toBe(403);
    expect((await r.json()).codigo, ruta).toBe('SOLO_LECTURA');
  }
});

test('20. admin1 ve que no falta nada y marca el proceso como listo para convocar', async ({ page }) => {
  await abrir(page, 'admin1', urlProceso);
  await expect(page.getByText('No falta nada')).toBeVisible();
  await page.getByRole('button', { name: 'Marcar listo para convocar' }).click();
  await expect(page.getByRole('dialog')).toBeVisible();
  await sinViolaciones(page, 'confirmación del cierre');
  await page.getByRole('button', { name: 'Marcar listo', exact: true }).click();
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Listo para convocar');
  await expect(page.getByRole('table', { name: 'Huellas SHA-256 por cierre' }).getByRole('row')).toHaveCount(4);
  await sinViolaciones(page, 'proceso listo para convocar');
});
