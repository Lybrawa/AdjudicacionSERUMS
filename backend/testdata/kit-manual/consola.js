// Ayudas para los escenarios del quickstart que piden intentar algo que la web no ofrece a ese usuario
// (el botón no aparece o está desactivado). Prueban que la API también lo rechaza.
//
// Uso: abra la página del proceso en http://localhost:5173 con el usuario que indica la guía, abra
// la consola del navegador (F12 → Consola), pegue este archivo completo y pulse Enter. Luego escriba,
// por ejemplo, escenario6() y pulse Enter. Cada función muestra el código HTTP y el código de error.

const API = '/api/v1';
const P = location.pathname.split('/')[2];

async function pedir(metodo, ruta, cuerpo, cabeceras = {}) {
  const csrf = (await fetch(`${API}/me`)).headers.get('X-CSRF-Token');
  const opciones = { method: metodo, headers: { 'X-CSRF-Token': csrf, ...cabeceras } };
  if (cuerpo instanceof FormData) opciones.body = cuerpo;
  else if (cuerpo !== undefined) {
    opciones.body = JSON.stringify(cuerpo);
    opciones.headers['Content-Type'] = 'application/json';
  }
  const r = await fetch(API + ruta, opciones);
  const texto = await r.text();
  let codigo = '';
  try { codigo = JSON.parse(texto).codigo ?? ''; } catch { /* sin cuerpo JSON */ }
  console.log(`${metodo} ${ruta} → HTTP ${r.status} ${codigo}`);
  return { estado: r.status, codigo };
}

const leer = async (ruta) => (await fetch(API + ruta)).json();
const version = async () => String((await leer(`/procesos/${P}`)).version);
const archivo = (nombre, contenido, tipo) => new File([contenido], nombre, { type: tipo });
const padronMinimo = async () => {
  const { nombre } = await leer(`/procesos/${P}`);
  return `proceso,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion,nota,nacio_en_extranjero\n${nombre},DNI,90000001,QUISPE,HUAMAN,ANA,MEDICINA,14.2500,NO\n`;
};

// 6 (admin1): esperado 403 PERMISO_DENEGADO
async function escenario6() {
  const oferta = await leer(`/procesos/${P}/oferta`);
  return pedir('POST', `/procesos/${P}/oferta/versiones/${oferta.id}/aprobar`, { resolucion: 'RD 1-2026' });
}

// 14 (aprobador1): esperado 409 CARGAS_NO_COINCIDEN
async function escenario14() {
  const v = (await leer(`/procesos/${P}/padron/versiones`)).find((x) => x.estado === 'PENDIENTE_APROBACION');
  return pedir('POST', `/procesos/${P}/padron/versiones/${v.id}/aprobar`);
}

// 19 (auditor1): esperado 403 SOLO_LECTURA en las dos
async function escenario19() {
  const oferta = await leer(`/procesos/${P}/oferta`);
  await pedir('POST', `/procesos/${P}/oferta/versiones/${oferta.id}/aprobar`, { resolucion: 'RD 1-2026' });
  return pedir('POST', `/procesos/${P}/reaperturas`, {});
}

// 23 (admin1): esperado 409 PROCESO_CONGELADO
async function escenario23() {
  const datos = new FormData();
  datos.append('archivo', archivo('padron.csv', await padronMinimo(), 'text/csv'));
  return pedir('POST', `/procesos/${P}/padron/cargas`, datos, { 'If-Match': await version() });
}

// 24 (admin1): esperado 422 RESOLUCION_REQUERIDA
async function escenario24() {
  return pedir('POST', `/procesos/${P}/reaperturas`, {});
}

// 26 (admin1): esperado 403 (admin1 no tiene el rol de Aprobador)
async function escenario26() {
  const [reapertura] = await leer(`/procesos/${P}/reaperturas`);
  return pedir('POST', `/reaperturas/${reapertura.id}/confirmar`, undefined, { 'If-Match': await version() });
}

// 27 (admin1): esperado 409 ELEMENTO_NO_AUTORIZADO
async function escenario27() {
  const datos = new FormData();
  datos.append('archivo', archivo('oferta.csv', 'proceso\n', 'text/csv'));
  return pedir('POST', `/procesos/${P}/oferta/cargas`, datos, { 'If-Match': await version() });
}

// 30 (admin1): esperado 409 RESOLUCION_YA_USADA
async function escenario30() {
  const [res] = await leer(`/procesos/${P}/resoluciones`);
  return pedir('POST', `/procesos/${P}/reaperturas`, { resolucion_id: res.id });
}

