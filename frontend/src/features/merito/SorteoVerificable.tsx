import { useState } from 'react';
import {
  ejecutarSorteo,
  verificarActaSorteo,
  type ActaSorteo,
  type FaseMerito,
  type VerificacionSorteo,
} from '../../api/merito';
import { Aviso, Boton, Campo, Huella, Tarjeta, anunciar } from '../../diseno';

export interface GrupoEmpatado {
  profesion: string;
  grupoClave: string;
  cantidad: number;
}

export function SorteoVerificable({
  procesoId,
  fase,
  puedeSortear,
  gruposPendientes,
  actas,
  alCompletar,
}: {
  procesoId: string;
  fase: FaseMerito;
  puedeSortear: boolean;
  gruposPendientes: GrupoEmpatado[];
  actas: ActaSorteo[];
  alCompletar?: () => void;
}) {
  const [semillas, setSemillas] = useState<Record<string, string>>({});
  const [enviando, setEnviando] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [verificaciones, setVerificaciones] = useState<Record<string, VerificacionSorteo>>({});

  async function sortear(g: GrupoEmpatado) {
    const semilla = (semillas[g.grupoClave] ?? '').trim();
    if (semilla.length < 4) {
      setError('Ingrese una semilla pública de al menos 4 caracteres.');
      return;
    }
    setError(null);
    setEnviando(g.grupoClave);
    try {
      await ejecutarSorteo(procesoId, {
        fase,
        profesion: g.profesion,
        grupoClave: g.grupoClave,
        semillaPublica: semilla,
      });
      anunciar(`Sorteo ejecutado para ${g.profesion} (${g.grupoClave}).`);
      alCompletar?.();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo ejecutar el sorteo.');
    } finally {
      setEnviando(null);
    }
  }

  async function comprobar(actaId: string) {
    setError(null);
    try {
      const v = await verificarActaSorteo(actaId);
      setVerificaciones((prev) => ({ ...prev, [actaId]: v }));
      anunciar(v.valido ? 'Acta verificada: coincide la huella SHA-256.' : 'La verificación detectó una discrepancia.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'No se pudo verificar el acta.');
    }
  }

  if (gruposPendientes.length === 0 && actas.length === 0) {
    return null;
  }

  return (
    <Tarjeta titulo="Sorteo público verificable" vidrio>
      <div className="pila-m">
        {error && (
          <Aviso tono="error" titulo="Sorteo" vivo>
            {error}
          </Aviso>
        )}

        {gruposPendientes.map((g) => (
          <div key={g.grupoClave} className="pila-s">
            <Aviso tono="info" titulo={`Empate pendiente en ${g.profesion}`}>
              Grupo <strong>{g.grupoClave}</strong> ({g.cantidad} postulantes con el mismo puntaje e instante de inscripción).
            </Aviso>
            {puedeSortear && (
              <div className="fila-m">
                <Campo
                  etiqueta="Semilla pública del acto"
                  ayuda="Mínimo 4 caracteres (ej. código de acta o número público)."
                  value={semillas[g.grupoClave] ?? ''}
                  onChange={(e) => setSemillas((prev) => ({ ...prev, [g.grupoClave]: e.target.value }))}
                />
                <Boton
                  variante="primario"
                  cargando={enviando === g.grupoClave}
                  onClick={() => void sortear(g)}
                >
                  Ejecutar sorteo
                </Boton>
              </div>
            )}
          </div>
        ))}

        {actas.map((a) => {
          const ver = verificaciones[a.id];
          return (
            <div key={a.id} className="pila-s">
              <p>
                <strong>{a.profesion}</strong> · Grupo {a.grupoClave} · Semilla: <code>{a.semillaPublica}</code> · Algoritmo:{' '}
                <code>{a.algoritmo}</code>
              </p>
              <Huella valor={a.huellaActa} etiqueta="Huella del acta" />
              <div className="fila-s">
                <Boton variante="secundario" onClick={() => void comprobar(a.id)}>
                  Verificar reproducibilidad
                </Boton>
                {ver && (
                  <Aviso tono={ver.valido ? 'exito' : 'error'} titulo={ver.valido ? 'Acta íntegra' : 'Discrepancia'}>
                    {ver.valido
                      ? 'La semilla y los participantes reproducen exactamente la misma huella y orden.'
                      : 'La huella recalculada no coincide con la registrada.'}
                  </Aviso>
                )}
              </div>
            </div>
          );
        })}
      </div>
    </Tarjeta>
  );
}
