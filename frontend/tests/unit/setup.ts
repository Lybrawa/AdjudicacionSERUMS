import '@testing-library/jest-dom/vitest';
import { expect } from 'vitest';
import * as matchers from 'vitest-axe/matchers';

// axe en las pruebas de componentes (R-11): expect(await axe(contenedor)).toHaveNoViolations().
expect.extend(matchers);

// jsdom no reproduce video: play() y pause() quedan como funciones vacías (FondoVideo).
// Las pruebas de scripts corren en node, sin DOM.
if (typeof HTMLMediaElement !== 'undefined') {
  Object.defineProperty(HTMLMediaElement.prototype, 'play', {
    configurable: true,
    value: () => Promise.resolve(),
  });
  Object.defineProperty(HTMLMediaElement.prototype, 'pause', {
    configurable: true,
    value: () => {},
  });
}
