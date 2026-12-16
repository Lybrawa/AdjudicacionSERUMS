import { describe, expect, it } from 'vitest';
import { nombreCodigo, nombreInstitucion, nombrePropio } from '../../src/features/oferta/nombres';

describe('nombres legibles de la oferta', () => {
  it('profesiones conocidas y códigos sin nombre', () => {
    expect(nombreCodigo('QUIMICO_FARMACEUTICO')).toBe('Químico farmacéutico');
    expect(nombreCodigo('REMUNERADA')).toBe('Remunerada');
    expect(nombreCodigo('OTRA_COSA')).toBe('Otra cosa');
  });
  it('lugares y establecimientos con conectores en minúscula', () => {
    expect(nombrePropio('LIMA / CAÑETE / SAN VICENTE DE CAÑETE')).toBe(
      'Lima / Cañete / San Vicente de Cañete',
    );
    expect(nombrePropio('C.S. SINTÉTICO 02115')).toBe('C.S. Sintético 02115');
  });
  it('instituciones', () => {
    expect(nombreInstitucion('ESSALUD')).toBe('EsSalud');
    expect(nombreInstitucion('DIRESA-LA-LIBERTAD')).toBe('DIRESA La Libertad');
    expect(nombreInstitucion('SANIDAD-EP')).toBe('Sanidad EP');
    expect(nombreInstitucion('MINSA')).toBe('MINSA');
    expect(nombreInstitucion('DIRESA-ICA')).toBe('DIRESA Ica');
  });
});
