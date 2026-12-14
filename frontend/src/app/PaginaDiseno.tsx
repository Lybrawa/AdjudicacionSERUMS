import { useMemo, useState } from 'react';
import { useSearchParams } from 'react-router';
import {
  Aviso,
  Boton,
  BotonEnlace,
  Campo,
  Casilla,
  Dialogo,
  Estado,
  Insignia,
  Lista,
  Logo,
  Menu,
  Migas,
  Paginacion,
  Pestanas,
  SubirArchivo,
  Tabla,
  Tarjeta,
  TarjetaCifra,
  usePreferencias,
  type Columna,
  type Tema,
} from '../diseno';

interface Plaza {
  codigo: string;
  establecimiento: string;
  region: string;
  plazas: number;
}

const REGIONES = ['Ayacucho', 'Cusco', 'Puno', 'Loreto', 'Piura', 'Junín'];

/** Plazas sintéticas para revisar la tabla (y medirla con 40 000 filas en tabla-grande.spec.ts). */
export function plazasSinteticas(n: number): Plaza[] {
  return Array.from({ length: n }, (_, i) => ({
    codigo: `EESS-${String(i + 1).padStart(5, '0')}`,
    establecimiento: `Puesto de salud ${i + 1}`,
    region: REGIONES[i % REGIONES.length],
    plazas: (i * 7) % 13,
  }));
}

const COLUMNAS: Columna<Plaza>[] = [
  { titulo: 'Código', celda: (f) => f.codigo, ordenable: (f) => f.codigo, ancho: '22%' },
  { titulo: 'Establecimiento', celda: (f) => f.establecimiento, ancho: '38%' },
  { titulo: 'Región', celda: (f) => f.region, ordenable: (f) => f.region, ancho: '22%' },
  { titulo: 'Plazas', celda: (f) => f.plazas, numerica: true, ordenable: (f) => f.plazas, ancho: '18%' },
];

const PROFESIONES = [
  ['', 'Todas'],
  ['MED', 'Medicina'],
  ['ENF', 'Enfermería'],
  ['OBS', 'Obstetricia'],
  ['ODO', 'Odontología'],
] as const;

const TEMAS: [Tema, string][] = [
  ['claro', 'Claro'],
  ['oscuro', 'Oscuro'],
  ['alto', 'Alto contraste'],
];

/**
 * Página «Sistema de diseño» (T038): cada componente con sus estados, en el tema elegido.
 * Solo existe en desarrollo (`/diseno`); sirve para revisar y para las capturas visuales.
 */
