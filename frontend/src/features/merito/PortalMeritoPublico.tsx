import { useEffect, useState } from 'react';
import {
  obtenerMeritoPublico,
  type FaseMerito,
  type NoAptoPublico,
  type PosicionMerito,
  type PublicacionMeritoPublica,
  type SalaProgramada,
} from '../../api/merito';
import {
  Aviso,
  BotonEnlace,
  Campo,
  EncabezadoPagina,
  Huella,
  Selector,
  TablaLigera,
  Tarjeta,
  type ColumnaLigera,
} from '../../diseno';
import { SorteoVerificable } from './SorteoVerificable';

const OPCIONES_FASE = [
  ['REMUNERADA', 'Remunerada'],
  ['EQUIVALENTE', 'Equivalente'],
] as const;

const COL_APTOS: ColumnaLigera<PosicionMerito>[] = [
  { titulo: 'Puesto', celda: (p) => String(p.puesto), numerica: true },
  { titulo: 'Profesión', celda: (p) => p.profesion },
  { titulo: 'Documento', celda: (p) => p.documentoEnmascarado },
  { titulo: 'Postulante', celda: (p) => p.nombreCompleto, principal: true },
  { titulo: 'Puntaje final', celda: (p) => <strong>{p.puntajeFinal}</strong>, numerica: true },
  { titulo: 'Inscripción (desempate)', celda: (p) => p.inscritoEn },
];

const COL_NO_APTOS: ColumnaLigera<NoAptoPublico>[] = [
  { titulo: 'Profesión', celda: (n) => n.profesion },
  { titulo: 'Documento', celda: (n) => n.documentoEnmascarado },
  { titulo: 'Postulante', celda: (n) => n.nombreCompleto, principal: true },
  { titulo: 'Causal', celda: (n) => n.causal },
];

const COL_SALAS: ColumnaLigera<SalaProgramada>[] = [
  { titulo: 'Profesión', celda: (s) => s.profesion },
  { titulo: 'Sala', celda: (s) => s.nombre, principal: true },
  { titulo: 'Puestos', celda: (s) => `${s.puestoDesde} – ${s.puestoHasta}` },
  { titulo: 'Horario (Lima)', celda: (s) => `${fecha.format(new Date(s.inicio))} – ${fecha.format(new Date(s.fin))}` },
  { titulo: 'Acceso', celda: (s) => s.id && <BotonEnlace href={`/publico/salas/${s.id}`}>Ver sala pública</BotonEnlace> },
];

const fecha = new Intl.DateTimeFormat('es-PE', { timeZone: 'America/Lima', dateStyle: 'medium', timeStyle: 'short' });

export function PortalMeritoPublico({ procesoId }: { procesoId: string }) {
  const [fase, setFase] = useState<FaseMerito>('REMUNERADA');
  const [profesion, setProfesion] = useState('');
  const [pub, setPub] = useState<PublicacionMeritoPublica | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let meta = document.querySelector<HTMLMetaElement>('meta[name="robots"]');
    if (!meta) {
      meta = document.createElement('meta');
      meta.name = 'robots';
      document.head.appendChild(meta);
    }
    meta.content = 'noindex, nofollow';
  }, []);

  useEffect(() => {
    let activo = true;
    obtenerMeritoPublico(procesoId, fase, profesion)
      .then((res) => {
        if (activo) {
          setError(null);
          setPub(res);
        }
      })
      .catch((e) => {
        if (activo) {
          setPub(null);
          setError(e instanceof Error ? e.message : 'La publicación oficial aún no está disponible.');
        }
      });
    return () => {
      activo = false;
    };
  }, [procesoId, fase, profesion]);

  return (
    <div className="pila-l">
      <EncabezadoPagina
        titulo="Portal de orden de mérito publicado"
        detalle="Consulta pública y de Veedor con documento enmascarado y huella verificable (sin indexación)"
        acciones={
          <Selector etiqueta="Fase" valor={fase} opciones={OPCIONES_FASE} alCambiar={(v) => setFase(v as FaseMerito)} />
        }
      />

      <Campo etiqueta="Filtrar por profesión" value={profesion} onChange={(e) => setProfesion(e.target.value)} />

      {error && (
        <Aviso tono="info" titulo="Publicación">
          {error}
        </Aviso>
      )}

      {pub && (
        <>
          <Tarjeta titulo={`Proceso ${pub.procesoCodigo} · Fase ${pub.fase}`} vidrio>
            <div className="pila-s">
              <Huella valor={pub.huellaMerito} etiqueta="Huella del listado de mérito" />
              {pub.huellaPrograma && <Huella valor={pub.huellaPrograma} etiqueta="Huella del programa de salas" />}
            </div>
          </Tarjeta>

          <SorteoVerificable
            procesoId={procesoId}
            fase={fase}
            puedeSortear={false}
            gruposPendientes={[]}
            actas={pub.actasSorteo}
          />

          <Tarjeta titulo="Listado oficial de postulantes aptos" vidrio>
            {pub.aptos.length === 0 ? (
              <Aviso tono="info">Sin postulantes aptos para el filtro.</Aviso>
            ) : (
              <TablaLigera
                titulo="Aptos por orden de mérito"
                columnas={COL_APTOS}
                filas={pub.aptos}
                clave={(p) => `${p.profesion}-${p.puesto}`}
                desplazable
              />
            )}
          </Tarjeta>

          <Tarjeta titulo="Listado oficial de postulantes no aptos" vidrio>
            {pub.noAptos.length === 0 ? (
              <Aviso tono="info">Sin postulantes no aptos para el filtro.</Aviso>
            ) : (
              <TablaLigera
                titulo="No aptos con causal"
                columnas={COL_NO_APTOS}
                filas={pub.noAptos}
                clave={(n) => `${n.profesion}-${n.documentoEnmascarado}-${n.nombreCompleto}`}
                desplazable
              />
            )}
          </Tarjeta>

          <Tarjeta titulo="Programa de salas de adjudicación" vidrio>
            {pub.salas.length === 0 ? (
              <Aviso tono="info">El programa de salas aún no ha sido publicado.</Aviso>
            ) : (
              <TablaLigera
                titulo="Salas publicadas"
                columnas={COL_SALAS}
                filas={pub.salas}
                clave={(s) => s.id ?? `${s.profesion}-${s.puestoDesde}-${s.nombre}`}
                desplazable
              />
            )}
          </Tarjeta>
        </>
      )}
    </div>
  );
}
