import { Icono, Menu, usePreferencias, type NombreIcono, type Tema } from '../diseno';

const TEMAS: [Tema, string, NombreIcono][] = [
  ['claro', 'Claro', 'sol'],
  ['oscuro', 'Oscuro', 'luna'],
  ['alto', 'Alto contraste', 'contraste'],
];

/**
 * Elección de tema en la cabecera (US3, FR-015): claro, oscuro, alto contraste o el del
 * dispositivo. Cambiar de tema no cierra diálogos ni detiene cargas: solo cambia `data-tema`.
 */
export function SelectorTema() {
  const { tema, temaElegido, elegirTema } = usePreferencias();
  const actual = TEMAS.find(([t]) => t === tema)!;
  return (
    <Menu
      etiqueta="Tema"
      etiquetaDisparador={`Tema: ${actual[1]}${temaElegido ? '' : ' (del dispositivo)'}`}
      disparador={<Icono nombre={actual[2]} decorativo />}
      elementos={[
        ...TEMAS.map(([t, texto, icono]) => ({ texto, icono, marcado: temaElegido && tema === t, alElegir: () => elegirTema(t) })),
        { texto: 'Como el dispositivo', icono: 'dispositivo' as const, marcado: !temaElegido, alElegir: () => elegirTema(null) },
      ]}
    />
  );
}