// 31 (admin1): esperado 409 RESOLUCION_INMUTABLE
async function escenario31() {
  const [res] = await leer(`/procesos/${P}/resoluciones`);
  const datos = new FormData();
  datos.append('datos', new Blob([JSON.stringify({ numero: res.numero, fecha: res.fecha, tipo: res.tipo, motivo: 'Otro motivo', alcance: res.alcance })], { type: 'application/json' }));
  datos.append('documento', archivo('otra.pdf', '%PDF-1.4\n1 0 obj << /Type /Catalog >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF\n', 'application/pdf'));
  return pedir('PUT', `/resoluciones/${res.id}`, datos);
}

// 33 (admin1): esperado 409 INTEGRIDAD_COMPROMETIDA
async function escenario33() {
  const datos = new FormData();
  datos.append('archivo', archivo('padron.csv', await padronMinimo(), 'text/csv'));
  return pedir('POST', `/procesos/${P}/padron/cargas`, datos, { 'If-Match': await version() });
}

// 18 (admin1): esperado 403 al pedir el archivo del padrón aprobado
async function escenario18() {
  const { elementos } = await leer(`/procesos/${P}/cargas`);
  const carga = elementos.find((c) => c.tipo === 'PADRON' && c.estado === 'APROBADA');
  return pedir('GET', `/cargas/${carga.id}/archivo`);
}

