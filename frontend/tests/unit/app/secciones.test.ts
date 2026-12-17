import { describe, expect, it } from 'vitest';
import { SECCIONES, rolPrincipal, seccionDeRuta, seccionesDe } from '../../../src/app/secciones';

const claves = (roles: string[]) => seccionesDe({ roles: roles as never }).map((s) => s.clave);

describe('secciones.ts (FR-010, US2-6)', () => {
  it('tiene las once claves del modelo, con nombre, ícono y ruta', () => {
    expect(SECCIONES.map((s) => s.clave)).toEqual([
      'inicio',
      'procesos',
      'oferta',
      'padron',
      'merito',
      'sala',
      'control',
      'cargas',
      'correcciones',
      'avisos',
      'auditoria',
    ]);
    for (const s of SECCIONES) {
      expect(s.nombre).not.toBe('');
      expect(s.ruta).toMatch(/^\//);
      expect(s.icono).toBeTruthy();
    }
  });

  it('cada rol ve solo las secciones de sus permisos', () => {
    expect(claves(['administrador_funcional'])).toEqual([
      'inicio',
      'procesos',
      'oferta',
      'padron',
      'cargas',
      'correcciones',
      'avisos',
      'auditoria',
    ]);
    expect(claves(['aprobador_digep'])).toEqual([
      'inicio',
      'procesos',
      'oferta',
      'padron',
      'correcciones',
      'avisos',
      'auditoria',
    ]);
    expect(claves(['institucion_ofertante'])).toEqual(['inicio', 'oferta', 'cargas']);
    expect(claves(['auditor'])).toEqual(['inicio', 'procesos', 'avisos', 'auditoria']);
    expect(claves(['revisor'])).toEqual(['inicio']);
    expect(claves(['postulante'])).toEqual(['inicio', 'merito', 'sala']);
    expect(claves(['comite_central'])).toEqual(['inicio', 'procesos', 'merito', 'control']);
    expect(claves(['veedor'])).toEqual(['inicio', 'procesos', 'merito']);
    expect(claves(['conductor_sala'])).toEqual(['inicio', 'sala']);
    expect(claves(['registrador'])).toEqual(['inicio', 'sala']);
    expect(claves(['coordinador_regional'])).toEqual(['inicio', 'control']);
    expect(claves([])).toEqual([]);
  });

  it('la sección de una ruta: la del proceso cuelga de Procesos', () => {
    expect(seccionDeRuta('/tablero')?.clave).toBe('inicio');
    expect(seccionDeRuta('/procesos/abc')?.clave).toBe('procesos');
    expect(seccionDeRuta('/oferta')?.clave).toBe('oferta');
    expect(seccionDeRuta('/nada')).toBeUndefined();
  });

  it('con varios roles manda el orden Aprobador, Administrador, Institución, Auditor', () => {
    expect(rolPrincipal({ roles: ['auditor', 'administrador_funcional'] })).toBe(
      'administrador_funcional',
    );
    expect(rolPrincipal({ roles: ['institucion_ofertante', 'aprobador_digep'] })).toBe(
      'aprobador_digep',
    );
    expect(rolPrincipal({ roles: ['auditor', 'institucion_ofertante'] })).toBe(
      'institucion_ofertante',
    );
    expect(rolPrincipal({ roles: [] })).toBeUndefined();
  });
});
