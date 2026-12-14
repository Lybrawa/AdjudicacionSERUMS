/* Prototipo SERUMS: armazón, rutas por hash, temas, densidad y pantallas de la etapa 1. */
{
  const D = window.DATOS;
  const $ = (s, r = document) => r.querySelector(s);
  const esc = (v) => String(v).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const guardar = (k, v) => { try { localStorage.setItem('serums.' + k, v); } catch (e) { /* sin almacenamiento */ } };
  const leer = (k) => { try { return localStorage.getItem('serums.' + k); } catch (e) { return null; } };
  const anunciar = (t) => { const a = $('#anuncio'); a.textContent = ''; setTimeout(() => { a.textContent = t; }, 40); };

  /* ---------- Íconos de línea (FR-005): un solo juego, trazo 1,75 ---------- */
  const P = {
    inicio: 'M3 10.5 12 3l9 7.5V20a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1z',
    procesos: 'M4 6h16M4 12h16M4 18h10M18 16l2 2-2 2',
    oferta: 'M4 21V8l8-5 8 5v13M9 21v-6h6v6M12 7v4M10 9h4',
    padron: 'M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2M9 11a4 4 0 1 0 0-8 4 4 0 0 0 0 8M22 21v-2a4 4 0 0 0-3-3.9M16 3.1a4 4 0 0 1 0 7.8',
    cargas: 'M12 15V3m0 0L7 8m5-5 5 5M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4',
    correcciones: 'M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9zM14 3v6h6M9 15l2 2 4-4',
    avisos: 'M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6zM12 8v4M12 16h.01',
    auditoria: 'M11 19a8 8 0 1 1 0-16 8 8 0 0 1 0 16M21 21l-4.3-4.3M8 11h6M11 8v6',
    sistema: 'M12 3a9 9 0 1 0 0 18c1 0 1.5-.8 1.5-1.5 0-.4-.2-.8-.4-1-.3-.3-.4-.6-.4-1 0-.8.7-1.5 1.5-1.5H16a5 5 0 0 0 5-5c0-4.4-4-8-9-8M7.5 11h.01M10 7.5h.01M14.5 7.5h.01',
    menu: 'M4 6h16M4 12h16M4 18h16',
    abajo: 'M6 9l6 6 6-6',
    ojo: 'M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12zM12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6',
    ojoNo: 'M3 3l18 18M10.6 5.1A10 10 0 0 1 12 5c6.4 0 10 7 10 7a17 17 0 0 1-3.2 4.1M6.6 6.6A17 17 0 0 0 2 12s3.6 7 10 7a10 10 0 0 0 5.4-1.6M9.9 9.9a3 3 0 0 0 4.2 4.2',
    flecha: 'M5 12h14M13 6l6 6-6 6',
    pausa: 'M9 5v14M15 5v14',
    reproducir: 'M7 5l12 7-12 7z',
    sol: 'M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4',
    luna: 'M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8',
    cerrar: 'M18 6 6 18M6 6l12 12',
    contraer: 'M15 18l-6-6 6-6',
    panel: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM9 3v18M16 10l-2 2 2 2',
    salir: 'M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4M16 17l5-5-5-5M21 12H9',
    check: 'M20 6 9 17l-5-5',
    alerta: 'M10.3 3.9 1.8 18a2 2 0 0 0 1.7 3h17a2 2 0 0 0 1.7-3L13.7 3.9a2 2 0 0 0-3.4 0M12 9v4M12 17h.01',
    info: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20M12 16v-4M12 8h.01',
    error: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20M15 9l-6 6M9 9l6 6',
    buscar: 'M11 19a8 8 0 1 1 0-16 8 8 0 0 1 0 16M21 21l-4.3-4.3',
    ordenar: 'M8 4v16M8 4 4 8M8 4l4 4M16 20V4M16 20l-4-4M16 20l4-4',
    archivo: 'M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9zM14 3v6h6',
    flecha: 'M5 12h14M13 6l6 6-6 6',
    mas: 'M12 5v14M5 12h14',
    reloj: 'M12 22a10 10 0 1 0 0-20 10 10 0 0 0 0 20M12 6v6l4 2',
    copiar: 'M9 9h10a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-8a2 2 0 0 1-2-2zM5 15H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1',
    comoda: 'M4 5h16M4 12h16M4 19h16',
    compacta: 'M4 4h16M4 8h16M4 12h16M4 16h16M4 20h16',
    der: 'M9 6l6 6-6 6',
    candado: 'M6 11h12v10H6zM8 11V7a4 4 0 0 1 8 0v4',
    descargar: 'M12 3v12m0 0-5-5m5 5 5-5M4 17v2a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-2',
    ajustes: 'M4 6h10M18 6h2M4 12h4M12 12h8M4 18h12M14 4v4M8 10v4M16 16v4',
    huella: 'M12 11v3a8 8 0 0 1-1.5 4.7M8 15a12 12 0 0 0 .4-4 3.6 3.6 0 0 1 7.2 0c0 1-.1 2-.3 3M5 18a12 12 0 0 0 1-7 6 6 0 0 1 11.5-2.4M18.7 18a16 16 0 0 0 .3-3',
  };
  const ico = (n, etiqueta) => `<svg class="ico" viewBox="0 0 24 24" ${etiqueta ? `role="img" aria-label="${esc(etiqueta)}"` : 'aria-hidden="true"'}><path d="${P[n]}"/></svg>`;

  /* Logo propio: cordillera y punto (RI-014) */
  const logo = (clase = '') => `<a class="logo ${clase}" href="#tablero" title="Ir al tablero">
    <svg viewBox="0 0 32 32" aria-hidden="true"><rect width="32" height="32" rx="9" fill="currentColor" opacity=".14"/>
      <path d="M5 23 12.5 12l4 5.5 3-4L27 23z" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"/>
      <circle cx="22" cy="8.5" r="2.4" fill="currentColor"/></svg>
    <span><b title="Sistema Integrado de Gestión y Adjudicación de Plazas">SIGAP</b><span class="oculto"> — Sistema Integrado de Gestión y Adjudicación de Plazas</span></span></a>`;

  /* Ilustraciones propias en SVG: toman los colores del tema (FR-026) */
  const ilus = {
    botiquin: `<svg class="ilus" viewBox="0 0 200 150" aria-hidden="true">
      <ellipse cx="100" cy="132" rx="78" ry="10" fill="var(--sup-3)"/>
      <path d="M40 60q-14-30 6-44q8 22-6 44M160 64q16-26-2-42q-10 20 2 42" fill="none" stroke="var(--exito)" stroke-width="3" stroke-linecap="round"/>
      <rect x="45" y="52" width="110" height="76" rx="14" fill="var(--sup)" stroke="var(--texto)" stroke-width="3"/>
      <path d="M80 52v-10a6 6 0 0 1 6-6h28a6 6 0 0 1 6 6v10" fill="none" stroke="var(--texto)" stroke-width="3"/>
      <path d="M100 72v36M82 90h36" stroke="var(--acento)" stroke-width="9" stroke-linecap="round"/></svg>`,
    carpeta: `<svg class="ilus" viewBox="0 0 200 150" aria-hidden="true">
      <ellipse cx="100" cy="134" rx="74" ry="9" fill="var(--sup-3)"/>
      <path d="M38 46a8 8 0 0 1 8-8h34l10 12h64a8 8 0 0 1 8 8v66a8 8 0 0 1-8 8H46a8 8 0 0 1-8-8z" fill="var(--sup)" stroke="var(--texto)" stroke-width="3"/>
      <circle cx="98" cy="88" r="20" fill="none" stroke="var(--acento)" stroke-width="5"/>
      <path d="M113 103l16 16" stroke="var(--acento)" stroke-width="6" stroke-linecap="round"/>
      <path d="M150 28l4 8 8 4-8 4-4 8-4-8-8-4 8-4z" fill="var(--exito)"/></svg>`,
  };

  /* ---------- Estado ---------- */
  const st = {
    rol: leer('rol') || 'admin',
    contraida: leer('barra') === 'contraida',
    paso: null,
    nuevo: null,
    oferta: { q: '', reg: '', prof: '', orden: 'cod', dir: 1, pag: 1 },
    porPagina: +leer('por-pagina') || 25,
    avisoFiltro: 'todos',
  };

  /* Secciones por rol (FR-010: solo las permitidas) */
  const SECC = {
    tablero: ['Inicio', 'inicio'],
    procesos: ['Procesos', 'procesos'],
    oferta: ['Oferta de plazas', 'oferta'],
    padron: ['Padrón', 'padron'],
    'carga-errores': ['Cargas', 'cargas'],
    correcciones: ['Correcciones', 'correcciones'],
    avisos: ['Avisos de integridad', 'avisos'],
    auditoria: ['Auditoría', 'auditoria'],
  };
  const PERMISOS = {
    admin: ['tablero', 'procesos', 'oferta', 'padron', 'carga-errores', 'correcciones', 'avisos', 'auditoria'],
    digep: ['tablero', 'procesos', 'oferta', 'padron', 'correcciones', 'avisos', 'auditoria'],
    institucion: ['tablero', 'oferta', 'carga-errores'],
    auditor: ['tablero', 'procesos', 'avisos', 'auditoria'],
  };
  const cuentas = { admin: { 'carga-errores': 2, avisos: 1 }, digep: { padron: 1, oferta: 2, correcciones: 1, avisos: 1 }, institucion: { 'carga-errores': 1 }, auditor: { avisos: 1 } };
  const insignia = (k) => { const [t, c] = D.estados[k]; return `<span class="insignia ${c}">${esc(t)}</span>`; };

  /* ---------- Armazón (US2): barra de vidrio flotante sobre la foto, como en Figma ---------- */
  const OPC_TEMA = '<option value="claro">Tema: Claro</option><option value="oscuro">Tema: Oscuro</option><option value="alto">Tema: Alto contraste</option>';
  const avisoProto = () => `<div class="aviso-proto" role="note">${ico('info')}Prototipo académico: no es un servicio oficial del Estado. Todos los datos son ficticios.</div>`;
  function marcarLogoBarra() {
    const l = $('.barra .logo'); if (!l) return;
    if (st.contraida) { l.setAttribute('role', 'button'); l.setAttribute('aria-label', 'Desplegar menú'); l.title = 'Desplegar menú'; l.setAttribute('aria-controls', 'armazon'); l.setAttribute('aria-expanded', 'false'); }
    else { ['role', 'aria-label', 'aria-controls', 'aria-expanded'].forEach((a) => l.removeAttribute(a)); l.title = 'Ir al tablero'; }
  }
  function armazon(ruta, migas, cuerpo, { ancho = false } = {}) {
    const u = D.usuarios[st.rol];
    const nav = PERMISOS[st.rol].map((k) => {
      const [n, i] = SECC[k];
      const c = (cuentas[st.rol] || {})[k];
      const actual = ruta === k || (ruta === 'proceso' && k === 'procesos');
      return `<li><a href="#${k}" data-nombre="${esc(n)}" ${actual ? 'aria-current="page"' : ''}>${ico(i)}<span class="txt">${esc(n)}</span>${c ? `<span class="cuenta" aria-label="${c} ${c === 1 ? 'pendiente' : 'pendientes'}">${c}</span>` : ''}</a></li>`;
    }).join('');
    const iniciales = u.nombre.split(' ').slice(0, 2).map((p) => p[0]).join('');
    return `
    <div class="armazon ${st.contraida ? 'contraida' : ''}" id="armazon">
      <aside class="barra" aria-label="Menú principal">
        <div class="cab-barra">${logo()}<button type="button" class="contraer" id="contraer" aria-label="Contraer menú" title="Contraer menú" aria-expanded="${!st.contraida}" aria-controls="armazon">${ico('panel')}</button></div>
        <nav aria-label="Secciones"><ul>${nav}</ul></nav>
        <div class="pie"><a class="salir-barra" href="#acceso" data-nombre="Cerrar sesión">${ico('salir')}<span class="txt">Cerrar sesión</span></a></div>
      </aside>
      <div class="principal">
        <header class="cabecera">
          <button class="btn btn-sec btn-ico menu" id="abrir-menu" aria-label="Abrir menú" aria-expanded="false">${ico('menu')}</button>
          <nav aria-label="Migas de pan" class="migas">${migas}</nav>
          <div class="usuario">
            <button type="button" id="tema" class="tema-btn" aria-label="Cambiar a tema oscuro">${ico('luna')}${ico('sol')}</button>
            <span class="avatar" aria-hidden="true">${esc(iniciales)}</span>
            <div class="quien"><b>${esc(u.nombre)}</b><span>${esc(u.rol)}${u.inst ? ' · ' + esc(u.inst) : ''}</span></div>
          </div>
        </header>
        <main id="contenido-principal" tabindex="-1" class="contenido ${ancho ? 'ancho' : ''}">${cuerpo}</main>
        ${avisoProto()}
      </div>
    </div>`;
  }
  /* Migas: los padres en una línea pequeña y la página actual en negrita debajo */
  const miga = (pares) => {
    const padres = pares.slice(0, -1).map(([t, h]) => `<a href="#${h}">${esc(t)}</a>`).join('<span aria-hidden="true">/</span>');
    return `<span class="padres">${padres}</span><span class="actual" aria-current="page">${esc(pares[pares.length - 1][0])}</span>`;
  };

  /* ---------- Tableros por rol (FR-012) ---------- */
  /* Celda de la franja de cifras: etiqueta, cifra grande y, si hay, nota y enlace */
  const celda = (et, cif, { ac = false, er = false, nota = '', href = '', ir = '', peligro = false } = {}) =>
    `<div class="cel ${peligro ? 'peligro' : ''}"><span class="et">${esc(et)}</span><span class="cif ${ac ? 'ac' : ''} ${er ? 'er' : ''}">${cif}</span>${nota ? `<span class="nota">${esc(nota)}</span>` : ''}${href ? `<a href="#${href}">${esc(ir)}</a>` : ''}</div>`;
  const irCirc = (href, nombre) => `<a class="ir-circ" href="#${href}" aria-label="${esc(nombre)}">${ico('der')}</a>`;

  function tablero() {
    const u = D.usuarios[st.rol];
    const hora = new Date().getHours();
    const saludo = hora < 12 ? 'Buenos días' : hora < 19 ? 'Buenas tardes' : 'Buenas noches';
    let fecha = new Date().toLocaleDateString('es-PE', { weekday: 'long', day: 'numeric', month: 'long' });
    fecha = fecha[0].toUpperCase() + fecha.slice(1);
    let intro = ''; let accion = ''; let franja = ''; let abajo = '';
    if (st.rol === 'admin') {
      intro = 'Tiene <strong>3 tareas pendientes</strong> en dos procesos.';
      accion = `<button class="btn btn-prim" data-dialogo="nuevo">${ico('mas')} Nuevo proceso</button>`;
      franja = celda('Procesos en preparación', 1, { href: 'procesos', ir: 'Ver procesos' })
        + celda('Cargas con errores', 2, { er: true, href: 'carga-errores', ir: 'Revisar errores' })
        + celda('Esperan aprobación DIGEP', 3, { ac: true, href: 'oferta', ir: 'Ver oferta' });
      abajo = `<div class="par">
        <article class="foto-proc" aria-labelledby="fp-t">
          <span class="chip">Paso 2 de 6</span>
          <div><h2 id="fp-t" class="grande"><span class="oculto">SERUMS </span>2027-I</h2>
            <div class="segmentos" role="progressbar" aria-label="Avance de SERUMS 2027-I" aria-valuemin="0" aria-valuemax="6" aria-valuenow="2" aria-valuetext="Paso 2 de 6">${[1, 2, 3, 4, 5, 6].map((i) => `<i class="${i === 1 ? 'si' : i === 2 ? 'medio' : ''}"></i>`).join('')}</div>
            <a class="btn btn-blanco" href="#proceso">Continuar con 2027-I ${ico('der')}</a></div>
        </article>
        <section class="mis vidrio" aria-labelledby="t-mis"><h2 id="t-mis">Mis procesos</h2>
          <table class="tabla-ligera"><caption class="oculto">Procesos que administra</caption><thead><tr><th>Proceso</th><th>Estado</th><th class="num"><span class="oculto">Abrir</span></th></tr></thead>
          <tbody>${D.procesos.map((p) => `<tr><td class="p-nom">${esc(p.id)}</td><td>${insignia(p.estado)}</td><td class="num">${irCirc('proceso', 'Abrir ' + p.nombre)}</td></tr>`).join('')}</tbody></table></section></div>`;
    } else if (st.rol === 'digep') {
      intro = 'Tiene <strong>2 ofertas</strong> y <strong>1 padrón</strong> esperando su aprobación.';
      franja = celda('Ofertas por aprobar', 2, { ac: true, nota: 'La más antigua espera desde hace 2 días.', href: 'oferta', ir: 'Revisar ofertas' })
        + celda('Padrones por aprobar', 1, { ac: true, nota: 'Llegó hoy a las 09:30.', href: 'padron', ir: 'Revisar padrón' })
        + celda('Correcciones pendientes', 1, { nota: 'Reapertura por la resolución 0412-2026.', href: 'correcciones', ir: 'Revisar corrección' });
      const filas = [['Oferta', 'i-info', '2027-I', 'Red de Salud Huanta · 188 plazas', 'Ana Quispe, hace 2 días', 'oferta'],
        ['Oferta', 'i-info', '2027-I', 'Sanidad de una fuerza armada · 142 plazas', 'Ana Quispe, hace 5 horas', 'oferta'],
        ['Padrón', 'i-neutro', '2026-II', 'Carga 3 · 3 412 egresados', 'Ana Quispe y Carlos Rojas, hoy', 'padron'],
        ['Corrección', 'i-neutro', '2026-II', 'Resolución 0412-2026', 'Ana Quispe, ayer', 'correcciones']];
      abajo = `<section class="mis vidrio" aria-labelledby="t-pa"><h2 id="t-pa">Por aprobar</h2>
        <div class="scroll" tabindex="0" role="region" aria-label="Tabla desplazable"><table class="tabla-ligera tarjetas-movil"><caption class="oculto">Decisiones que esperan su aprobación</caption>
        <thead><tr><th>Tipo</th><th>Proceso</th><th>Detalle</th><th>Enviado por</th><th class="num"><span class="oculto">Acción</span></th></tr></thead>
        <tbody>${filas.map(([t, c, p, d, e, h]) => `<tr><td><span class="insignia ${c}">${t}</span></td><td>${p}</td><td>${esc(d)}</td><td>${esc(e)}</td><td class="num"><a class="enlace-fuerte" href="#${h}">Revisar<span class="oculto"> ${esc(t.toLowerCase())}: ${esc(d)}</span></a></td></tr>`).join('')}</tbody></table></div></section>`;
    } else if (st.rol === 'institucion') {
      intro = 'Su oferta de <strong>SERUMS 2027-I</strong> está en borrador y tiene 6 errores por corregir.';
      accion = `<a class="btn btn-prim" href="#carga-errores">${ico('cargas')} Corregir y enviar</a>`;
      franja = celda('Plazas cargadas', 96, { nota: 'SERUMS 2027-I · en borrador', href: 'oferta', ir: 'Ver su oferta' })
        + celda('Errores por corregir', 6, { peligro: true, nota: 'Última carga hoy 10:14', href: 'carga-errores', ir: 'Ver errores' })
        + celda('Días para el cierre', 9, { ac: true, nota: 'La carga cierra el 21/12', href: 'oferta', ir: 'Ver plazo' });
      abajo = `<section class="mis vidrio" aria-labelledby="t-of"><h2 id="t-of">Su oferta en cada proceso</h2>
        <table class="tabla-ligera"><caption class="oculto">Estado de su oferta</caption><thead><tr><th>Proceso</th><th class="num">Plazas</th><th>Estado</th><th class="num"><span class="oculto">Abrir</span></th></tr></thead>
        <tbody><tr><td class="p-nom">2027-I</td><td class="num">96</td><td>${insignia('BORRADOR')}</td><td class="num">${irCirc('carga-errores', 'Corregir la oferta 2027-I')}</td></tr>
        <tr><td class="p-nom">2026-II</td><td class="num">84</td><td>${insignia('APROBADA')}</td><td class="num">${irCirc('oferta', 'Ver la oferta 2026-II')}</td></tr></tbody></table></section>`;
    } else {
      intro = 'Hay <strong>1 aviso de integridad</strong> abierto. Su acceso es de solo lectura.';
      franja = celda('Avisos abiertos', 1, { ac: true, nota: 'INC-0007 · desde ayer', href: 'avisos', ir: 'Ver avisos' })
        + celda('Avisos cerrados este año', 2, { nota: 'Sin acciones pendientes', href: 'avisos', ir: 'Ver historial' })
        + celda('Acciones registradas', '1 284', { nota: 'En diciembre de 2026', href: 'auditoria', ir: 'Consultar auditoría' });
      abajo = `<section class="mis vidrio" aria-labelledby="t-av2"><h2 id="t-av2">Avisos recientes</h2>
        <ul class="lista">${D.avisos.map((a) => `<li>${ico(a.sev === 'ABIERTO' ? 'alerta' : 'check')}<div class="t"><b>${esc(a.titulo)}</b><span>${esc(a.id)} · ${esc(a.proc)} · ${esc(a.fecha)}</span></div>${insignia(a.sev)}</li>`).join('')}</ul></section>`;
    }
    const cuerpo = `<section class="hola" aria-labelledby="t-saludo"><div>${st.rol === 'digep' ? `<p class="fecha">${esc(fecha)}</p>` : ''}<h1 id="t-saludo">${saludo}, ${esc(u.corto)}.</h1><p>${intro}</p></div>${accion}</section>
      <div class="franja vidrio">${franja}</div>${abajo}`;
    return armazon('tablero', miga([['Inicio', 'tablero'], ['Tablero', 'tablero']]), cuerpo);
  }

  /* ---------- Procesos ---------- */
  function procesos() {
    const lista = st.nuevo ? [{ nombre: st.nuevo, fase: 'Configuración', estado: 'EN_PREPARACION', avance: 0, inicio: '—', falta: 'Falta registrar la configuración', nuevo: 1 }, ...D.procesos] : D.procesos;
    const filas = lista.map((p) => `<tr><td><a href="#proceso" data-abrir="${p.nuevo ? 'nuevo' : 'demo'}">${esc(p.nombre)}</a></td><td>${esc(p.fase)}</td><td>${insignia(p.estado)}</td>
      <td class="num">${p.avance} %</td><td>${esc(p.inicio)}</td><td><span class="trunc" title="${esc(p.falta)}">${esc(p.falta)}</span></td></tr>`).join('');
    return armazon('procesos', miga([['Inicio', 'tablero'], ['Procesos', 'procesos']]), `
      <div class="encabezado"><div><h1>Procesos</h1><p>Cada proceso SERUMS tiene su configuración, su oferta y su padrón.</p></div>
        ${st.rol === 'admin' ? `<div class="acciones"><button class="btn btn-prim" data-dialogo="nuevo">${ico('mas')} Crear proceso</button></div>` : ''}</div>
      <div class="tabla-caja"><div class="scroll" tabindex="0" role="region" aria-label="Tabla desplazable"><table class="tarjetas-movil"><caption class="oculto">Procesos SERUMS</caption>
        <thead><tr><th>Proceso</th><th>Fase</th><th>Estado</th><th class="num">Avance</th><th>Inicio</th><th>Qué falta</th></tr></thead><tbody>${filas}</tbody></table></div></div>`);
  }

  /* ---------- Detalle de proceso en pasos (FR-023a, RI-015) ---------- */
  const ESTADO_PASO = { hecho: ['check', 'Completo', 'i-ok'], actual: ['reloj', 'En curso', 'i-info'], '': ['candado', 'Bloqueado', 'i-neutro'] };
  function proceso() {
    const lectura = st.rol !== 'admin';
    const nuevo = !!st.nuevo && st.abierto === 'nuevo';
    const nombre = nuevo ? st.nuevo : 'SERUMS 2027-I';
    const PASOS = nuevo ? D.pasos.map(([t], k) => [t, k === 0 ? 'actual' : '']) : D.pasos;
    const enCurso = PASOS.findIndex(([, e]) => e === 'actual');
    if (st.paso === null) st.paso = enCurso;
    const n = st.paso;
    const bloqueado = n !== 'historial' && PASOS[n][1] === '';
    const motivo = bloqueado ? `Se habilita cuando se complete «${PASOS[n - 1][0]}».` : '';
    const dis = bloqueado || lectura ? 'disabled' : '';
    const paneles = [
      `<section class="tarjeta"><h2>Configuración del proceso</h2><p class="sec peq" style="margin:6px 0 16px">Los pesos y las reglas son parámetros del proceso (constitución, principio III).</p>
        <form id="form-config" novalidate style="display:grid;gap:16px;grid-template-columns:repeat(auto-fit,minmax(220px,1fr))">
        <div class="campo"><label for="c1">Inicio de la convocatoria</label><input id="c1" type="text" value="${nuevo ? '' : '15/03/2027'}" placeholder="dd/mm/aaaa" ${lectura ? 'readonly' : ''}><span class="ayuda">Formato dd/mm/aaaa</span></div>
        <div class="campo"><label for="c2">Peso del promedio ponderado</label><input id="c2" type="number" value="${nuevo ? '' : 60}" ${lectura ? 'readonly' : ''}><span class="ayuda">Porcentaje del puntaje final</span></div>
        <div class="campo"><label for="c3">Peso del examen</label><input id="c3" type="number" value="${nuevo ? '' : 40}" ${lectura ? 'readonly' : ''}><span class="ayuda">Los dos pesos suman 100 %</span></div>
        <div class="campo"><label for="c4">Criterio de desempate</label><select id="c4" ${lectura ? 'disabled' : ''}><option>Mayor promedio ponderado</option><option>Mayor nota del examen</option></select></div>
        ${lectura ? '' : '<div class="acciones" style="grid-column:1/-1"><button class="btn btn-prim" type="submit">Guardar configuración</button></div>'}</form></section>`,
      nuevo ? `<section class="tarjeta"><h2>Oferta de plazas</h2><p class="sec" style="margin:6px 0 16px">Cada institución carga su oferta. El avance aparece aquí.</p><div class="vacio" style="padding:8px">${ilus.carpeta}<h3>Sin cargas todavía</h3><p>Las instituciones podrán cargar cuando la configuración esté guardada.</p></div></section>`
      : `<section class="tarjeta"><h2>Avance de carga por institución</h2><ul class="lista" style="margin-top:12px">${D.instituciones.map(([nom, r, pl, av, e]) => `<li><div class="t"><b>${esc(nom)}</b><span>${esc(r)} · <span class="num">${pl}</span> plazas</span>
        <div class="progreso" role="progressbar" aria-label="Carga de ${esc(nom)}" aria-valuenow="${av}" aria-valuemin="0" aria-valuemax="100" style="margin-top:8px"><i style="width:${av}%"></i></div></div>${insignia(e)}</li>`).join('')}</ul>
        <a class="btn btn-sec" href="#oferta" style="margin-top:16px">Ver la oferta completa</a></section>`,
      `<section class="tarjeta"><h2>Aprobación de la oferta</h2><p class="sec" style="margin:6px 0 16px">El Aprobador DIGEP revisa la oferta consolidada y la aprueba u observa.</p>
        <div class="acciones"><button class="btn btn-sec" ${dis}>Observar</button><button class="btn btn-prim" ${dis}>${ico('check')} Aprobar oferta</button></div></section>`,
      `<section class="tarjeta"><h2>Padrón de postulantes</h2><p class="sec" style="margin:6px 0 16px">Dos administradores distintos cargan el padrón y el sistema compara las dos cargas.</p><div class="vacio" style="padding:8px">${ilus.carpeta}</div>
        <div class="acciones"><button class="btn btn-prim" ${dis}>${ico('cargas')} Cargar el padrón</button></div></section>`,
      `<section class="tarjeta"><h2>Aprobación del padrón</h2><p class="sec" style="margin:6px 0 16px">El Aprobador DIGEP confirma el padrón después de la doble carga.</p>
        <div class="acciones"><button class="btn btn-prim" ${dis}>${ico('check')} Aprobar padrón</button></div></section>`,
      `<section class="tarjeta"><h2>Huellas de integridad</h2><p class="sec" style="margin:6px 0 16px">Se publican cuando la oferta y el padrón quedan confirmados.</p>
        <div class="aviso a-info">${ico('huella')}<div><strong>Sin huellas todavía</strong><span class="peq">La primera se genera al aprobar la oferta.</span></div></div></section>`,
    ];
    const historial = `<section class="tarjeta"><h2>Historial y auditoría</h2><ul class="lista" style="margin-top:12px">
        ${nuevo ? `<li>${ico('reloj')}<div class="t"><b>Creó el proceso</b><span>ana.quispe · hoy</span></div></li></ul></section>` : `<li>${ico('reloj')}<div class="t"><b>Cambió el criterio de desempate</b><span>ana.quispe · 05/12/2026 11:20</span></div></li>
        <li>${ico('reloj')}<div class="t"><b>Creó el proceso</b><span>ana.quispe · 01/12/2026 08:02</span></div></li></ul></section>`}`;
    const nav = `<nav class="pasos-nav" aria-label="Pasos del proceso"><ol>${PASOS.map(([t, e], k) => {
      const [ic, txt, cls] = ESTADO_PASO[e];
      return `<li><button type="button" data-paso="${k}" class="p-${e || 'bloq'}" ${k === n ? 'aria-current="step"' : ''}><span class="p-num">${e === 'hecho' ? ico('check') : e === '' ? ico('candado') : k + 1}</span><span class="p-t"><b>${esc(t)}</b><span class="insignia ${cls}">${txt}</span></span></button></li>`;
    }).join('')}</ol></nav>`;
    const pie = n === 'historial' ? `<div class="pasos-pie"><button class="btn btn-sec" data-paso="${enCurso}">${ico('contraer')} Volver al paso en curso</button></div>`
      : `<div class="pasos-pie">${n > 0 ? `<button class="btn btn-sec" data-paso="${n - 1}">${ico('contraer')} Anterior: ${esc(D.pasos[n - 1][0])}</button>` : '<span></span>'}
        <span class="sec peq">Paso ${n + 1} de ${D.pasos.length}</span>
        ${n < D.pasos.length - 1 ? `<button class="btn btn-prim" data-paso="${n + 1}">Siguiente: ${esc(D.pasos[n + 1][0])} ${ico('der')}</button>` : '<span></span>'}</div>`;
    const creado = nuevo && st.recienCreado ? `<div class="aviso a-ok" role="status">${ico('check')}<div><strong>Proceso ${esc(nombre)} creado</strong><span class="peq">Empiece por la configuración. Los demás pasos se habilitan en orden.</span></div></div>` : '';
    st.recienCreado = false;
    const cuerpo = `${creado}<div class="encabezado"><div><div class="tit"><h1>${esc(nombre)}</h1>${insignia('EN_PREPARACION')}</div><p>Proceso en preparación · paso ${enCurso + 1} de ${D.pasos.length}</p></div>
        <div class="acciones"><button class="btn btn-sec" data-paso="historial" ${n === 'historial' ? 'aria-current="page"' : ''}>${ico('reloj')} Historial</button></div></div>
      ${nav}
      <div class="paso-cuerpo" id="paso-cuerpo" tabindex="-1">
        ${bloqueado ? `<div class="aviso a-info">${ico('candado')}<div><strong>Este paso aún no está disponible</strong><span class="peq">${esc(motivo)} Puede revisarlo, pero sus acciones están bloqueadas.</span></div></div>` : ''}
        ${n === 'historial' ? historial : paneles[n]}
      </div>${pie}`;
    return armazon('proceso', miga([['Inicio', 'tablero'], ['Procesos', 'procesos'], [nombre, 'proceso']]), cuerpo);
  }

  /* ---------- Oferta de 15 000 plazas: tabla paginada (US6, FR-021a) ---------- */
  let ofertaFiltrada = [];
  function filtrarOferta() {
    const { q, reg, prof, orden, dir } = st.oferta;
    const qq = q.trim().toLowerCase();
    ofertaFiltrada = D.oferta.filter((o) => (!reg || o.reg === reg) && (!prof || o.prof === prof) && (!qq || o.est.toLowerCase().includes(qq) || o.cod.includes(qq)));
    ofertaFiltrada.sort((a, b) => (a[orden] > b[orden] ? dir : a[orden] < b[orden] ? -dir : 0));
  }
  function oferta() {
    const cols = [['cod', 'Código', ''], ['est', 'Establecimiento', ''], ['reg', 'Región', ''], ['prof', 'Profesión', ''], ['mod', 'Modalidad', ''], ['gd', 'Grado', 'num'], ['plazas', 'Plazas', 'num']];
    const compacta = document.documentElement.dataset.densidad === 'compacta';
    const titulo = st.rol === 'institucion' ? 'Oferta de su institución' : 'Oferta 2027-I';
    const acc = st.rol === 'digep' ? `<button class="btn btn-sec" data-dialogo="observar">Observar</button><button class="btn btn-prim" data-dialogo="aprobar">${ico('check')} Aprobar oferta</button>`
      : st.rol === 'auditor' ? '' : `<button class="btn btn-sec">${ico('descargar')} Descargar plantilla</button><a class="btn btn-prim" href="#carga-errores">${ico('cargas')} Cargar nueva versión</a>`;
    const cuerpo = `<div class="encabezado"><div><div class="tit"><h1>${titulo}</h1>${insignia('PENDIENTE')}</div><p>15 000 plazas sintéticas para probar la tabla grande.</p></div><div class="acciones">${acc}</div></div>
      <div class="filtros" role="search" aria-label="Filtrar la oferta">
        <div class="buscar-pill"><label class="oculto" for="f-q">Buscar código o lugar</label>${ico('buscar')}<input id="f-q" type="search" value="${esc(st.oferta.q)}" placeholder="Buscar código o lugar"></div>
        <div class="chip-sel"><label class="oculto" for="f-reg">Región</label><select id="f-reg" class="${st.oferta.reg ? 'activo' : ''}"><option value="">Todas las regiones</option>${D.regiones.map((r) => `<option ${r === st.oferta.reg ? 'selected' : ''}>${r}</option>`).join('')}</select></div>
        <div class="chip-sel"><label class="oculto" for="f-prof">Profesión</label><select id="f-prof" class="${st.oferta.prof ? 'activo' : ''}"><option value="">Todas las profesiones</option>${D.profesiones.map((r) => `<option ${r === st.oferta.prof ? 'selected' : ''}>${r}</option>`).join('')}</select></div>
        <div class="densidad" role="group" aria-label="Densidad de la tabla">
          <button data-densidad="comoda" aria-pressed="${!compacta}">Cómoda</button><button data-densidad="compacta" aria-pressed="${compacta}">Compacta</button></div>
      </div>
      <div class="tabla-caja">
        <div class="scroll" id="caja-oferta">
          <table aria-rowcount="0" id="t-oferta"><caption class="oculto">Oferta de plazas</caption>
            <thead><tr>${cols.map(([k, t, c]) => `<th class="${c}" aria-sort="${st.oferta.orden === k ? (st.oferta.dir > 0 ? 'ascending' : 'descending') : 'none'}"><button data-orden="${k}">${esc(t)} ${ico('ordenar')}</button></th>`).join('')}</tr></thead>
            <tbody id="cuerpo-oferta"></tbody></table>
          <div id="vacio-oferta" hidden class="vacio">${ilus.carpeta}<h2>No hay plazas con esos filtros</h2><p>Ninguna plaza coincide con la búsqueda. Quite un filtro o cambie el texto.</p><button class="btn btn-sec" id="quitar-filtros">Quitar los filtros</button></div>
        </div>
        <div class="tabla-pie" id="pie-oferta"></div>
      </div>`;
    return armazon('oferta', miga([['Inicio', 'tablero'], ['Procesos', 'procesos'], ['Oferta de plazas', 'oferta']]), cuerpo, { ancho: true });
  }
  /* Listas desplegables con el mismo estilo del menú «Calendarios»: un botón y una lista de vidrio.
     El <select> real se conserva oculto: guarda el valor y emite «change» como antes. */
  function mejorarSelects() {
    document.querySelectorAll('select:not([data-mejorado])').forEach((sel) => {
      sel.dataset.mejorado = '1';
      const caja = document.createElement('div'); caja.className = 'lista-d';
      if (sel.className) caja.classList.add(...sel.classList);
      const idL = 'ld-' + (sel.id || Math.random().toString(36).slice(2));
      const etq = sel.id && document.querySelector(`label[for="${sel.id}"]`);
      const nombre = sel.getAttribute('aria-label') || (etq ? etq.textContent.trim() : '');
      caja.innerHTML = `<button type="button" class="lista-d-btn" aria-haspopup="listbox" aria-expanded="false" aria-controls="${idL}"><span class="lista-d-val"></span>${ico('abajo')}</button>
        <ul class="lista-d-menu submenu" role="listbox" id="${idL}" tabindex="-1" hidden ${nombre ? `aria-label="${esc(nombre)}"` : ''}></ul>`;
      sel.after(caja); caja.prepend(sel);
      sel.tabIndex = -1; sel.setAttribute('aria-hidden', 'true'); sel.classList.add('lista-d-nativo');
      const btn = caja.querySelector('button'), menu = caja.querySelector('ul'), val = caja.querySelector('.lista-d-val');
      if (nombre) btn.setAttribute('aria-label', nombre);
      if (etq) etq.addEventListener('click', (e) => { e.preventDefault(); btn.focus(); });
      const opciones = () => [...sel.options];
      const sync = () => { val.textContent = sel.selectedOptions[0]?.textContent || ''; if (nombre) btn.setAttribute('aria-label', `${nombre}: ${val.textContent}`); };
      const pintarMenu = () => {
        menu.innerHTML = opciones().map((o, i) => `<li role="option" id="${idL}-${i}" data-i="${i}" aria-selected="${o.selected}" class="${o.selected ? 'activa' : ''}">${esc(o.textContent)}</li>`).join('');
      };
      let foco = 0;
      const marcar = (i) => { foco = Math.max(0, Math.min(opciones().length - 1, i)); menu.querySelectorAll('li').forEach((li, k) => li.classList.toggle('foco', k === foco)); menu.setAttribute('aria-activedescendant', `${idL}-${foco}`); menu.querySelector(`[data-i="${foco}"]`)?.scrollIntoView({ block: 'nearest' }); };
      const abrir = () => { document.querySelectorAll('.lista-d.abierta').forEach((c) => c !== caja && c.cerrar()); pintarMenu(); menu.hidden = false; caja.classList.add('abierta'); btn.setAttribute('aria-expanded', 'true'); marcar(sel.selectedIndex); menu.focus(); };
      const cerrar = (volver) => { menu.hidden = true; caja.classList.remove('abierta'); btn.setAttribute('aria-expanded', 'false'); if (volver) btn.focus(); };
      caja.cerrar = cerrar;
      const elegir = (i) => { if (sel.selectedIndex !== i) { sel.selectedIndex = i; sync(); sel.dispatchEvent(new Event('change', { bubbles: true })); } cerrar(true); };
      btn.addEventListener('click', () => (menu.hidden ? abrir() : cerrar(true)));
      btn.addEventListener('keydown', (e) => { if (['ArrowDown', 'ArrowUp', 'Enter', ' '].includes(e.key)) { e.preventDefault(); abrir(); } });
      menu.addEventListener('click', (e) => { const li = e.target.closest('li[data-i]'); if (li) elegir(+li.dataset.i); });
      menu.addEventListener('keydown', (e) => {
        if (e.key === 'ArrowDown') { e.preventDefault(); marcar(foco + 1); }
        else if (e.key === 'ArrowUp') { e.preventDefault(); marcar(foco - 1); }
        else if (e.key === 'Home') { e.preventDefault(); marcar(0); }
        else if (e.key === 'End') { e.preventDefault(); marcar(opciones().length - 1); }
        else if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); elegir(foco); }
        else if (e.key === 'Escape') { e.preventDefault(); cerrar(true); }
        else if (e.key === 'Tab') cerrar(false);
      });
      sel.addEventListener('change', sync);
      new MutationObserver(sync).observe(sel, { childList: true, subtree: true, attributes: true });
      const desc = Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value');
      Object.defineProperty(sel, 'value', { get() { return desc.get.call(this); }, set(v) { desc.set.call(this, v); sync(); } });
      sync();
    });
  }
  document.addEventListener('click', (e) => { document.querySelectorAll('.lista-d.abierta').forEach((c) => { if (!c.contains(e.target)) c.cerrar(false); }); });
  function pintarFilas() {
    const tb = $('#cuerpo-oferta'); if (!tb) return;
    const total = ofertaFiltrada.length, tam = st.porPagina;
    const paginas = Math.max(1, Math.ceil(total / tam));
    st.oferta.pag = Math.min(Math.max(1, st.oferta.pag), paginas);
    const ini = (st.oferta.pag - 1) * tam, fin = Math.min(total, ini + tam);
    $('#t-oferta').setAttribute('aria-rowcount', total + 1);
    $('#vacio-oferta').hidden = total > 0;
    $('#vacio-oferta').style.display = total > 0 ? 'none' : '';
    const filas = [];
    for (let i = ini; i < fin; i++) {
      const o = ofertaFiltrada[i];
      filas.push(`<tr aria-rowindex="${i + 2}"><td class="num">${o.cod}</td><td><span class="trunc" title="${esc(o.est)}">${esc(o.est)}</span></td><td>${o.reg}</td><td>${o.prof}</td><td>${o.mod}</td><td class="num"><span class="gd">GD-${o.gd}</span></td><td class="num">${o.plazas}</td></tr>`);
    }
    tb.innerHTML = filas.join('');
    const f = (x) => x.toLocaleString('es-PE');
    const p = st.oferta.pag;
    const b = (dest, et, ic, off) => `<button type="button" class="btn btn-sec btn-ico" data-pag="${dest}" aria-label="${et}" title="${et}" ${off ? 'disabled' : ''}>${ic}</button>`;
    $('#pie-oferta').innerHTML = total === 0 ? '' : `<span id="conteo" aria-live="polite">Filas ${f(ini + 1)} a ${f(fin)} de ${f(total)}</span>
      <div class="pag-tam"><label for="por-pagina">Filas por página</label><select id="por-pagina">${[25, 50, 100].map((t) => `<option ${t === tam ? 'selected' : ''}>${t}</option>`).join('')}</select></div>
      <nav class="paginacion" aria-label="Paginación">${b(1, 'Primera página', ico('contraer') + ico('contraer'), p === 1)}${b(p - 1, 'Página anterior', ico('contraer'), p === 1)}
        <span class="pag-actual">Página ${f(p)} de ${f(paginas)}</span>${b(p + 1, 'Página siguiente', ico('der'), p === paginas)}${b(paginas, 'Última página', ico('der') + ico('der'), p === paginas)}</nav>`;
    mejorarSelects();
  }

  /* ---------- Carga con errores ---------- */
  function cargaErrores() {
    const filas = D.erroresCarga.map(([f, c, v, q, r]) => `<tr><td class="num">${f}</td><td><code>${esc(c)}</code></td><td>${v ? esc(v) : '<span class="sec">(vacío)</span>'}</td><td class="problema">${esc(q)}</td><td>${esc(r)}</td></tr>`).join('');
    return armazon('carga-errores', miga([['Inicio', 'tablero'], ['Cargas', 'carga-errores'], ['Resultado de la carga', 'carga-errores']]), `
      <div class="encabezado"><div><h1 class="archivo">oferta-cangallo-2027.csv</h1><p>Red de Salud Cangallo · SERUMS 2027-I · cargado hoy 10:14. No se guardó ninguna fila: corrija las filas indicadas y cargue el archivo de nuevo.</p></div>
        <div class="acciones"><button class="btn btn-sec" id="copiar-errores">${ico('copiar')} Copiar errores</button><label class="btn btn-prim" for="archivo">${ico('cargas')} Subir archivo corregido</label></div></div>
      <div class="franja vidrio" role="group" aria-label="Resumen de la carga">${celda('Filas leídas', 312)}${celda('Filas correctas', 307)}${celda('Filas con errores', 5, { peligro: true })}${celda('Errores en total', 6)}</div>
      <div class="tabla-caja"><div class="scroll" tabindex="0" role="region" aria-label="Tabla desplazable"><table class="tarjetas-movil"><caption class="oculto">Errores de la carga</caption>
        <thead><tr><th class="num">Fila</th><th>Columna</th><th>Valor</th><th>Problema</th><th>Cómo corregirlo</th></tr></thead><tbody>${filas}</tbody></table></div>
        <div class="tabla-pie"><span>6 errores en 5 filas</span><span>Las demás filas están bien</span></div></div>
      <section class="tarjeta redonda" aria-labelledby="t-sub"><h2 id="t-sub">Cargar el archivo corregido</h2>
        <div class="soltar" style="margin-top:16px">${ico('cargas')}<b>Arrastre aquí su archivo CSV</b><span class="sec peq">o elíjalo desde su equipo · máximo 10 MB</span>
          <label class="btn btn-sec" for="archivo">Elegir archivo</label><input id="archivo" type="file" accept=".csv" class="oculto"></div></section>`);
  }

  /* ---------- Padrón: dos administradores cargan por separado y se comparan ---------- */
  function padron() {
    const dif = [['1 207', 'Documento', '4••••127', '4••••172'], ['2 044', 'Nota del examen', '15,40', '14,50'], ['3 118', 'Universidad', 'UNSCH', 'UNSAAC']];
    const acciones = st.rol === 'digep'
      ? `<button class="btn btn-sec" data-dialogo="observar">Observar</button><button class="btn btn-prim" disabled>Aprobar padrón</button>`
      : `<button class="btn btn-sec">${ico('descargar')} Descargar diferencias</button><button class="btn btn-prim" data-dialogo="segunda">Subir de nuevo</button>`;
    return armazon('padron', miga([['Inicio', 'tablero'], ['Procesos', 'procesos'], ['Comparación de cargas', 'padron']]), `
      <div class="encabezado"><div><div class="tit"><h1>Padrón 2026-II</h1><span class="insignia i-error">3 diferencias</span></div><p>Dos administradores cargan el mismo padrón por separado. Se puede aprobar solo cuando las dos cargas coinciden.</p></div><div class="acciones">${acciones}</div></div>
      <div class="cargas2">
        <section class="carga" aria-labelledby="c1t"><div class="fila1">${ico('archivo')}<h2 id="c1t">Primera carga, Ana Quispe</h2><span class="insignia i-ok">Registrada</span></div><p class="peq">04/12/2026 16:20 · 3 412 filas</p></section>
        <section class="carga mal" aria-labelledby="c2t"><div class="fila1">${ico('archivo')}<h2 id="c2t">Segunda carga, Carlos Rojas</h2><span class="insignia">No coincide</span></div><p class="peq">05/12/2026 09:02 · 3 412 filas</p></section>
      </div>
      <div class="tabla-caja"><div class="scroll" tabindex="0" role="region" aria-label="Tabla desplazable"><table class="tarjetas-movil"><caption class="oculto">Diferencias entre las dos cargas</caption>
        <thead><tr><th class="num">Fila</th><th>Campo</th><th>Primera carga</th><th>Segunda carga</th></tr></thead>
        <tbody>${dif.map(([f, c, x, y]) => `<tr><td class="num">${f}</td><td>${c}</td><td><span class="valor">${x}</span></td><td><span class="valor mal">${y}</span></td></tr>`).join('')}</tbody></table></div>
        <div class="tabla-pie"><span>3 diferencias en 3 412 filas</span><span>Documento enmascarado (RNF-11)</span></div></div>`);
  }

  /* ---------- Correcciones por resolución ---------- */
  function correcciones() {
    const puede = st.rol === 'admin';
    const filas = D.reaperturas.map(([r, f, p, m, e]) => `<tr><td class="num">${r}</td><td>${f}</td><td>${p}</td><td><span class="trunc" title="${esc(m)}">${esc(m)}</span></td><td>${insignia(e)}</td></tr>`).join('');
    return armazon('correcciones', miga([['Inicio', 'tablero'], ['Correcciones', 'correcciones']]), `
      <div class="encabezado"><div><h1>Correcciones por resolución</h1><p>Toda reapertura necesita una resolución y la aprobación DIGEP.</p></div></div>
      ${puede ? `<section class="tarjeta" aria-labelledby="t-reg"><h2 id="t-reg">Registrar una resolución</h2>
        <form id="form-res" novalidate style="display:grid;gap:16px;grid-template-columns:repeat(auto-fit,minmax(220px,1fr));margin-top:16px">
          <div class="campo"><label for="r1">Número de resolución</label><input id="r1" type="text" placeholder="0000-2026"></div>
          <div class="campo"><label for="r2">Proceso</label><select id="r2"><option>SERUMS 2026-II</option><option>SERUMS 2027-I</option></select></div>
          <div class="campo" style="grid-column:1/-1"><label for="r3">Qué se corrige</label><textarea id="r3" placeholder="Describa el cambio en una o dos frases"></textarea></div>
          <div class="acciones" style="grid-column:1/-1"><button class="btn btn-prim" type="submit">Ver vista previa de los cambios</button></div></form></section>` : ''}
      <section aria-labelledby="t-hist"><h2 id="t-hist" style="margin-bottom:12px">Historial de reaperturas</h2>
        <div class="tabla-caja"><div class="scroll" tabindex="0" role="region" aria-label="Tabla desplazable"><table class="tarjetas-movil"><thead><tr><th class="num">Resolución</th><th>Fecha</th><th>Proceso</th><th>Motivo</th><th>Estado</th></tr></thead><tbody>${filas}</tbody></table></div></div></section>
      ${st.rol === 'digep' ? `<div class="acciones"><button class="btn btn-sec" data-dialogo="observar">Observar la reapertura 0412-2026</button><button class="btn btn-prim" data-dialogo="aprobar">${ico('check')} Aprobar la reapertura</button></div>` : ''}`);
  }

  /* ---------- Avisos de integridad ---------- */
  function avisos() {
    const lista = D.avisos.filter((a) => st.avisoFiltro === 'todos' || (st.avisoFiltro === 'abiertos' ? a.sev === 'ABIERTO' : a.sev === 'CERRADO' && false));
    const items = lista.length ? lista.map((a) => `<li class="tarjeta" style="display:grid;gap:8px"><div style="display:flex;gap:12px;align-items:center;flex-wrap:wrap">${ico(a.sev === 'ABIERTO' ? 'alerta' : 'check')}<b style="flex:1">${esc(a.titulo)}</b>${insignia(a.sev)}</div>
      <p class="sec peq">${esc(a.id)} · ${esc(a.proc)} · ${esc(a.fecha)}</p><p>${esc(a.det)}</p></li>`).join('')
      : `<li class="tarjeta vacio">${ilus.botiquin}<h2>No hay avisos con este filtro</h2><p>Ningún aviso coincide. Elija «Todos» para ver la lista completa.</p><button class="btn btn-sec" data-filtro-aviso="todos">Ver todos</button></li>`;
    return armazon('avisos', miga([['Inicio', 'tablero'], ['Avisos de integridad', 'avisos']]), `
      <div class="encabezado"><div><h1>Avisos de integridad</h1><p>El sistema avisa cuando una huella publicada no coincide o una carga se repite.</p></div></div>
      <div class="pestanas" role="tablist" aria-label="Filtrar avisos">${[['todos', 'Todos'], ['abiertos', 'Abiertos'], ['vacio', 'Sin resolver de 2025']].map(([k, t]) => `<button role="tab" aria-selected="${st.avisoFiltro === k}" data-filtro-aviso="${k}">${t}</button>`).join('')}</div>
      <ul class="lista" style="gap:12px">${items}</ul>`);
  }

  /* ---------- Auditoría ---------- */
  function auditoria() {
    const filas = D.auditoria.map(([f, u, r, a, o, res]) => `<tr><td class="num">${f}</td><td>${esc(u)}</td><td>${esc(r)}</td><td>${esc(a)}</td><td><span class="trunc" title="${esc(o)}">${esc(o)}</span></td><td>${res.startsWith('Rechaz') || res.startsWith('Aviso') ? `<span class="insignia i-error">${esc(res)}</span>` : `<span class="insignia i-ok">${esc(res)}</span>`}</td></tr>`).join('');
    return armazon('auditoria', miga([['Inicio', 'tablero'], ['Auditoría', 'auditoria']]), `
      <div class="encabezado"><div><h1>Auditoría</h1><p>Registro de acciones sensibles. No admite cambios ni borrados (RNF-12).</p></div></div>
      <div class="tabla-caja"><div class="tabla-barra" role="search">
        <div class="campo"><label for="a1">Usuario o acción</label><input id="a1" type="search" placeholder="Por ejemplo: aprobó"></div>
        <div class="campo chico"><label for="a2">Desde</label><input id="a2" type="text" value="01/12/2026"></div>
        <div class="campo chico"><label for="a3">Hasta</label><input id="a3" type="text" value="12/12/2026"></div>
        <button class="btn btn-sec">${ico('buscar')} Consultar</button></div>
        <div class="scroll" tabindex="0" role="region" aria-label="Tabla desplazable"><table class="tarjetas-movil"><caption class="oculto">Registro de auditoría</caption>
        <thead><tr><th class="num">Fecha y hora</th><th>Usuario</th><th>Rol</th><th>Acción</th><th>Objeto</th><th>Resultado</th></tr></thead><tbody>${filas}</tbody></table></div>
        <div class="tabla-pie"><span>6 de 1 284 registros</span><span>Integridad del registro verificada hoy 08:00</span></div></div>`);
  }

  /* ---------- Inicio de sesión (US7): foto completa, titular y panel de vidrio a la derecha ---------- */
  const marcoAcceso = (hero, caja) => `<div class="acceso"><video class="fondo-video" muted loop playsinline preload="auto" aria-hidden="true" tabindex="-1"></video>
    <header class="tope"><nav aria-label="Enlaces públicos"><ul class="enlaces"><li><a href="#acceso">Inicio</a></li><li class="desplegable"><button type="button" class="abre-menu" aria-expanded="false" aria-controls="menu-cal">Calendarios${ico('abajo')}</button><ul class="submenu" id="menu-cal" hidden><li><a href="#acceso">SERUMS 2027-I</a></li><li><a href="#acceso">SERUMS 2026-II</a></li><li><a href="#acceso">SERUMS 2026-I</a></li></ul></li><li><a href="#acceso">Preguntas frecuentes</a></li><li><a href="#acceso">Página pública</a></li></ul></nav>
      ${logo('sobre-foto')}<div class="der"><button type="button" id="tema" class="tema-btn" aria-label="Cambiar a tema oscuro">${ico('luna')}${ico('sol')}</button><a class="btn-postulante" href="#acceso" title="Inscripción para postulantes"><span class="oculto">Soy postulante: </span>Ir a la inscripción${ico('flecha')}</a></div></header>
    <main class="zona" id="contenido-principal" tabindex="-1">${hero}${caja}</main>${avisoProto()}<button type="button" class="pausa-fondo" id="pausa-fondo" aria-pressed="false">${ico('pausa')}${ico('reproducir')}<span class="oculto">Pausar la animación del fondo</span></button></div>`;
  function acceso() {
    return marcoAcceso(`<section class="hero" aria-labelledby="t-hero"><p class="estado-insc abierta"><span class="punto" aria-hidden="true"></span>Inscripción abierta</p>
        <h1 id="t-hero">Cada plaza,<br><span class="tinte">con reglas claras.</span></h1></section>`,
    `<div class="col-acceso"><section class="caja vidrio" aria-labelledby="t-acc"><div class="cab-caja"><span>Acceso del personal</span><span>Paso 1 de 2</span></div>
        <div class="titulo-caja"><h2 id="t-acc" data-titulo>Iniciar sesión</h2><p class="sec">Use la cuenta que le asignó el administrador.</p></div>
        <div id="msg-acceso"></div>
        <form id="form-acceso" novalidate class="form-acceso">
          <div class="campo"><label for="u">Usuario</label><input id="u" type="text" autocomplete="username" aria-describedby="u-e"><span class="falla" id="u-e" hidden></span></div>
          <div class="campo"><label for="c">Contraseña</label><div class="con-boton"><input id="c" type="password" autocomplete="current-password" aria-describedby="c-e"><button type="button" class="ver-clave" id="ver-clave" aria-pressed="false" aria-label="Mostrar contraseña" title="Mostrar contraseña">${ico('ojo')}${ico('ojoNo')}</button></div><span class="falla" id="c-e" hidden></span></div>
          <div class="opciones"><label class="check"><input type="checkbox" id="recordar"> Recordar usuario</label><a href="#acceso">¿Olvidó su contraseña?</a></div>
          <button class="btn btn-prim" type="submit">Ingresar</button>
        </form></section>
</div>`);
  }
  function sesionCerrada() {
    return marcoAcceso(`<section class="hero" aria-labelledby="t-hero"><h1 id="t-hero">Su sesión terminó. Sus cambios guardados siguen ahí.</h1></section>`,
      `<section class="caja vidrio centrada" aria-labelledby="t-sc"><div class="cab-caja"><span>Acceso del personal</span></div>
        <div class="aviso a-info" role="alert">${ico('reloj')}<div><strong id="t-sc" data-titulo>Su sesión se cerró por inactividad</strong>Pasaron 15 minutos sin actividad. Por seguridad, vuelva a iniciar sesión. No se perdió ningún cambio guardado.</div></div>
        <a class="btn btn-prim" href="#acceso">Volver a iniciar sesión</a></section>`);
  }

  /* ---------- Sistema de diseño (FR-001 a FR-005) ---------- */
  function sistema() {
    const tokens = ['fondo', 'sup', 'sup-2', 'texto', 'texto-2', 'acento', 'prim', 'borde', 'error', 'exito', 'info-fondo', 'error-fondo'];
    const cs = getComputedStyle(document.documentElement);
    const muestras = tokens.map((t) => `<div class="muestra"><i style="background:var(--${t})"></i><div><b>${t}</b><br><code>${cs.getPropertyValue('--' + t).trim()}</code></div></div>`).join('');
    const escala = [['--f-xxl · 36', 'Título de tablero', 'font-size:var(--f-xxl);font-weight:600;letter-spacing:-.03em'], ['--f-xl · 26', 'Título de página', 'font-size:var(--f-xl);font-weight:600;letter-spacing:-.02em'], ['--f-l · 20', 'Título de sección', 'font-size:var(--f-l);font-weight:600'], ['--f-m · 16', 'Texto normal de lectura', ''], ['--f-s · 14', 'Texto de tablas y botones', 'font-size:var(--f-s)'], ['--f-xs · 13', 'Ayudas y notas', 'font-size:var(--f-xs)'], ['cifras', '0123456789 · 39 874', 'font-variant-numeric:tabular-nums;font-size:var(--f-l)']]
      .map(([c, t, s]) => `<p><code>${c}</code><span style="${s}">${t}</span></p>`).join('');
    return armazon('sistema', miga([['Inicio', 'tablero'], ['Sistema de diseño', 'sistema']]), `
      <div class="encabezado"><div><h1>Sistema de diseño</h1><p>Colores, tipografía Inter, espacios, componentes e íconos. Cambie el tema arriba para ver sus valores.</p></div></div>
      <section class="tarjeta" aria-labelledby="s1"><h2 id="s1">Paleta del tema actual</h2><p class="sec peq" style="margin:6px 0 16px">Base azul marino y azul; rojo solo para errores; sin amarillo ni ámbar en ningún tema.</p><div class="muestras">${muestras}</div></section>
      <section class="tarjeta" aria-labelledby="s2"><h2 id="s2">Tipografía</h2><div class="escala" style="margin-top:12px">${escala}</div></section>
      <section class="tarjeta" aria-labelledby="s3"><h2 id="s3">Componentes</h2><div style="display:grid;gap:20px;margin-top:16px">
        <div class="fila-comp"><button class="btn btn-prim">Principal</button><button class="btn btn-sec">Secundario</button><button class="btn btn-fant">Fantasma</button><button class="btn btn-peligro">Peligro</button><button class="btn btn-prim" disabled>Desactivado</button></div>
        <div class="fila-comp">${insignia('EN_PREPARACION')}${insignia('APROBADA')}${insignia('OBSERVADA')}${insignia('BORRADOR')}</div>
        <div style="display:grid;gap:12px;grid-template-columns:repeat(auto-fit,minmax(240px,1fr))">
          <div class="aviso a-info">${ico('info')}<div><strong>Información</strong>Un dato que ayuda.</div></div>
          <div class="aviso a-ok">${ico('check')}<div><strong>Listo</strong>La oferta se aprobó.</div></div>
          <div class="aviso a-error">${ico('error')}<div><strong>Error</strong>Qué pasó y cómo resolverlo.</div></div>
          <div class="aviso a-info">${ico('alerta')}<div><strong>Atención</strong>Se distingue por ícono y texto, sin amarillo.</div></div></div>
        <div style="display:grid;gap:16px;grid-template-columns:repeat(auto-fit,minmax(220px,1fr))">
          <div class="campo"><label for="d1">Campo de texto</label><input id="d1" type="text" placeholder="Escriba aquí"><span class="ayuda">Texto de ayuda</span></div>
          <div class="campo"><label for="d2">Con error</label><input id="d2" type="text" value="-2" aria-invalid="true" aria-describedby="d2e"><span class="falla" id="d2e">${ico('error')} Escriba un número mayor que cero.</span></div>
          <div class="campo"><label for="d3">Selector</label><select id="d3"><option>Remunerada</option><option>Equivalente</option></select></div>
          <label class="check"><input type="checkbox" checked> Casilla de verificación</label></div>
        <div class="fila-comp"><button class="btn btn-sec" data-dialogo="aprobar">Abrir un diálogo</button><div class="progreso" style="width:240px" role="progressbar" aria-label="Ejemplo de progreso" aria-valuenow="62" aria-valuemin="0" aria-valuemax="100"><i style="width:62%"></i></div></div>
      </div></section>
      <section class="tarjeta" aria-labelledby="s4"><h2 id="s4">Íconos de línea</h2><div class="iconos" style="margin-top:16px">${Object.keys(P).map((k) => `<div>${ico(k)}${k}</div>`).join('')}</div></section>
      <section class="tarjeta" aria-labelledby="s5"><h2 id="s5">Ilustraciones y logo</h2><div class="fila-comp" style="margin-top:16px;gap:32px">${ilus.botiquin}${ilus.carpeta}<div style="color:var(--texto)">${logo()}</div></div></section>
      <section class="tarjeta" aria-labelledby="s6"><h2 id="s6">Los tres temas</h2><div class="temas3" style="margin-top:16px">
        <div style="background:#fff;color:#0b1628;border-color:#dde3ec"><b>Claro</b><span style="color:#475467">Texto secundario 7,7:1</span><span style="color:#1d52da">Acento 6,4:1</span></div>
        <div style="background:#111c2e;color:#e8eef7;border-color:#253553"><b>Oscuro</b><span style="color:#a9b6ca">Texto secundario 8,3:1</span><span style="color:#8cb0ff">Acento 8,0:1</span></div>
        <div style="background:#000;color:#fff;border:2px solid #fff"><b>Alto contraste</b><span>Texto 21:1</span><span style="color:#7fe3ff">Acento cian 14,3:1</span></div></div></section>`);
  }

  function sinAcceso(n) {
    return armazon('', miga([['Inicio', 'tablero'], [n, '']]), `<div class="tarjeta vacio">${ilus.carpeta}<h1>No tiene acceso a esta sección</h1>
      <p>Su rol no puede abrir «${esc(n)}». Si cree que es un error, pida el acceso al administrador funcional.</p><a class="btn btn-prim" href="#tablero">Ir a su tablero</a></div>`);
  }

  /* ---------- Diálogos ---------- */
  const DIALOGOS = {
    aprobar: ['¿Aprobar esta decisión?', 'Al aprobar, el cambio queda registrado con su nombre en la auditoría y no se puede deshacer desde esta pantalla.', 'Aprobar', 'btn-prim'],
    observar: ['Observar y devolver', '<div class="campo"><label for="obs">Motivo de la observación</label><textarea id="obs" placeholder="Explique qué debe corregirse"></textarea></div>', 'Enviar observación', 'btn-prim'],
    enviar: ['¿Enviar el padrón a aprobación?', 'El Aprobador DIGEP revisará las 167 diferencias. Mientras tanto no podrá cargar otra versión.', 'Enviar', 'btn-prim'],
    segunda: ['Subir la segunda carga de nuevo', 'Debe subirla un administrador distinto de quien hizo la primera. El sistema vuelve a comparar las dos cargas fila por fila.', 'Entendido', 'btn-prim'],
    ajustes: ['Ajustes de visualización', () => `<div style="display:grid;gap:16px"><div class="campo"><label for="tema-ajustes">Tema</label><select id="tema-ajustes">${OPC_TEMA.replace(`value="${document.documentElement.dataset.tema}"`, `value="${document.documentElement.dataset.tema}" selected`)}</select></div>
      <div class="campo"><label for="densidad-ajustes">Densidad de las tablas</label><select id="densidad-ajustes"><option value="comoda">Cómoda</option><option value="compacta" ${document.documentElement.dataset.densidad === 'compacta' ? 'selected' : ''}>Compacta</option></select><span class="ayuda">Se recuerda en este dispositivo.</span></div></div>`, 'Listo', 'btn-prim'],
    nuevo: ['Crear proceso', '<div style="display:grid;gap:16px;grid-template-columns:1fr 1fr"><div class="campo"><label for="np-anio">Año</label><input id="np-anio" type="number" value="2027" min="2020" max="2100"></div><div class="campo"><label for="np-per">Periodo</label><select id="np-per"><option>I</option><option selected>II</option></select></div></div><p class="sec peq" style="margin-top:12px">El proceso se crea en preparación. Después registra su configuración.</p>', 'Crear proceso', 'btn-prim'],
  };
  function abrirDialogo(k) {
    const [t, c0, ok, cls] = DIALOGOS[k];
    const cuerpo = typeof c0 === 'function' ? c0() : c0;
    let d = $('#dialogo');
    if (!d) { d = document.createElement('dialog'); d.id = 'dialogo'; d.setAttribute('aria-labelledby', 'dlg-t'); document.body.append(d); }
    d.innerHTML = `<form method="dialog"><div class="cuerpo"><h2 id="dlg-t">${t}</h2><div>${cuerpo}</div></div>
      <div class="pie">${k === 'ajustes' ? '' : '<button class="btn btn-sec" value="no">Cancelar</button>'}<button class="btn ${cls}" value="si">${ok}</button></div></form>`;
    d.showModal();
    d.onclose = () => {
      if (d.returnValue !== 'si') return;
      if (k === 'nuevo') {
        st.nuevo = `SERUMS ${$('#np-anio').value || 2027}-${$('#np-per').value}`;
        st.paso = 0; st.recienCreado = true; st.abierto = 'nuevo';
        if (location.hash === '#proceso') pintar(); else location.hash = 'proceso';
        anunciar(`Proceso ${st.nuevo} creado. Paso 1 de 6: Configuración del proceso.`);
        return;
      }
      anunciar(`${ok}: acción registrada en el prototipo.`);
    };
  }

  /* ---------- Rutas (hash simple, sin #/ruta) ---------- */
  const RUTAS = { tablero, procesos, proceso, oferta, 'carga-errores': cargaErrores, padron, correcciones, avisos, auditoria, acceso, 'sesion-cerrada': sesionCerrada, sistema };
  const libres = ['acceso', 'sesion-cerrada', 'sistema', 'proceso'];
  function pintar() {
    const ruta = location.hash.slice(1) || 'tablero';
    const fn = RUTAS[ruta];
    const app = $('#app');
    if (!fn) app.innerHTML = sinAcceso('Página no encontrada');
    else if (!libres.includes(ruta) && !PERMISOS[st.rol].includes(ruta)) app.innerHTML = sinAcceso(SECC[ruta] ? SECC[ruta][0] : ruta);
    else if (ruta === 'proceso' && !PERMISOS[st.rol].includes('procesos')) app.innerHTML = sinAcceso('Procesos');
    else app.innerHTML = fn();
    marcarLogoBarra();
    /* Tablas en tarjetas (celular): cada celda lleva el nombre de su columna */
    document.querySelectorAll('table.tarjetas-movil').forEach((tb) => {
      const cab = [...tb.querySelectorAll('thead th')].map((th) => th.textContent.trim());
      tb.querySelectorAll('tbody tr').forEach((tr) => [...tr.cells].forEach((c, i) => { c.dataset.l = cab[i] || ''; }));
    });
    syncTema(); videoPersonal();
    $('#proto-rol').value = st.rol;
    $('#proto').hidden = false;
    mejorarSelects();
    if (ruta === 'oferta' && $('#t-oferta')) { filtrarOferta(); pintarFilas(); }
    videoFondo();
    const h1 = $('[data-titulo]') || $('h1'); document.title = `${h1 ? h1.textContent : 'Prototipo'} · SIGAP`;
  }

  function syncTema() {
    const b = $('#tema'); if (!b) return;
    const osc = document.documentElement.dataset.tema === 'oscuro';
    b.setAttribute('aria-label', osc ? 'Cambiar a tema claro' : 'Cambiar a tema oscuro');
    b.title = b.getAttribute('aria-label');
  }
  /* Sol/luna: el tema nuevo se revela en un círculo que nace en el botón y cubre toda la pantalla */
  function alternarTema(btn) {
    const v = document.documentElement.dataset.tema === 'oscuro' ? 'claro' : 'oscuro';
    const r = btn.getBoundingClientRect();
    const x = r.left + r.width / 2, y = r.top + r.height / 2;
    const radio = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
    if (!document.startViewTransition || matchMedia('(prefers-reduced-motion: reduce)').matches) { cambiarTema(v); return; }
    const t = document.startViewTransition(() => cambiarTema(v));
    t.ready.then(() => document.documentElement.animate(
      { clipPath: [`circle(0px at ${x}px ${y}px)`, `circle(${radio}px at ${x}px ${y}px)`] },
      { duration: 1100, easing: 'cubic-bezier(.45,0,.2,1)', pseudoElement: '::view-transition-new(root)' }));
  }
  /* Fondo animado del inicio de sesión: un bucle por tema, con la foto de respaldo; se pausa con el botón o si el sistema pide menos movimiento */
  /* Fondo en video de las páginas del personal: un solo <video> fijo fuera de #app, para que no se reinicie al cambiar de página */
  function videoPersonal() {
    let v = $('#fondo-personal');
    const hay = !!$('.armazon');
    const tema = document.documentElement.dataset.tema;
    if (!hay || tema === 'alto') { if (v) { v.pause(); v.hidden = true; } return; }
    if (!v) {
      v = document.createElement('video'); v.id = 'fondo-personal'; v.className = 'fondo-video';
      Object.assign(v, { muted: true, loop: true, playsInline: true, preload: 'auto', tabIndex: -1 }); v.setAttribute('aria-hidden', 'true'); v.setAttribute('muted', '');
      document.body.prepend(v);
    }
    v.hidden = false;
    const nombre = tema === 'oscuro' ? 'noche' : 'dia';
    const src = `videos/personal-${nombre}.mp4`;
    v.poster = `imagenes/optimizadas/personal-${nombre}.webp`;
    if (!v.src.endsWith(src)) v.src = src;
    const quieto = leer('fondo-pausa') === '1' || matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (quieto) v.pause(); else v.play().catch(() => {});
  }
  function videoFondo() {
    videoPersonal();
    const v = $('.acceso .fondo-video'); if (!v) return;
    const tema = document.documentElement.dataset.tema;
    const b = $('#pausa-fondo');
    if (tema === 'alto') { v.removeAttribute('src'); v.hidden = true; if (b) b.hidden = true; return; }
    v.hidden = false; if (b) b.hidden = false;
    const nombre = tema === 'oscuro' ? 'noche' : 'dia';
    const src = `videos/acceso-${nombre}.mp4`;
    v.poster = `imagenes/optimizadas/acceso-${nombre}-1920.webp`;
    if (!v.src.endsWith(src)) v.src = src;
    const quieto = leer('fondo-pausa') === '1' || matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (b) { b.setAttribute('aria-pressed', String(quieto)); b.querySelector('.oculto').textContent = quieto ? 'Reproducir la animación del fondo' : 'Pausar la animación del fondo'; b.title = b.querySelector('.oculto').textContent; }
    if (quieto) v.pause(); else v.play().catch(() => {});
  }
  function cambiarTema(v) {
    document.documentElement.dataset.tema = v; guardar('tema', v); syncTema(); videoFondo();
    anunciar(`Tema ${v === 'alto' ? 'de alto contraste' : v} activado`);
    if (location.hash === '#sistema') { const y = scrollY; pintar(); scrollTo(0, y); }
  }

  /* ---------- Eventos (delegados) ---------- */
  document.addEventListener('click', (e) => {
    const tb = e.target.closest('#tema'); if (tb) { alternarTema(tb); return; }
    if (e.target.closest('#pausa-fondo')) { guardar('fondo-pausa', leer('fondo-pausa') === '1' ? '0' : '1'); videoFondo(); return; }
    const am = e.target.closest('.abre-menu');
    document.querySelectorAll('.abre-menu[aria-expanded="true"]').forEach((b) => { if (b !== am) { b.setAttribute('aria-expanded', 'false'); document.getElementById(b.getAttribute('aria-controls')).hidden = true; } });
    if (am) { const abrir = am.getAttribute('aria-expanded') !== 'true'; am.setAttribute('aria-expanded', String(abrir)); document.getElementById(am.getAttribute('aria-controls')).hidden = !abrir; return; }
    const arm = $('#armazon');
    if (arm?.classList.contains('menu-abierto') && !e.target.closest('.barra') && !e.target.closest('#abrir-menu')) {
      arm.classList.remove('menu-abierto'); $('#abrir-menu')?.setAttribute('aria-expanded', 'false'); return;
    }
    const b = e.target.closest('button, a'); if (!b) return;
    if (b.dataset.abrir) { st.abierto = b.dataset.abrir; st.paso = null; }
    if (b.matches('.salir-barra')) { e.preventDefault(); salirAnimado(); return; }
    const logoBarra = b.matches('.barra .logo') && st.contraida && matchMedia('(min-width: 768px)').matches;
    if (b.id === 'contraer' || logoBarra) {
      if (logoBarra) e.preventDefault();
      st.contraida = !st.contraida; guardar('barra', st.contraida ? 'contraida' : 'desplegada');
      $('#armazon').classList.toggle('contraida', st.contraida);
      $('#contraer').setAttribute('aria-expanded', String(!st.contraida));
      marcarLogoBarra();
      if (!st.contraida) $('#contraer').focus(); else $('.barra .logo').focus();
      anunciar(st.contraida ? 'Menú contraído' : 'Menú desplegado');
    } else if (b.id === 'abrir-menu') {
      const a = $('#armazon'); const abierto = !a.classList.contains('menu-abierto');
      a.classList.toggle('menu-abierto', abierto); b.setAttribute('aria-expanded', String(abierto));
      if (abierto) $('.barra nav a').focus();
    } else if (b.closest('.barra nav')) {
      $('#armazon')?.classList.remove('menu-abierto');
    } else if (b.id === 'ver-clave') {
      const c = $('#c'); const ver = c.type === 'password'; c.type = ver ? 'text' : 'password';
      b.setAttribute('aria-pressed', String(ver)); const et = ver ? 'Ocultar contraseña' : 'Mostrar contraseña'; b.setAttribute('aria-label', et); b.title = et; b.classList.remove('parpadea'); void b.offsetWidth; b.classList.add('parpadea');
    } else if (b.dataset.paso) {
      st.paso = b.dataset.paso === 'historial' ? 'historial' : +b.dataset.paso; pintar(); $('#paso-cuerpo').focus();
      anunciar(st.paso === 'historial' ? 'Historial del proceso' : `Paso ${st.paso + 1} de ${D.pasos.length}: ${D.pasos[st.paso][0]}`);
    } else if (b.dataset.pag) {
      st.oferta.pag = +b.dataset.pag; pintarFilas(); $('#caja-oferta').scrollIntoView({ block: 'nearest' });
      const destino = $(`[data-pag]:not([disabled])`); anunciar($('#conteo').textContent); (document.activeElement === document.body && destino) && destino.focus();
    } else if (b.dataset.orden) {
      const k = b.dataset.orden; st.oferta.dir = st.oferta.orden === k ? -st.oferta.dir : 1; st.oferta.orden = k;
      st.oferta.pag = 1; pintar(); pintarFilas();
      $(`[data-orden="${k}"]`).focus(); anunciar(`Ordenado por ${b.textContent.trim()}, ${st.oferta.dir > 0 ? 'ascendente' : 'descendente'}`);
    } else if (b.dataset.densidad) {
      document.documentElement.dataset.densidad = b.dataset.densidad; guardar('densidad', b.dataset.densidad);
      document.querySelectorAll('[data-densidad]').forEach((x) => x.setAttribute('aria-pressed', String(x === b)));
      pintarFilas(); anunciar(`Densidad ${b.dataset.densidad}`);
    } else if (b.id === 'quitar-filtros') {
      st.oferta = { ...st.oferta, q: '', reg: '', prof: '' }; pintar(); anunciar('Filtros quitados');
    } else if (b.dataset.dialogo) {
      abrirDialogo(b.dataset.dialogo);
    } else if (b.dataset.filtroAviso) {
      st.avisoFiltro = b.dataset.filtroAviso; pintar();
    } else if (b.id === 'copiar-errores') {
      const txt = D.erroresCarga.map((r) => r.join('\t')).join('\n');
      navigator.clipboard?.writeText(txt).then(() => anunciar('Lista de errores copiada'), () => anunciar('No se pudo copiar. Seleccione la tabla y cópiela.'));
    }
  });
  document.addEventListener('change', (e) => {
    const t = e.target;
    if (t.id === 'tema-ajustes') cambiarTema(t.value);
    else if (t.id === 'densidad-ajustes') {
      document.documentElement.dataset.densidad = t.value; guardar('densidad', t.value);
      document.querySelectorAll('[data-densidad]').forEach((x) => x.setAttribute('aria-pressed', String(x.dataset.densidad === t.value)));
      pintarFilas(); anunciar(`Densidad ${t.value}`);
    }
    else if (t.id === 'proto-rol') { st.rol = t.value; guardar('rol', t.value); location.hash = 'tablero'; pintar(); anunciar(`Viendo como ${D.usuarios[st.rol].rol}`); }
    else if (t.id === 'f-reg' || t.id === 'f-prof') { t.classList.toggle('activo', !!t.value); st.oferta[t.id === 'f-reg' ? 'reg' : 'prof'] = t.value; filtrarOferta(); st.oferta.pag = 1; pintarFilas(); anunciar(`${ofertaFiltrada.length.toLocaleString('es-PE')} resultados, página 1`); }
    else if (t.id === 'por-pagina') { st.porPagina = +t.value; guardar('por-pagina', t.value); st.oferta.pag = 1; pintarFilas(); $('#por-pagina + .lista-d-btn, .pag-tam .lista-d-btn')?.focus(); }
  });
  let tq;
  document.addEventListener('input', (e) => {
    if (e.target.id === 'f-q') { clearTimeout(tq); tq = setTimeout(() => { st.oferta.q = e.target.value; filtrarOferta(); st.oferta.pag = 1; pintarFilas(); }, 150); }
  });
  /* Entrada animada al iniciar sesión: botón que carga → el acceso se aleja → círculo que cubre la pantalla
     → logo que se dibuja con saludo → se revela el tablero. Sin animación si el sistema pide menos movimiento. */
  /* Transición entre el acceso y las pantallas del personal.
     Entrar: cada parte del acceso sale por su borde más cercano → queda el fondo con el logo «Cargando…»
     → el fondo se funde al del personal → aparece el tablero. Salir: lo mismo, al revés. */
  const LOGO_CARGA = (texto) => `<div class="entrada-centro"><svg viewBox="0 0 32 32" class="entrada-logo"><path d="M5 23 12.5 12l4 5.5 3-4L27 23z" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round" stroke-linecap="round" pathLength="1"/><circle cx="22" cy="8.5" r="2.4" fill="currentColor"/></svg>
      <p class="entrada-texto">${texto}<span>.</span><span>.</span><span>.</span></p></div>`;
  const menosMov = () => matchMedia('(prefers-reduced-motion: reduce)').matches;
  function capaTransicion(texto, fondoInicial) {
    const capa = document.createElement('div');
    capa.className = 'entrada'; capa.setAttribute('aria-hidden', 'true');
    capa.innerHTML = `<div class="entrada-fondo"></div>${LOGO_CARGA(texto)}`;
    capa.querySelector('.entrada-fondo').style.backgroundImage = fondoInicial;
    document.body.appendChild(capa); return capa;
  }
  function entrarAnimado(btn) {
    if (menosMov()) { location.hash = 'tablero'; return; }
    if (btn) { btn.disabled = true; btn.setAttribute('aria-busy', 'true'); }
    anunciar('Cargando');
    document.documentElement.classList.add('en-transicion');
    $('.acceso')?.classList.add('ocultando');
    const capa = capaTransicion('Cargando', getComputedStyle(document.documentElement).getPropertyValue('--foto-fondo').trim());
    setTimeout(() => capa.classList.add('visible'), 500);
    setTimeout(() => capa.classList.add('cambia'), 1600);
    setTimeout(() => { location.hash = 'tablero'; }, 2800);
    setTimeout(() => capa.classList.add('sale'), 2900);
    setTimeout(() => { capa.remove(); document.documentElement.classList.remove('en-transicion'); }, 3700);
  }
  function salirAnimado() {
    if (menosMov()) { location.hash = 'acceso'; return; }
    anunciar('Cerrando sesión');
    document.documentElement.classList.add('en-transicion');
    $('#armazon')?.classList.add('ocultando');
    const capa = capaTransicion('Cerrando sesión', getComputedStyle(document.documentElement).getPropertyValue('--foto-fondo').trim());
    capa.classList.add('cambia', 'sin-paso');   /* empieza cubriendo con el fondo del personal */
    setTimeout(() => capa.classList.add('visible'), 500);
    setTimeout(() => { document.documentElement.classList.add('llegando'); location.hash = 'acceso'; }, 1100);
    setTimeout(() => { capa.classList.remove('sin-paso'); capa.classList.remove('cambia'); }, 1300);
    setTimeout(() => capa.classList.add('sale'), 2600);
    setTimeout(() => { document.documentElement.classList.add('llega'); }, 2800);
    setTimeout(() => { capa.remove(); document.documentElement.classList.remove('en-transicion', 'llegando', 'llega'); }, 3800);
  }
  document.addEventListener('submit', (e) => {
    e.preventDefault();
    if (e.target.getAttribute('method') === 'dialog') { e.target.closest('dialog').close(e.submitter?.value || ''); return; }
    if (e.target.id === 'form-acceso') {
      const u = $('#u'), c = $('#c'); let ok = true;
      [[u, '#u-e', 'Escriba su usuario.'], [c, '#c-e', 'Escriba su contraseña.']].forEach(([i, s, m]) => {
        const vacio = !i.value.trim(); i.setAttribute('aria-invalid', String(vacio)); const f = $(s); f.hidden = !vacio; f.innerHTML = vacio ? `${ico('error')} ${m}` : ''; if (vacio) ok = false;
      });
      if (!ok) { $('[aria-invalid="true"]').focus(); return; }
      if (c.value === 'error') {
        $('#msg-acceso').innerHTML = `<div class="aviso a-error" role="alert">${ico('error')}<div><strong>No pudimos iniciar su sesión</strong>El usuario o la contraseña no son correctos. Revíselos e intente de nuevo.</div></div>`;
        c.value = ''; c.focus(); return;
      }
      entrarAnimado(e.target.querySelector('.btn-prim'));
    } else if (e.target.id === 'form-res') {
      const r = $('#r1'); if (!/^\d{4}-\d{4}$/.test(r.value)) { r.setAttribute('aria-invalid', 'true'); anunciar('Escriba el número de resolución con el formato 0000-2026.'); r.focus(); return; }
      abrirDialogo('enviar');
    } else if (e.target.id === 'form-config') anunciar('Corrija los pesos antes de guardar.');
  });
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape') { const a = $('#armazon'); if (a?.classList.contains('menu-abierto')) { a.classList.remove('menu-abierto'); $('#abrir-menu')?.focus(); } }
    const tab = e.target.closest?.('[role="tab"]');
    if (tab && (e.key === 'ArrowRight' || e.key === 'ArrowLeft')) {
      const ts = [...tab.parentElement.children]; const i = ts.indexOf(tab) + (e.key === 'ArrowRight' ? 1 : -1);
      ts[(i + ts.length) % ts.length].click();
    }
  });
  /* Sigue el tema del dispositivo mientras el usuario no elija uno (FR-015, caso borde) */
  matchMedia('(prefers-color-scheme: dark)').addEventListener('change', (m) => {
    if (!leer('tema')) { document.documentElement.dataset.tema = m.matches ? 'oscuro' : 'claro'; syncTema(); }
  });
  addEventListener('hashchange', () => { if (location.hash === '#contenido-principal') return; pintar(); scrollTo(0, 0); $('#contenido-principal')?.focus({ preventScroll: true }); });
  $('#saltar').addEventListener('click', (e) => { e.preventDefault(); $('#contenido-principal')?.focus(); });
  pintar();
}