// Atajo para los procesos secundarios (2027-I del escenario 36 y los de SC-009): guarda la misma
// configuración de ejemplo que se escribe a mano en el escenario 1. No lo use en el proceso 2026-II.
const CONFIGURACION_EJEMPLO = {
  "reglas": [
    {
      "clave": "peso_evaluacion",
      "valor": 0.7,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 1"
    },
    {
      "clave": "peso_promedio_ponderado",
      "valor": 0.3,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 1"
    },
    {
      "clave": "decimales_puntaje",
      "valor": 4,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 2"
    },
    {
      "clave": "bonificaciones",
      "valor": [],
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 3"
    },
    {
      "clave": "criterio_desempate",
      "valor": [
        "NOTA_EVALUACION",
        "PROMEDIO_PONDERADO",
        "FECHA_DE_INSCRIPCION"
      ],
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 4"
    },
    {
      "clave": "numero_llamados",
      "valor": 3,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 5"
    },
    {
      "clave": "intentos_por_turno",
      "valor": 2,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 5"
    },
    {
      "clave": "tiempo_turno_segundos",
      "valor": 60,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 5"
    },
    {
      "clave": "fases",
      "valor": [
        "REMUNERADA",
        "EQUIVALENTE"
      ],
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 6"
    },
    {
      "clave": "nota_minima",
      "valor": 0,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 7"
    },
    {
      "clave": "nota_maxima",
      "valor": 20,
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 7"
    },
    {
      "clave": "profesiones_admitidas",
      "valor": [
        "MEDICINA",
        "ENFERMERIA",
        "OBSTETRICIA",
        "ODONTOLOGIA",
        "QUIMICO_FARMACEUTICO",
        "NUTRICION",
        "PSICOLOGIA",
        "BIOLOGIA"
      ],
      "norma": "Instructivo SERUMS 2026-II (ejemplo sintético), numeral 8"
    }
  ],
  "cronograma": [
    {
      "hito": "CONVOCATORIA",
      "inicio": "2026-08-17T13:00:00Z",
      "fin": "2026-08-17T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_CRONOGRAMA",
      "inicio": "2026-08-17T13:00:00Z",
      "fin": "2026-08-17T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_INSTRUCTIVO",
      "inicio": "2026-08-17T13:00:00Z",
      "fin": "2026-08-17T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_OFERTA",
      "inicio": "2026-08-18T13:00:00Z",
      "fin": "2026-08-18T23:00:00Z"
    },
    {
      "hito": "INSCRIPCION",
      "inicio": "2026-08-19T13:00:00Z",
      "fin": "2026-08-25T23:00:00Z"
    },
    {
      "hito": "REVISION_INSCRIPCIONES",
      "inicio": "2026-08-26T13:00:00Z",
      "fin": "2026-08-30T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_APTOS_OBSERVADOS",
      "inicio": "2026-09-01T13:00:00Z",
      "fin": "2026-09-01T23:00:00Z"
    },
    {
      "hito": "SUBSANACION_OBSERVACIONES",
      "inicio": "2026-09-03T13:00:00Z",
      "fin": "2026-09-04T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_APTOS_NO_APTOS",
      "inicio": "2026-09-08T13:00:00Z",
      "fin": "2026-09-08T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_APTOS_REMUNERADA",
      "inicio": "2026-09-09T13:00:00Z",
      "fin": "2026-09-09T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_PROGRAMA_REMUNERADA",
      "inicio": "2026-09-10T13:00:00Z",
      "fin": "2026-09-10T23:00:00Z"
    },
    {
      "hito": "ADJUDICACION_REMUNERADA",
      "inicio": "2026-09-14T13:00:00Z",
      "fin": "2026-09-16T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_ADJUDICADOS_REMUNERADA",
      "inicio": "2026-09-17T13:00:00Z",
      "fin": "2026-09-17T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_APTOS_EQUIVALENTE",
      "inicio": "2026-09-18T13:00:00Z",
      "fin": "2026-09-18T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_PROGRAMA_EQUIVALENTE",
      "inicio": "2026-09-19T13:00:00Z",
      "fin": "2026-09-19T23:00:00Z"
    },
    {
      "hito": "ADJUDICACION_EQUIVALENTE",
      "inicio": "2026-09-21T13:00:00Z",
      "fin": "2026-09-22T23:00:00Z"
    },
    {
      "hito": "PUBLICACION_ADJUDICADOS_EQUIVALENTE",
      "inicio": "2026-09-23T13:00:00Z",
      "fin": "2026-09-23T23:00:00Z"
    },
    {
      "hito": "INICIO_SERUMS",
      "inicio": "2026-10-01T13:00:00Z",
      "fin": "2026-10-01T23:00:00Z"
    },
    {
      "hito": "PRESENTACION_DOCUMENTOS",
      "inicio": "2026-10-01T13:00:00Z",
      "fin": "2026-10-05T23:00:00Z"
    },
    {
      "hito": "INDUCCION_INSTITUCIONES",
      "inicio": "2026-10-02T13:00:00Z",
      "fin": "2026-10-03T23:00:00Z"
    },
    {
      "hito": "INDUCCION_SECTOR_EDUCACION",
      "inicio": "2026-10-03T13:00:00Z",
      "fin": "2026-10-04T23:00:00Z"
    },
    {
      "hito": "INDUCCION_NACIONAL",
      "inicio": "2026-10-04T13:00:00Z",
      "fin": "2026-10-05T23:00:00Z"
    },
    {
      "hito": "INDUCCION_REGIONAL",
      "inicio": "2026-10-06T13:00:00Z",
      "fin": "2026-10-08T23:00:00Z"
    },
    {
      "hito": "DESPLAZAMIENTO",
      "inicio": "2026-10-09T13:00:00Z",
      "fin": "2026-10-12T23:00:00Z"
    },
    {
      "hito": "INDUCCION_REDES",
      "inicio": "2026-10-11T13:00:00Z",
      "fin": "2026-10-13T23:00:00Z"
    },
    {
      "hito": "INICIO_ACTIVIDADES",
      "inicio": "2026-10-14T13:00:00Z",
      "fin": "2026-10-14T23:00:00Z"
    }
  ]
};
async function configurarEjemplo() {
  const actual = await fetch(`${API}/procesos/${P}/configuracion`);
  if (actual.ok) {
    console.log(`El proceso ya tiene la configuración versión ${(await actual.json()).numero}; no se cambia.`);
    return;
  }
  return pedir('PUT', `/procesos/${P}/configuracion`, CONFIGURACION_EJEMPLO, { 'If-Match': '0' });
}

// 39 (admin1, proceso en preparación): sube como oferta un .csv con la cadena de prueba EICAR, armada
// en memoria para que el antivirus del equipo no la bloquee. Esperado: 422 y la carga «Rechazada» con
// ARCHIVO_INFECTADO en el registro de archivos (recargue la página para verla).
async function escenario39() {
  const eicar = 'X5O!P%@AP[4\\PZX54(P^)7CC)7}$' + 'EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*';
  const datos = new FormData();
  datos.append('archivo', archivo('oferta-eicar.csv', eicar, 'text/csv'));
  return pedir('POST', `/procesos/${P}/oferta/cargas`, datos, { 'If-Match': await version() });
}

console.log(`Ayudas cargadas para el proceso ${P}. Escriba escenarioN() (6, 14, 18, 19, 23, 24, 26, 27, 30, 31, 33 o 39) o configurarEjemplo().`);
