// @vitest-environment node
import { describe, expect, it } from 'vitest';
import { ESLint } from 'eslint';

// Reglas de uso del sistema de diseño (R-11, contracts/componentes.md): en src/features no hay
// controles nativos sueltos, ni estilos en línea con colores o tamaños, ni CSS de src/diseno.
const eslint = new ESLint();

async function errores(codigo: string, archivo = 'src/features/ejemplo/Pantalla.tsx') {
  const [r] = await eslint.lintText(codigo, { filePath: archivo });
  return r.messages.filter(
    (m) => m.ruleId === 'no-restricted-syntax' || m.ruleId === 'no-restricted-imports',
  );
}

describe('ESLint del sistema de diseño (FR-007)', () => {
  it.each(['button', 'input', 'select', 'table', 'dialog', 'textarea'])(
    'rechaza <%s> suelto en una pantalla',
    async (etiqueta) => {
      const m = await errores(`export const P = () => <${etiqueta} />;`);
      expect(m).toHaveLength(1);
      expect(m[0].message).toMatch(/src\/diseno/);
    },
  );

  it('rechaza style con colores o tamaños', async () => {
    expect(await errores(`export const P = () => <p style={{ color: 'red' }}>x</p>;`)).toHaveLength(
      1,
    );
    expect(await errores(`export const P = () => <p style={{ fontSize: 12 }}>x</p>;`)).toHaveLength(
      1,
    );
  });

  it('rechaza importar el CSS de un componente', async () => {
    expect(
      await errores(`import e from '../../diseno/Boton.module.css';\nexport const x = e;`),
    ).toHaveLength(1);
  });

  it('acepta los componentes del sistema y la maquetación', async () => {
    const codigo = `import { Boton } from '../../diseno';\nexport const P = () => <div className="pila"><Boton>Ir</Boton></div>;`;
    expect(await errores(codigo)).toEqual([]);
  });

  it('dentro de src/diseno los controles nativos sí se permiten', async () => {
    expect(
      await errores(`export const B = () => <button type="button" />;`, 'src/diseno/Boton.tsx'),
    ).toEqual([]);
  });
}, 30_000);
