import { useEffect, useState } from 'react';
import { obtenerActaSala, type ActaSalaVista } from '../../api/adjudicacion';
import { Aviso, EncabezadoPagina, FranjaCifras, Huella, Insignia, TablaLigera, Tarjeta } from '../../diseno';

interface Props {
  salaId: string;
}

export function ActaSala({ salaId }: Props) {
  const [acta, setActa] = useState<ActaSalaVista | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    let activo = true;
    obtenerActaSala(salaId)
      .then((res) => {
        if (activo) {
          setActa(res);
          setError('');
        }
      })
      .catch((e: unknown) => {
        if (activo) setError(e instanceof Error ? e.message : 'No se pudo cargar el acta de cierre.');
      });
    return () => {
      activo = false;
    };
  }, [salaId]);

  if (error) {
    return (
      <div className="pila-l">
        <EncabezadoPagina titulo="Acta de cierre de sala" detalle={`Sala ${salaId}`} />
        <Aviso tono="error">{error}</Aviso>
      </div>
    );
  }

  if (!acta) {
    return (
      <div className="pila-l" aria-busy="true">
        <EncabezadoPagina titulo="Acta de cierre de sala" detalle="Cargando acta verificable..." />
      </div>
    );
  }

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo="Acta de cierre de sala"
        detalle={`Cerrada por ${acta.cerradaPor} · Emitida el ${new Date(acta.emitidaEn).toLocaleString('es-PE')}`}
        acciones={
          <Insignia
            texto={acta.cadenaValida ? 'Cadena SHA-256 íntegra' : 'Integridad comprometida'}
            tono={acta.cadenaValida ? 'exito' : 'error'}
          />
        }
      />

      <Aviso tono="info">{acta.rotuloFirma}</Aviso>

      <FranjaCifras
        celdas={[
          { titulo: 'Total turnos', valor: String(acta.totalTurnos) },
          { titulo: 'Adjudicados', valor: String(acta.adjudicados), tono: 'acento' },
          { titulo: 'Desistidos', valor: String(acta.desistidos) },
          { titulo: 'Ausentes', valor: String(acta.ausentes) },
        ]}
      />

      <Tarjeta titulo="Constancia de integridad criptográfica">
        <div className="pila-s">
          <Huella etiqueta="Huella del acta" valor={acta.huellaActa} />
          <Huella etiqueta="Hash final de bitácora" valor={acta.hashBitacoraFinal} />
          <p className="texto-menor">Firmantes declarados: {acta.firmantes.join(', ')}</p>
        </div>
      </Tarjeta>

      <TablaLigera
        titulo="Bitácora encadenada de eventos"
        filas={acta.eventos}
        clave={(e) => String(e.id)}
        columnas={[
          { titulo: '#', celda: (e) => String(e.secuencia) },
          { titulo: 'Evento', celda: (e) => e.tipo },
          { titulo: 'Actor', celda: (e) => `${e.actor} (${e.rol})` },
          { titulo: 'Fecha', celda: (e) => new Date(e.ocurridoEn).toLocaleTimeString('es-PE') },
          { titulo: 'Hash', celda: (e) => e.hash.slice(0, 16) },
        ]}
      />
    </div>
  );
}
