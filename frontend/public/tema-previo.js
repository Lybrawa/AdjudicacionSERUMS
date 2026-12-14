/*
 * Pone el tema y la densidad en <html> antes de pintar, para que no destelle el tema equivocado
 * (R-05). Va como archivo propio, sin código en línea, para admitir una CSP estricta (RS-05).
 * Misma lógica que src/diseno/preferencias.ts: elección guardada o, si no hay, la del dispositivo.
 */
(function () {
  var d = document.documentElement;
  function leer(clave) {
    try {
      return window.localStorage.getItem(clave);
    } catch {
      return null;
    }
  }
  function medio(q) {
    try {
      return typeof window.matchMedia === 'function' && window.matchMedia(q).matches;
    } catch {
      return false;
    }
  }
  var tema = leer('serums.tema');
  if (tema === 'claro' || tema === 'oscuro' || tema === 'alto') {
    d.setAttribute('data-tema-elegido', '');
  } else {
    d.removeAttribute('data-tema-elegido');
    tema = medio('(prefers-contrast: more)') || medio('(forced-colors: active)') ? 'alto' : medio('(prefers-color-scheme: dark)') ? 'oscuro' : 'claro';
  }
  d.setAttribute('data-tema', tema);
  d.setAttribute('data-densidad', leer('serums.densidad') === 'compacta' ? 'compacta' : 'comoda');
})();
