/*
 * Tema del acceso (T084). Al cargar hace lo mismo que frontend/public/tema-previo.js: pone el tema
 * antes de pintar, con la elección guardada en «serums.tema» o la del dispositivo. Después maneja
 * los botones como SelectorTema.tsx: sol/luna, alto contraste con el revelado circular y pausa
 * del video de fondo. Sin dependencias ni recursos de otros dominios.
 */
(function () {
  var d = document.documentElement;
  var CLAVE_TEMA = 'serums.tema';
  var CLAVE_PAUSA = 'serums.fondo-pausa';

  function leer(clave) {
    try {
      return window.localStorage.getItem(clave);
    } catch (e) {
      return null;
    }
  }
  function guardar(clave, valor) {
    try {
      window.localStorage.setItem(clave, valor);
    } catch (e) {
      /* sin almacenamiento: vale solo para esta visita */
    }
  }
  function medio(q) {
    try {
      return typeof window.matchMedia === 'function' && window.matchMedia(q).matches;
    } catch (e) {
      return false;
    }
  }

  var tema = leer(CLAVE_TEMA);
  if (tema !== 'claro' && tema !== 'oscuro' && tema !== 'alto') {
    tema = medio('(prefers-contrast: more)') || medio('(forced-colors: active)') ? 'alto' : medio('(prefers-color-scheme: dark)') ? 'oscuro' : 'claro';
  }
  d.setAttribute('data-tema', tema);
  d.setAttribute('data-densidad', leer('serums.densidad') === 'compacta' ? 'compacta' : 'comoda');

  var menosMovimiento = medio('(prefers-reduced-motion: reduce)');

  function pausado() {
    return leer(CLAVE_PAUSA) === '1';
  }

  /* Video y botones según el tema: en alto contraste no hay video (RI-013). */
  function pintar() {
    var t = d.getAttribute('data-tema');
    var video = document.querySelector('.fondo video');
    if (video) {
      if (t === 'alto') {
        video.pause();
        video.removeAttribute('src');
        video.removeAttribute('poster');
        video.load();
      } else {
        var momento = t === 'oscuro' ? 'noche' : 'dia';
        var src = video.getAttribute('data-' + momento);
        video.setAttribute('poster', video.getAttribute('data-poster-' + momento));
        if (video.getAttribute('src') !== src) video.setAttribute('src', src);
        if (pausado() || menosMovimiento) video.pause();
        else {
          var p = video.play();
          if (p && p.catch) p.catch(function () {});
        }
      }
    }
    var dn = document.querySelector('[data-accion="dia-noche"]');
    if (dn) {
      var texto = dn.getAttribute(t === 'oscuro' ? 'data-texto-claro' : 'data-texto-oscuro');
      dn.setAttribute('aria-label', texto);
      dn.setAttribute('title', texto);
      if (t === 'oscuro') dn.setAttribute('data-oscuro', '');
      else dn.removeAttribute('data-oscuro');
    }
    var alto = document.querySelector('[data-accion="alto"]');
    if (alto) {
      var activo = t === 'alto';
      var ta = alto.getAttribute(activo ? 'data-texto-quitar' : 'data-texto-activar');
      alto.setAttribute('aria-pressed', String(activo));
      alto.setAttribute('aria-label', ta);
      alto.setAttribute('title', ta);
    }
    var pausa = document.querySelector('[data-accion="pausa"]');
    if (pausa) {
      var enPausa = pausado();
      var tp = pausa.getAttribute(enPausa ? 'data-texto-reproducir' : 'data-texto-pausar');
      pausa.hidden = t === 'alto';
      pausa.setAttribute('aria-pressed', String(enPausa));
      pausa.setAttribute('aria-label', tp);
      pausa.setAttribute('title', tp);
    }
  }

  /* El tema nuevo se revela en un círculo que nace en el botón (igual que la web). */
  function revelar(boton, aplicar) {
    if (!document.startViewTransition || menosMovimiento) {
      aplicar();
      return;
    }
    var r = boton.getBoundingClientRect();
    var x = r.left + r.width / 2;
    var y = r.top + r.height / 2;
    var radio = Math.hypot(Math.max(x, innerWidth - x), Math.max(y, innerHeight - y));
    var t = document.startViewTransition(aplicar);
    t.ready.then(function () {
      d.animate(
        { clipPath: ['circle(0px at ' + x + 'px ' + y + 'px)', 'circle(' + radio + 'px at ' + x + 'px ' + y + 'px)'] },
        { duration: 1100, easing: 'cubic-bezier(.45,0,.2,1)', pseudoElement: '::view-transition-new(root)' },
      );
    });
  }

  function elegir(boton, nuevo) {
    revelar(boton, function () {
      d.setAttribute('data-tema', nuevo);
      guardar(CLAVE_TEMA, nuevo);
      pintar();
    });
  }

  document.addEventListener('DOMContentLoaded', function () {
    pintar();
    document.addEventListener('click', function (e) {
      var boton = e.target.closest && e.target.closest('[data-accion]');
      if (!boton) return;
      var t = d.getAttribute('data-tema');
      var accion = boton.getAttribute('data-accion');
      if (accion === 'dia-noche') elegir(boton, t === 'oscuro' ? 'claro' : 'oscuro');
      else if (accion === 'alto') elegir(boton, t === 'alto' ? 'claro' : 'alto');
      else if (accion === 'pausa') {
        guardar(CLAVE_PAUSA, pausado() ? '0' : '1');
        pintar();
      }
    });
  });
})();
