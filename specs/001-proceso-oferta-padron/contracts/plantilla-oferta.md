# Contrato: archivo de oferta de plazas

Formato que acepta `POST /procesos/{procesoId}/oferta/cargas` (FR-009, FR-035). La plantilla se
descarga en `GET /plantillas/oferta` (FR-008).

## Archivo

- Formato `.xlsx` (primera hoja) o `.csv` UTF-8 separado por comas.
- Máximo 20 MB y 100 000 filas de datos (RN-024).
- La primera fila tiene exactamente estos encabezados, en este orden. Mayúsculas y tildes en los
  encabezados no importan.
- Se leen solo valores de texto: fórmulas, macros e imágenes se ignoran.

## Columnas

| # | Encabezado | Obligatorio | Formato | Validación (código de motivo) |
|---|---|---|---|---|
| 1 | `proceso` | Sí | `AAAA-P`, p. ej. `2026-II` | Igual al proceso de destino (`PROCESO_DISTINTO`) |
| 2 | `institucion` | Sí | Código de institución, p. ej. `MINSA` | Existe en el catálogo (`INSTITUCION_DESCONOCIDA`); es la dueña del establecimiento según el catálogo (`INSTITUCION_NO_CORRESPONDE`, RN-019); si carga una institución, es la suya (`INSTITUCION_AJENA`) |
| 3 | `codigo_renipress` | Sí | Hasta 8 dígitos | Existe en el catálogo (`ESTABLECIMIENTO_INEXISTENTE`) |
| 4 | `establecimiento` | No | Texto | Solo informativo; el establecimiento se identifica por el código |
| 5 | `departamento` | Sí | Texto | Junto con provincia y distrito, coincide con la ubicación del establecimiento (`UBICACION_INCOHERENTE`) |
| 6 | `provincia` | Sí | Texto | Ídem |
| 7 | `distrito` | Sí | Texto | Ídem |
| 8 | `profesion` | Sí | Nombre o código de profesión | Admitida en el proceso (`PROFESION_NO_ADMITIDA`) |
| 9 | `modalidad` | Sí | `REMUNERADA` o `EQUIVALENTE` | (`MODALIDAD_INVALIDA`) |
| 10 | `grado_dificultad` | Sí | `GD-1` … `GD-5` (también `1` … `5`) | (`GRADO_INVALIDO`) |
| 11 | `cantidad` | Sí | Entero | Mayor que 0 (`CANTIDAD_NO_POSITIVA`) |

Un campo obligatorio vacío da `CAMPO_VACIO`. Dos filas con el mismo `codigo_renipress`, `profesion`
y `modalidad` dan `DUPLICADO` en ambas (RN-021). Los textos se comparan sin distinguir tildes,
mayúsculas ni espacios sobrantes (RN-020).

## Errores del archivo completo

`FORMATO_INVALIDO` (no es `.xlsx` ni `.csv` válido), `ARCHIVO_DEMASIADO_GRANDE`,
`COLUMNAS_INCORRECTAS`, `ARCHIVO_VACIO`.

## Ejemplo (CSV)

```csv
proceso,institucion,codigo_renipress,establecimiento,departamento,provincia,distrito,profesion,modalidad,grado_dificultad,cantidad
2026-II,DIRESA-AYACUCHO,00003372,P.S. Ejemplo,AYACUCHO,HUAMANGA,AYACUCHO,MEDICINA,REMUNERADA,GD-3,1
2026-II,DIRESA-AYACUCHO,00003372,P.S. Ejemplo,Ayacucho,Huamanga,Ayacucho,ENFERMERIA,EQUIVALENTE,GD-3,2
```
