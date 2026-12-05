# Contrato: archivo de padrón de postulantes habilitados

Formato que acepta `POST /procesos/{procesoId}/padron/cargas` (FR-019, FR-035). La plantilla se
descarga en `GET /plantillas/padron` (FR-018).

## Archivo

- Formato `.xlsx` (primera hoja) o `.csv` UTF-8 separado por comas.
- Máximo 20 MB y 100 000 filas de datos (RN-024).
- La primera fila tiene exactamente estos encabezados, en este orden.
- Opcional: junto con el archivo se envía `sha256_declarado`, el SHA-256 que entregó la entidad
  evaluadora. Si no coincide con el del archivo recibido, la carga se rechaza con
  `HASH_NO_COINCIDE` (FR-022).
- El archivo no tiene columnas de salud ni de discapacidad (RN-018). Una columna adicional da
  `COLUMNAS_INCORRECTAS`.

## Doble carga

El mismo padrón lo suben por separado dos Administradores funcionales distintos (RN-025). Las dos
copias coinciden si tienen los mismos registros con los mismos valores, aunque las filas estén en
otro orden (RN-026). Por eso cada copia debe prepararse a partir del archivo que entregó la entidad
evaluadora, no una a partir de la otra.

## Columnas

| # | Encabezado | Obligatorio | Formato | Validación (código de motivo) |
|---|---|---|---|---|
| 1 | `proceso` | Sí | `AAAA-P` | Igual al proceso de destino (`PROCESO_DISTINTO`) |
| 2 | `tipo_documento` | Sí | `DNI` o `CE` | (`DOCUMENTO_INVALIDO`) |
| 3 | `numero_documento` | Sí | DNI: 8 dígitos; CE: 9 a 12 caracteres alfanuméricos | (`DOCUMENTO_INVALIDO`) |
| 4 | `apellido_paterno` | Uno de los dos | Texto | Al menos un apellido (`CAMPO_VACIO`) |
| 5 | `apellido_materno` | Uno de los dos | Texto | Ídem |
| 6 | `nombres` | Sí | Texto | (`CAMPO_VACIO`) |
| 7 | `profesion` | Sí | Nombre o código de profesión | Admitida en el proceso (`PROFESION_NO_ADMITIDA`) |
| 8 | `nota` | Sí | Decimal con punto o coma, hasta 4 decimales | Dentro del rango configurado (`NOTA_FUERA_DE_RANGO`) |
| 9 | `nacio_en_extranjero` | Sí | `SI` / `NO` (también `S`/`N`, `1`/`0`) | (`VALOR_NO_BOOLEANO`) |

El mismo `numero_documento` repetido en la misma `profesion` da `DUPLICADO` en ambas filas
(RN-023); en profesiones distintas se admite, pero los nombres, los apellidos y
`nacio_en_extranjero` deben ser iguales en todas sus filas; si no, cada una da
`PERSONA_INCONSISTENTE` (RN-049).

Al comparar las dos copias (RN-026), la `nota` se compara por su valor numérico (`14.25` y
`14,2500` son iguales); los demás campos, tal como vienen, sin normalizar.

## Ejemplo (CSV, datos sintéticos)

```csv
proceso,tipo_documento,numero_documento,apellido_paterno,apellido_materno,nombres,profesion,nota,nacio_en_extranjero
2026-II,DNI,90000001,QUISPE,HUAMAN,ANA LUCIA,MEDICINA,14.2500,NO
2026-II,CE,X12345678,PEREZ,,JUAN CARLOS,ENFERMERIA,12.7000,SI
```
