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

  /* ---------- Etapa 2 (003 a 005): postulante, revisión, mérito y sala ---------- */
  usuarios.postulante = { nombre: 'Valeria Ccori Huamán', corto: 'Valeria', rol: 'Postulante', inst: 'Médico cirujano' };
  Object.assign(estados, {
    EN_REVISION: ['En revisión', 'i-info'],
    POR_SUBSANAR: ['Por subsanar', 'i-error'],
    SIN_SUBIR: ['Falta subir', 'i-neutro'],
    PRELIMINAR: ['Preliminar', 'i-info'],
    PUBLICADO: ['Publicado', 'i-ok'],
  });

  // Ficha que llega del padrón aprobado: el postulante no la edita (RNF-11: documento enmascarado).
  const postulante = {
    documento: '7••••215', profesion: 'Médico cirujano', universidad: 'Universidad Nacional de San Cristóbal de Huamanga',
    egreso: '2026', promedio: 15.42, examen: 14.8, bonificacion: 0, constancia: 'INS-2027-04127', turno: 41,
  };
  // [documento, estado, nota, obligatorio]
  const documentos = [
    ['Título profesional', 'APROBADA', 'PDF · 1,2 MB', true],
    ['Constancia de colegiatura', 'POR_SUBSANAR', 'La constancia venció el 30/11/2026. Suba una vigente a la fecha de inscripción.', true],
    ['Constancia de habilitación', 'APROBADA', 'PDF · 640 kB', true],
    ['Declaración jurada de salud', 'EN_REVISION', 'PDF · 310 kB', true],
    ['Certificado de discapacidad', 'SIN_SUBIR', 'Solo si corresponde. Da bonificación.', false],
  ];

  // Expedientes para la revisión documental (003): [código, nombre enmascarado, profesión, enviado, estado, documentos aprobados]
  const expedientes = [
    ['EXP-04127', 'C. H., Valeria', 'Médico cirujano', '12/12/2026 18:40', 'EN_REVISION', 2],
    ['EXP-04126', 'Q. R., María', 'Médico cirujano', '12/12/2026 17:05', 'EN_REVISION', 0],
    ['EXP-04121', 'H. T., Pedro', 'Enfermería', '12/12/2026 11:32', 'EN_REVISION', 2],
    ['EXP-04118', 'P. V., Carlos', 'Odontología', '11/12/2026 20:14', 'POR_SUBSANAR', 3],
    ['EXP-04102', 'R. S., Elena', 'Médico cirujano', '11/12/2026 09:51', 'APROBADA', 4],
    ['EXP-04099', 'A. L., Miguel', 'Psicología', '10/12/2026 16:22', 'APROBADA', 4],
    ['EXP-04090', 'M. C., Lucía', 'Obstetricia', '10/12/2026 08:03', 'POR_SUBSANAR', 2],
    ['EXP-04087', 'T. G., Jorge', 'Nutrición', '09/12/2026 19:45', 'EN_REVISION', 1],
  ];

  // Orden de mérito (004): puntaje final = 60 % promedio + 40 % examen + bonificación (pesos del proceso).
  const nombresM = ['A.', 'B.', 'C.', 'Ch.', 'D.', 'E.', 'F.', 'G.', 'H.', 'L.', 'M.', 'N.', 'P.', 'Q.', 'R.', 'S.', 'T.', 'V.', 'Y.', 'Z.'];
  const pila = ['Ana', 'Luis', 'Rosa', 'Jorge', 'Elena', 'Pedro', 'Lucía', 'Miguel', 'Carmen', 'Raúl', 'Sofía', 'Diego', 'Julia', 'Iván', 'Nora', 'Hugo'];
  const merito = Array.from({ length: 120 }, (_, i) => {
    const prom = 12 + Math.round(azar() * 600) / 100;
    const exa = 10 + Math.round(azar() * 900) / 100;
    const bon = azar() < 0.12 ? 1 : 0;
    const nom = `${nombresM[Math.floor(azar() * nombresM.length)]} ${nombresM[Math.floor(azar() * nombresM.length)]}, ${pila[Math.floor(azar() * pila.length)]}`;
    return { cod: `EXP-0${3000 + i * 9}`, nom, prof: profesiones[Math.floor(azar() * 4)], prom, exa, bon };
  });
  merito.push({ cod: 'EXP-04127', nom: 'C. H., Valeria', prof: 'Médico cirujano', prom: postulante.promedio, exa: postulante.examen, bon: 0, yo: true });
  // Empate a propósito para mostrar el desempate por promedio ponderado.
  merito.push({ cod: 'EXP-04133', nom: 'S. P., Raúl', prof: 'Médico cirujano', prom: 15.1, exa: 15.28, bon: 0 });
  merito.forEach((m) => { m.fin = Math.round((m.prom * 0.6 + m.exa * 0.4 + m.bon) * 100) / 100; });
  merito.sort((a, b) => b.fin - a.fin || b.prom - a.prom);
  merito.forEach((m, i) => { m.puesto = i + 1; });

  // Sala de adjudicación (005): plazas de la profesión del postulante y quién eligió antes.
  const plazasSala = oferta.filter((o) => o.prof === 'Médico cirujano').slice(0, 140);
  const turnosPrevios = [
    [36, 'R. S., Elena', 'Centro de salud Quinua 12', 'Ayacucho'],
    [35, 'M. A., Diego', 'Hospital Tambo 4', 'Junín'],
    [34, 'L. Q., Sofía', 'Puesto de salud Socos 21', 'Ayacucho'],
  ];
  const enCola = ['P. V., Carlos', 'H. T., Pedro', 'Q. R., María', 'T. G., Jorge', 'C. H., Valeria', 'A. L., Miguel'];

  return { usuarios, procesos, estados, pasos, instituciones, pendientesDigep, avisos, erroresCarga, diferencias, auditoria, reaperturas, oferta, regiones, profesiones,
    postulante, documentos, expedientes, merito, plazasSala, turnosPrevios, enCola };
})();
