/* Datos sintéticos del prototipo. Ninguno es real (constitución, principio IV). */
window.DATOS = (() => {
  const usuarios = {
    admin: { nombre: 'Ana Quispe Rojas', corto: 'Ana', rol: 'Administrador funcional', inst: '' },
    digep: { nombre: 'Luis Huamán Torres', corto: 'Luis', rol: 'Aprobador DIGEP', inst: '' },
    institucion: { nombre: 'Rosa Mendoza Cárdenas', corto: 'Rosa', rol: 'Institución ofertante', inst: 'Red de Salud Huamanga' },
    auditor: { nombre: 'Jorge Palomino Vega', corto: 'Jorge', rol: 'Auditor (solo lectura)', inst: '' },
  };

  const procesos = [
    { id: '2027-I', nombre: 'SERUMS 2027-I', fase: 'Oferta', estado: 'EN_PREPARACION', avance: 62, falta: 'Faltan 4 instituciones por cargar su oferta', inicio: '15/03/2027' },
    { id: '2026-II', nombre: 'SERUMS 2026-II', fase: 'Padrón', estado: 'EN_CORRECCION', avance: 88, falta: 'Corrección por resolución en curso', inicio: '01/09/2026' },
    { id: '2026-I', nombre: 'SERUMS 2026-I', fase: 'Adjudicación', estado: 'CONFIRMADA', avance: 100, falta: 'Proceso listo', inicio: '15/03/2026' },
  ];
  const estados = {
    EN_PREPARACION: ['En preparación', 'i-info'],
    EN_CORRECCION: ['En corrección', 'i-error'],
    CONFIRMADA: ['Confirmado', 'i-ok'],
    PENDIENTE: ['Espera aprobación', 'i-info'],
    OBSERVADA: ['Observada', 'i-error'],
    APROBADA: ['Aprobada', 'i-ok'],
    BORRADOR: ['Borrador', 'i-neutro'],
    ENVIADA: ['Enviada', 'i-info'],
    ABIERTO: ['Abierto', 'i-error'],
    CERRADO: ['Cerrado', 'i-ok'],
  };

  const pasos = [
    ['Configuración del proceso', 'hecho', 'Fechas, pesos del puntaje y desempate'],
    ['Oferta de plazas', 'actual', '26 de 30 instituciones cargaron su oferta'],
    ['Aprobación de la oferta', '', 'Aprobador DIGEP'],
    ['Padrón de postulantes', '', 'Carga y comparación'],
    ['Aprobación del padrón', '', 'Aprobador DIGEP'],
    ['Huellas de integridad', '', 'Se publican al confirmar'],
  ];

  const instituciones = [
    ['Red de Salud Huamanga', 'Ayacucho', 412, 100, 'APROBADA'],
    ['Red de Salud Huanta', 'Ayacucho', 188, 100, 'ENVIADA'],
    ['Red de Salud Cangallo', 'Ayacucho', 96, 40, 'BORRADOR'],
    ['Hospital Regional de Ica', 'Ica', 254, 100, 'OBSERVADA'],
    ['Red de Salud Andahuaylas', 'Apurímac', 173, 100, 'APROBADA'],
    ['Red de Salud La Convención', 'Cusco', 301, 0, 'BORRADOR'],
    ['Sanidad de una fuerza armada', 'Lima', 142, 100, 'ENVIADA'],
  ];

  const pendientesDigep = [
    ['Oferta — Red de Salud Huanta', 'SERUMS 2027-I · 188 plazas', 'oferta'],
    ['Oferta — Sanidad de una fuerza armada', 'SERUMS 2027-I · 142 plazas', 'oferta'],
    ['Padrón — carga 3', 'SERUMS 2026-II · 120 altas, 14 bajas', 'padron'],
    ['Reapertura por resolución', 'SERUMS 2026-II · Resolución 0412-2026', 'correcciones'],
  ];

  const avisos = [
    { id: 'INC-0007', sev: 'ABIERTO', titulo: 'La huella publicada del padrón no coincide', proc: 'SERUMS 2026-II', fecha: '11/12/2026 09:42', det: 'La huella SHA-256 calculada hoy difiere de la publicada el 02/12. Puede haber un cambio no registrado.' },
    { id: 'INC-0006', sev: 'CERRADO', titulo: 'Carga duplicada detectada y descartada', proc: 'SERUMS 2027-I', fecha: '08/12/2026 16:10', det: 'Se recibió dos veces el mismo archivo. El segundo no se aplicó.' },
    { id: 'INC-0005', sev: 'CERRADO', titulo: 'Diferencia de totales entre oferta y resumen', proc: 'SERUMS 2026-I', fecha: '20/03/2026 11:05', det: 'Se corrigió con la resolución 0188-2026.' },
  ];

  const erroresCarga = [
    [14, 'codigo_establecimiento', '00A12', 'El código no existe en el catálogo de establecimientos.', 'Revise el código en el catálogo y corríjalo.'],
    [27, 'plazas', '-2', 'La cantidad de plazas no puede ser negativa.', 'Escriba un número entero mayor que cero.'],
    [27, 'modalidad', 'REMUN.', 'La modalidad no es válida.', 'Use «Remunerada» o «Equivalente».'],
    [58, 'profesion', 'Medicina humana', 'La profesión debe escribirse como en el catálogo.', 'Use «Médico cirujano».'],
    [102, 'grado_dificultad', '7', 'El grado de dificultad va de 1 a 5.', 'Corrija el valor de la columna.'],
    [215, 'codigo_establecimiento', '', 'Falta el código del establecimiento.', 'Complete la celda vacía.'],
  ];

  const diferencias = [
    ['Alta', '4••••127', 'Q. R., María', 'Médico cirujano', '—', 'Nueva en el padrón'],
    ['Alta', '7••••903', 'H. T., Pedro', 'Enfermería', '—', 'Nuevo en el padrón'],
    ['Baja', '4••••512', 'C. M., Lucía', 'Obstetricia', 'Habilitada', 'No figura en la carga 3'],
    ['Cambio', '1••••388', 'P. V., Carlos', 'Odontología', 'Puntaje 14,25', 'Puntaje 15,10'],
    ['Cambio', '8••••041', 'R. S., Elena', 'Médico cirujano', 'Sin bonificación', 'Bonificación por zona'],
    ['Baja', '2••••760', 'A. L., Miguel', 'Psicología', 'Habilitado', 'No figura en la carga 3'],
  ];

  const auditoria = [
    ['12/12/2026 10:14:22', 'ana.quispe', 'Administrador funcional', 'Cargó oferta', 'SERUMS 2027-I / Red de Salud Cangallo', 'Rechazada (6 errores)'],
    ['12/12/2026 09:58:03', 'luis.huaman', 'Aprobador DIGEP', 'Aprobó oferta', 'SERUMS 2027-I / Red de Salud Huamanga', 'Correcta'],
    ['11/12/2026 18:20:41', 'ana.quispe', 'Administrador funcional', 'Envió padrón a aprobación', 'SERUMS 2026-II / carga 3', 'Correcta'],
    ['11/12/2026 09:42:10', 'sistema', '—', 'Detectó incidente de integridad', 'SERUMS 2026-II / INC-0007', 'Aviso abierto'],
    ['10/12/2026 15:03:55', 'rosa.mendoza', 'Institución ofertante', 'Inició sesión', '—', 'Correcta'],
    ['10/12/2026 14:59:12', 'desconocido', '—', 'Intento de inicio de sesión', '—', 'Rechazado'],
  ];

  const reaperturas = [
    ['0412-2026', '09/12/2026', 'SERUMS 2026-II', 'Corregir 33 puntajes por error de digitación', 'PENDIENTE'],
    ['0188-2026', '20/03/2026', 'SERUMS 2026-I', 'Ajustar totales de oferta', 'APROBADA'],
  ];

  // Oferta grande: 15 000 plazas sintéticas (US6, FR-022).
  const regiones = ['Ayacucho', 'Apurímac', 'Cusco', 'Huancavelica', 'Ica', 'Junín', 'Loreto', 'Puno', 'Ucayali', 'Amazonas'];
  const tipos = ['Puesto de salud', 'Centro de salud', 'Hospital'];
  const lugares = ['Pampa', 'Alto', 'Santa Rosa', 'San Juan', 'Huayllay', 'Chupas', 'Quinua', 'Vilcas', 'Lucanas', 'Tambo', 'Socos', 'Pacaycasa'];
  const profesiones = ['Médico cirujano', 'Enfermería', 'Obstetricia', 'Odontología', 'Psicología', 'Nutrición', 'Tecnología médica', 'Químico farmacéutico'];
  let semilla = 7;
  const azar = () => ((semilla = (semilla * 16807) % 2147483647) / 2147483647);
  const oferta = Array.from({ length: 15000 }, (_, i) => {
    const r = regiones[Math.floor(azar() * regiones.length)];
    return {
      cod: String(100000 + i * 7).slice(-6),
      est: `${tipos[Math.floor(azar() * 3)]} ${lugares[Math.floor(azar() * lugares.length)]} ${1 + Math.floor(azar() * 40)}`,
      reg: r,
      prof: profesiones[Math.floor(azar() * profesiones.length)],
      mod: azar() < 0.7 ? 'Remunerada' : 'Equivalente',
      gd: 1 + Math.floor(azar() * 5),
      plazas: 1 + Math.floor(azar() * 4),
    };
  });

  return { usuarios, procesos, estados, pasos, instituciones, pendientesDigep, avisos, erroresCarga, diferencias, auditoria, reaperturas, oferta, regiones, profesiones };
})();