export default function PaginaDiseno() {
  const { tema, elegirTema } = usePreferencias();
  const [profesion, setProfesion] = useState('');
  const [marcada, setMarcada] = useState(true);
  const [dialogo, setDialogo] = useState(false);
  const [pestana, setPestana] = useState('botones');
  const [pagina, setPagina] = useState(1);
  const [parametros] = useSearchParams();
  const pedidas = Number(parametros.get('filas'));
  const cuantas = Math.min(pedidas || 60, 100_000);
  const plazas = useMemo(() => plazasSinteticas(cuantas), [cuantas]);
  const tabla = <Tabla titulo={`Plazas sintéticas (${cuantas.toLocaleString('es-PE')})`} columnas={COLUMNAS} filas={plazas} clave={(f) => f.codigo} />;

  // Con ?filas=N la página muestra solo la tabla: así se mide su desplazamiento (tabla-grande.spec.ts).
  if (pedidas) {
    return (
      <main id="contenido" className="pila texto-ancho">
        <h1>Tabla grande</h1>
        {tabla}
      </main>
    );
  }

  return (
    <main id="contenido" className="pila-l texto-ancho">
      <div className="fila-separada">
        <Logo />
        <Menu
          etiqueta="Tema"
          disparador={`Tema: ${TEMAS.find(([t]) => t === tema)?.[1]}`}
          elementos={TEMAS.map(([t, texto]) => ({ texto, marcado: t === tema, alElegir: () => elegirTema(t) }))}
        />
      </div>
      <Migas pares={[['Inicio', '/'], ['Sistema de diseño']]} />
      <h1>Sistema de diseño</h1>

      <Pestanas
        etiqueta="Grupos de componentes"
        pestanas={[
          { id: 'botones', titulo: 'Botones' },
          { id: 'formularios', titulo: 'Formularios' },
          { id: 'mensajes', titulo: 'Mensajes' },
        ]}
        activa={pestana}
        alCambiar={setPestana}
      >
        {pestana === 'botones' && (
          <div className="pila">
            <div className="fila">
              <Boton>Primario</Boton>
              <Boton variante="secundario">Secundario</Boton>
              <Boton variante="peligro">Peligro</Boton>
              <Boton variante="fantasma">Fantasma</Boton>
              <Boton disabled>Deshabilitado</Boton>
              <Boton cargando>Guardar</Boton>
              <Boton icono="descargar" variante="secundario" etiqueta="Descargar" />
              <BotonEnlace a="/procesos" variante="secundario">
                Enlace
              </BotonEnlace>
            </div>
            <Boton onClick={() => setDialogo(true)}>Abrir diálogo</Boton>
            <Dialogo
              titulo="¿Aprobar la oferta?"
              abierto={dialogo}
              alCerrar={() => setDialogo(false)}
              acciones={
                <>
                  <Boton variante="secundario" onClick={() => setDialogo(false)}>
                    Cancelar
                  </Boton>
                  <Boton onClick={() => setDialogo(false)}>Aprobar</Boton>
                </>
              }
            >
              <p>La oferta quedará vigente para el proceso.</p>
            </Dialogo>
          </div>
        )}
        {pestana === 'formularios' && (
          <div className="pila">
            <Campo etiqueta="Nombre del proceso" ayuda="Por ejemplo, 2026-II." required />
            <Campo etiqueta="Código" error="El código ya existe." defaultValue="2026-II" />
            <Campo etiqueta="Motivo" multilinea />
            <Lista etiqueta="Profesión" opciones={PROFESIONES} valor={profesion} alCambiar={setProfesion} activo={profesion !== ''} />
            <Casilla etiqueta="Solo con errores" marcada={marcada} alCambiar={setMarcada} />
            <SubirArchivo etiqueta="Archivo de la oferta" alElegir={() => {}} />
          </div>
        )}
        {pestana === 'mensajes' && (
          <div className="pila">
            <Aviso tono="info" titulo="Información">
              El proceso está en preparación.
            </Aviso>
            <Aviso tono="exito">La carga se registró.</Aviso>
            <Aviso tono="error" titulo="No se pudo guardar">
              Reintente en unos minutos.
            </Aviso>
            <div className="fila">
              <Insignia estado="EN_PREPARACION" />
              <Insignia estado="LISTO_PARA_CONVOCAR" />
              <Insignia estado="CON_ERRORES" />
              <Insignia estado="REEMPLAZADA" />
            </div>
            <Estado tipo="vacio" mensaje="No hay procesos todavía." />
            <Estado tipo="error" mensaje="El servicio no responde." accion={<Boton variante="secundario">Reintentar</Boton>} />
          </div>
        )}
      </Pestanas>

      <div className="rejilla">
        <TarjetaCifra titulo="Cargas con errores" valor={3} tono="error" enlace="/procesos" />
        <TarjetaCifra titulo="Esperan aprobación" valor={5} tono="acento" enlace="/procesos" />
        <TarjetaCifra titulo="Avisos sin leer" valor={null} tono="neutro" enlace="/avisos" />
      </div>
      <Tarjeta titulo="Tarjeta de vidrio" vidrio>
        <p>Superficie translúcida sobre el fondo; sólida en alto contraste.</p>
        <Paginacion pagina={pagina} total={4} alCambiar={setPagina} />
      </Tarjeta>
      {tabla}
      <Logo variante="carga" />
    </main>
  );
}
