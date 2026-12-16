# Prompts de las fotos (Z-Image Turbo, 2026-12-12)

Reglas comunes: luz fría, azules y verdes apagados; sin amarillo, ámbar ni luz cálida; sin texto,
logos ni insignias. Después se revisan con `procesar.py --revisar` (amarillo ≤ 0,5 %).

| Foto | Tamaño | Semilla | Prompt |
|---|---|---|---|
| `fondo-claro` | 1536×864 | 556005 | Wide landscape photograph, misty Andean mountain trail in Peru in the morning. A small rural health post building with white walls on the right, a distant health worker in a white coat walking away on a stone path carrying a bag, terraced green hills and dry grass, thick pale fog over the valley. Very soft cool light, pale blue-grey and sage green palette, high key, low contrast, airy, no yellow, no sun, wide 24mm lens, no text, no logos. |
| `fondo-oscuro` | 1536×864 | 296712 | Wide landscape photograph at night, Andean mountains in Peru under a deep navy sky with stars and thin clouds. A small rural health post building in the valley with cool white light in one window, misty mountain ridges, stone path. Dark low key image, deep blue and teal palette, moonlight, no yellow, no orange, no warm lights, calm and quiet, wide 24mm lens, long exposure, no text, no logos. |
| `proceso-posta` | 1152×864 | 128538 | Photograph of a small rural health post in the Andes of Peru: one-storey building with white and light blue walls and a grey corrugated metal roof, surrounded by tall eucalyptus trees, a few adobe houses nearby, steep green terraced mountains behind under an overcast blue-grey sky. Cool natural light, muted greens and blues, no yellow, no sunlight, 35mm documentary style, no people, no text, no signs, no logos. |

Pendiente para la etapa 2: la foto de inicio del postulante (`postulante-inicio`) se genera cuando
se diseñen las pantallas del postulante.

## Inicio de sesión (Gemini y video)

Las fotos `acceso-dia` y `acceso-noche` se generaron en Gemini (plan Pro) con esta idea: médica
peruana de unos 30 años, de piel clara, con bata blanca y estetoscopio, brazos cruzados y sonriendo,
a la izquierda del centro; casa de adobe con techo de teja y un foco incandescente apagado sobre la
puerta; valle andino en temporada de lluvias con andenes verdes, neblina baja y cielo azul con
nubes; casas lejanas con focos; luz natural suave; blanco no saturado; fotorrealista, sin texto.
La versión de noche pide la misma escena de noche, con los focos encendidos en luz naranja.

Los videos se pidieron como cinemagrafía en bucle: cámara fija, nubes y neblina que se mueven, la
médica en la misma pose con movimientos leves (respira, parpadea, el cabello se mueve con el
viento), sin texto ni sonido, y el último cuadro igual al primero.

## Aurora andina (fondo del personal), 2026-12-13

- Día: «Imagen horizontal 16:9 para fondo de aplicación web debajo de paneles de vidrio. Minimalista, suave, desenfocada, tipo aurora con manchas de luz difusas en celeste #38bdf8, azul #1a55da y toques de marino #0f2a66. Mitad inferior: siluetas lejanas de los Andes en capas con niebla, azul pálido. Abajo a la derecha, un pueblo andino apenas sugerido con leve resplandor cálido naranja de luz incandescente (nada amarillo). Sin personas, texto ni logos.»
- Noche: «Misma composición: cielo marino casi negro con auroras difusas en azul y algo de celeste, cordillera en siluetas oscuras con niebla azulada y, abajo a la derecha, el pueblo con luces cálidas naranjas de focos incandescentes (nada amarillo).»

## Valle andino (fondo del personal en video), 2026-12-13

- Imagen día: «Fotografía 16:9 fotorrealista y cinematográfica: valle de los Andes peruanos de día, sin personas; cordillera en capas con cumbres nevadas, andenes verdes, nubes bajas y niebla, cielo azul claro; abajo a la derecha un pequeño pueblo de adobe y teja. Tonos azules y verdes suaves, sin texto ni logos.»
- Imagen noche: «Mismo valle de noche: siluetas azul oscuro, cumbres nevadas a la luz de la luna, niebla azulada, cielo marino con estrellas; el pueblo con luces cálidas naranjas de focos incandescentes (nada amarillo).»
- Video: «Crea un VIDEO 16:9 a partir de la fotografía, mismo encuadre, cámara fija, movimiento sutil: nubes y niebla que avanzan lento (de noche además estrellas que titilan y luces del pueblo que parpadean). Sin personas, texto ni música; pensado para bucle.»

## Tablero del postulante (2026-12-16, Z-Image Turbo, 1536×864)

- `postulante-egresados`: «Documentary photo, four young Peruvian health science graduates (two women, two men, Andean and mestizo features) in clean white lab coats, smiling and talking together in a colonial university courtyard with stone arches and green plants, soft overcast daylight, cool neutral color grading, no yellow tones, no logos, no text, shallow depth of field, natural candid moment, 35mm».
