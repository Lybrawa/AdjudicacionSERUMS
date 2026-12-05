// Página pública de huellas (contracts/pagina-publica-huellas.md): solo lee archivos estáticos del
// mismo sitio; no tiene formularios ni llama a la API.
'use strict';

const tipos = {
  CIERRE: 'Cierre de la preparación',
  CORRECCION: 'Corrección por resolución',
  INCIDENTE: 'Incidente de integridad',
  INCIDENTE_RESUELTO: 'Incidente resuelto',
};

function celda(fila, texto, clase) {
  const td = document.createElement('td');
  td.textContent = texto;
  if (clase) td.className = clase;
  fila.appendChild(td);
}

function tabla(nombre, filas) {
  const t = document.createElement('table');
  const caption = document.createElement('caption');
  caption.textContent = 'Proceso ' + nombre;
  t.appendChild(caption);
  const thead = document.createElement('thead');
  const h = document.createElement('tr');
  for (const titulo of ['N.º', 'Tipo', 'Fecha (UTC)', 'Configuración', 'Oferta', 'Padrón', 'Resolución', 'Descripción']) {
    const th = document.createElement('th');
    th.scope = 'col';
    th.textContent = titulo;
    h.appendChild(th);
  }
  thead.appendChild(h);
  t.appendChild(thead);
  const tbody = document.createElement('tbody');
  for (const f of filas) {
    const tr = document.createElement('tr');
    if (f.tipo === 'INCIDENTE') tr.className = 'incidente';
    if (f.tipo === 'INCIDENTE_RESUELTO') tr.className = 'resuelto';
    celda(tr, String(f.secuencia));
    celda(tr, tipos[f.tipo] || f.tipo);
    celda(tr, f.fecha);
    celda(tr, (f.huellas && f.huellas.configuracion) || '—', 'huella');
    celda(tr, (f.huellas && f.huellas.oferta) || '—', 'huella');
    celda(tr, (f.huellas && f.huellas.padron) || '—', 'huella');
    celda(tr, f.resolucion || '—');
    celda(tr, f.descripcion || '');
    tbody.appendChild(tr);
  }
  t.appendChild(tbody);
  return t;
}

async function cargar() {
  const estado = document.getElementById('estado');
  const contenedor = document.getElementById('procesos');
  try {
    const indice = await (await fetch('procesos/indice.json', { cache: 'no-cache' })).json();
    for (const nombre of indice.procesos) {
      const filas = await (await fetch('procesos/' + encodeURIComponent(nombre) + '.json', { cache: 'no-cache' })).json();
      contenedor.appendChild(tabla(nombre, filas));
    }
    estado.textContent = indice.procesos.length ? '' : 'Aún no hay procesos publicados.';
  } catch (e) {
    estado.textContent = 'No se pudieron cargar las huellas publicadas.';
  }
}

cargar();
