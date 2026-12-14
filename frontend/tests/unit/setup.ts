import '@testing-library/jest-dom/vitest';
import { expect } from 'vitest';
import * as matchers from 'vitest-axe/matchers';

// axe en las pruebas de componentes (R-11): expect(await axe(contenedor)).toHaveNoViolations().
expect.extend(matchers);
