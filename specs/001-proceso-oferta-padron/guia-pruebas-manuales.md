# Guía de pruebas manuales — T168

Recorrido de los 40 escenarios de [`quickstart.md`](quickstart.md) en el entorno local real (API,
Keycloak, ClamAV y PostgreSQL de `deploy/docker-compose.dev.yml`, con la página pública en Cloudflare
Pages), más las mediciones con personas de **SC-001** y **SC-009**. Los resultados se anotan en
[`evidencia/quickstart.md`](evidencia/quickstart.md).

## 1. El kit de archivos

Todo está en la carpeta **`pruebas-manuales/`** de la raíz del repositorio. Git la ignora, porque son
18 MB de datos sintéticos que se pueden regenerar. Para volver a armarla, ejecute desde la raíz:

```powershell
python backend/testdata/kit-manual/armar.py
```

Cada archivo lleva delante el número del escenario en que se usa:

| Archivo | Escenario | Para qué |
|---------|-----------|----------|
| `04-oferta_errores.csv` | 4 | Oferta con 25 errores sembrados |
| `04-errores_esperados.csv` | 4 | Los 25 errores que debe traer el reporte (fila, columna, código) |
| `05-07-oferta_valida.xlsx` | 5 y 7 | Oferta válida: 15 000 filas, 30 033 plazas |
| `09-padron_errores.xlsx` | 9 | Padrón con 25 errores sembrados |
| `09-errores_esperados.csv` | 9 | Los 25 errores que debe traer el reporte |
| `10-11-15-padron_valido.csv` | 10, 11, 12 y 15 | Padrón válido de 40 000 registros |
| `13-padron_3_diferencias.csv` | 13 | Copia del padrón con exactamente 3 diferencias |
| `15-padron_otro_orden.csv` | 15 | El mismo padrón válido en otro orden |
| `22-verificar.py` | 22 | Verifica las firmas de la página pública |
| `25-resolucion_rectificacion.pdf` | 25 | Documento de la resolución (PDF sintético) |
| `28-padron_correccion_fuera_de_alcance.csv` | 28 | Cambia la nota autorizada **y** otra que no lo está |
| `29-padron_correccion_valida.csv` | 29 | Cambia solo la nota autorizada |
| `36-oferta_aya_con_essalud.csv` | 36 | Oferta de DIRESA Ayacucho con una fila de EsSalud (fila 3) |
| `37-oferta_diresa_aya.csv`, `37-oferta_essalud.csv` | 37 | Oferta parcial de cada institución |
| `consola.js` | Varios | Ayudas para intentar lo que la web no ofrece a ese usuario (ver sección 4) |
| `esperado.json` | 4, 5, 9, 13 y 16 | Totales, errores y diferencias esperados |
| `sc-009/participante-N-proceso-…xlsx` | SC-009 | Un archivo con 10 errores por participante |
| `sc-009/clave-errores-sembrados.csv` | SC-009 | Los 10 errores, solo para quien mide |

Se probaron contra la API real, Keycloak y ClamAV antes de entregarlos (2026-12-05): los dos
padrones corregidos, el PDF, los archivos por institución, el archivo de SC-009 (da exactamente 10
errores), el verificador de firmas y las funciones de `consola.js`.

## 2. Preparar el entorno

Todos los comandos se ejecutan en PowerShell, desde la raíz del repositorio.

**2.1. Base de datos vacía.** El escenario 1 crea el proceso 2026-II, y la base actual ya lo tiene,
igual que 2027-I y otros, creados durante T165 y la preparación del kit. Para empezar de cero,
detenga la API (`Ctrl+C` en su terminal) y borre los datos de los contenedores. **Este comando
elimina sin vuelta atrás todo lo que hay en la base local:**

```powershell
docker compose -f deploy/docker-compose.dev.yml --env-file deploy/.env down -v
```

**2.2. Levantar los servicios** (Postgres, Keycloak y ClamAV; ClamAV puede tardar unos minutos en
cargar sus firmas):

```powershell
docker compose -f deploy/docker-compose.dev.yml --env-file deploy/.env up -d postgres keycloak clamav
```

Espere alrededor de un minuto: Keycloak importa el reino `serums-dev` al arrancar, y la API lo
necesita para iniciar sesión. Está listo cuando `http://localhost:8081/realms/serums-dev` responde
en el navegador.

**2.3. Preparar la base y arrancar la API**, en una terminal que quedará abierta:

```powershell
$env:Path += ';C:\Program Files\Go\bin'
```

```powershell
Get-Content backend/.env | Where-Object { $_ -match '^[A-Z_]+=' } | ForEach-Object { $n, $v = $_ -split '=', 2; Set-Item "env:$n" $v }
```

```powershell
go -C backend run ./cmd/migrate up; go -C backend run ./cmd/seed
```

```powershell
$env:GITHUB_TOKEN = [System.Net.NetworkCredential]::new('', (Read-Host 'Token' -AsSecureString)).Password
```

```powershell
go -C backend run ./cmd/api
```

**2.4. Arrancar la web**, en otra terminal:

```powershell
npm --prefix frontend run dev -- --strictPort
```

Si responde que el puerto 5173 está en uso, la web ya estaba corriendo y no hace falta arrancarla.
Abra `http://localhost:5173`.

### Usuarios

La contraseña de todos es el valor de `KC_DEV_PASSWORD` en `deploy/.env`.

| Usuario | Rol |
|---------|-----|
| `admin1`, `admin2` | Administrador funcional |
| `aprobador1`, `aprobador2` | Aprobador DIGEP |
| `auditor1` | Auditor (solo lectura) |
| `inst-diresa-aya` | Institución ofertante: DIRESA Ayacucho |
| `inst-essalud` | Institución ofertante: EsSalud |

Para cambiar de usuario, cierre la sesión en la web: también se cierra la de Keycloak, así que al
volver a entrar se piden usuario y contraseña. Para tener dos usuarios abiertos a la vez (por
ejemplo, admin1 y aprobador1), use una ventana de incógnito para el segundo.

## 3. Valores para el escenario 1

Escriba la configuración a mano en el formulario del proceso: es parte de lo que mide SC-001. En
cada regla, la **norma** es el mismo texto: `Instructivo SERUMS 2026-II (ejemplo sintético), numeral N`,
con el numeral de la tabla.

| Regla | Valor | Numeral |
|-------|-------|---------|
| `peso_evaluacion` | 0.70 | 1 |
| `peso_promedio_ponderado` | 0.30 | 1 |
| `decimales_puntaje` | 4 | 2 |
| `bonificaciones` | (vacío) | 3 |
| `criterio_desempate` | NOTA_EVALUACION, PROMEDIO_PONDERADO, FECHA_DE_INSCRIPCION | 4 |
| `numero_llamados` | 3 | 5 |
| `intentos_por_turno` | 2 | 5 |
| `tiempo_turno_segundos` | 60 | 5 |
| `fases` | REMUNERADA, EQUIVALENTE | 6 |
| `nota_minima` | 0 | 7 |
| `nota_maxima` | 20 | 7 |
| `profesiones_admitidas` | MEDICINA, ENFERMERIA, OBSTETRICIA, ODONTOLOGIA, QUIMICO_FARMACEUTICO, NUTRICION, PSICOLOGIA, BIOLOGIA | 8 |

Cronograma, en hora de Lima. Todos los hitos van de **08:00** a **18:00**:

| Hito | Inicio | Fin |
|------|--------|-----|
| Convocatoria del proceso | 17/08/2026 | 17/08/2026 |
| Publicación del cronograma | 17/08/2026 | 17/08/2026 |
| Publicación del instructivo | 17/08/2026 | 17/08/2026 |
| Publicación de la oferta de plazas remuneradas y equivalentes | 18/08/2026 | 18/08/2026 |
| Periodo de inscripción | 19/08/2026 | 25/08/2026 |
| Revisión de las inscripciones | 26/08/2026 | 30/08/2026 |
| Publicación del listado de postulantes aptos y observados | 01/09/2026 | 01/09/2026 |
| Subsanación de observaciones de los postulantes observados | 03/09/2026 | 04/09/2026 |
| Publicación del listado de postulantes aptos y no aptos | 08/09/2026 | 08/09/2026 |
| Publicación del listado de aptos a la fase remunerada | 09/09/2026 | 09/09/2026 |
| Publicación del programa de adjudicación de plazas remuneradas | 10/09/2026 | 10/09/2026 |
| Adjudicación nacional de plazas remuneradas | 14/09/2026 | 16/09/2026 |
| Publicación del listado de adjudicados de la modalidad remunerada | 17/09/2026 | 17/09/2026 |
| Publicación del listado de aptos a la fase equivalente | 18/09/2026 | 18/09/2026 |
| Publicación del programa de adjudicación de plazas equivalentes | 19/09/2026 | 19/09/2026 |
| Adjudicación nacional de plazas equivalentes | 21/09/2026 | 22/09/2026 |
| Publicación del listado de adjudicados de la modalidad equivalente | 23/09/2026 | 23/09/2026 |
| Inicio del SERUMS remunerado y equivalente | 01/10/2026 | 01/10/2026 |
| Presentación de documentos al coordinador regional | 01/10/2026 | 05/10/2026 |
| Inducción de las instituciones ofertantes | 02/10/2026 | 03/10/2026 |
| Inducción para adjudicatarios de plazas del sector educación | 03/10/2026 | 04/10/2026 |
| Inducción nacional para adjudicatarios de plazas del sector salud | 04/10/2026 | 05/10/2026 |
| Inducción regional para adjudicatarios del sector salud | 06/10/2026 | 08/10/2026 |
| Desplazamiento de los profesionales a sus establecimientos | 09/10/2026 | 12/10/2026 |
| Inducción de redes, microrredes y establecimientos | 11/10/2026 | 13/10/2026 |
| Inicio de actividades en los establecimientos | 14/10/2026 | 14/10/2026 |

## 4. Las ayudas de la consola (`consola.js`)

Varios escenarios piden intentar algo que la web no ofrece a ese usuario: el botón no aparece o está
desactivado. Primero compruebe eso en la pantalla, que ya es parte del resultado. Luego confirme que
la API también lo rechaza:

1. Con el usuario que indica el escenario, abra la página **del proceso** en la web.
2. Pulse `F12` y abra la pestaña **Consola**. La primera vez, Chrome pide escribir `allow pasting`
   antes de dejar pegar.
3. Abra `pruebas-manuales/consola.js` con el Bloc de notas, copie todo, péguelo en la consola y
   pulse Enter.
4. Escriba la función del escenario, por ejemplo `escenario6()`, y pulse Enter. La consola muestra el
   código HTTP y el código de error, por ejemplo `HTTP 403 PERMISO_DENEGADO`.

Al cambiar de página o de usuario, vuelva a pegar el archivo.

## 5. Los 40 escenarios

Hágalos en orden: cada uno parte del estado que deja el anterior. **Desde el escenario 1 hasta el 20,
cronometre (SC-001).**

### Preparación del proceso 2026-II (1 a 20)

| # | Usuario | Qué hacer | Qué debe pasar |
|---|---------|-----------|----------------|
| 1 | admin1 | Crear el proceso 2026-II y llenar la configuración de la sección 3 | Estado «En preparación»; configuración versión 1 completa |
| 2 | admin1 | Cambiar `tiempo_turno_segundos` a 90, con un motivo | Versión 2 con autor y motivo; la 1 sigue en el historial |
| 3 | admin1 | Intentar crear otra vez el proceso 2026-II | Rechazo `PROCESO_DUPLICADO` |
| 4 | admin1 | Subir `04-oferta_errores.csv` y descargar el reporte de errores | No se incorpora nada; el reporte trae los mismos 25 errores de `04-errores_esperados.csv` |
| 5 | admin1 | Subir `05-07-oferta_valida.xlsx` | Oferta en «Borrador»; 15 000 filas y 30 033 plazas, con los totales de `esperado.json` |
| 6 | admin1 | Comprobar que no hay botón para aprobar; luego `escenario6()` | `HTTP 403 PERMISO_DENEGADO`, registrado en la auditoría |
| 7 | aprobador1, luego admin1 | aprobador1 devuelve la oferta con observaciones; admin1 las ve y vuelve a subir `05-07-oferta_valida.xlsx` | La versión devuelta pasa a «Reemplazada»; la nueva queda en «Borrador» |
| 8 | aprobador1 | Aprobar la oferta con el número de resolución `RD 001-2026-DIGEP` | Oferta «Aprobada» |
| 9 | admin1 | Subir `09-padron_errores.xlsx` | Carga «Con errores», con los 25 errores de `09-errores_esperados.csv`; no cuenta como primera carga |
| 10 | admin1 | Subir `10-11-15-padron_valido.csv` declarando el SHA-256 `0000000000000000000000000000000000000000000000000000000000000000` | Carga «Rechazada» con `HASH_NO_COINCIDE` |
| 11 | admin1 | Subir `10-11-15-padron_valido.csv` (sin SHA-256 o con el correcto, ver nota 1) | Versión «Esperando segunda carga» |
| 12 | admin1 | Intentar subir la segunda copia (`10-11-15-padron_valido.csv` otra vez) | Rechazo `MISMA_PERSONA_DOBLE_CARGA` |
| 13 | admin2 | Subir `13-padron_3_diferencias.csv` | «Pendiente de aprobación», no coinciden; la comparación muestra 3 diferencias: 86033342 MEDICINA (solo en la carga A), 00000001 MEDICINA (solo en la B) y 43483460 QUIMICO_FARMACEUTICO (nota distinta) |
| 14 | aprobador1 | Ver que «Aprobar padrón» está desactivado; `escenario14()`; luego rechazar con un motivo | `HTTP 409 CARGAS_NO_COINCIDEN`; al rechazar, la versión y las dos cargas quedan «No aprobadas» |
| 15 | admin1, luego admin2 | admin1 sube `10-11-15-padron_valido.csv`; admin2 sube `15-padron_otro_orden.csv` | Las dos cargas coinciden registro por registro |
| 16 | aprobador1 | Aprobar el padrón | Padrón «Aprobado»; totales por profesión iguales a `esperado.json` |
| 17 | admin1, aprobador1, auditor1 | Abrir el registro de archivos | Aparecen todas las cargas de los escenarios 4 a 16, con autor, fecha, huella y estado |
| 18 | admin1, luego auditor1 | admin1 ve que no puede descargar el padrón y ejecuta `escenario18()`; auditor1 lo descarga desde el registro | admin1: `HTTP 403`. auditor1: descarga. La auditoría registra las dos acciones |
| 19 | auditor1 | Ver que no hay formularios de carga; `escenario19()` | Las dos llamadas: `HTTP 403 SOLO_LECTURA` |
| 20 | admin1 | Consultar «qué falta» y marcar el proceso como listo | «Listo para convocar»; tres huellas calculadas. **Fin del cronómetro de SC-001** |

**Nota 1.** El SHA-256 correcto se obtiene con
`(Get-FileHash pruebas-manuales\10-11-15-padron_valido.csv).Hash.ToLower()`.

### Página pública y congelamiento (21 a 23)

| # | Usuario | Qué hacer | Qué debe pasar |
|---|---------|-----------|----------------|
| 21 | — | Esperar unos minutos y abrir `https://serums-huellas-pruebas.pages.dev` (ver nota 2) | Fila 1 `CIERRE` del proceso 2026-II con las tres huellas; ningún dato personal |
| 22 | — | Verificar las firmas con los comandos de la nota 3 | `Fila 1 (CIERRE): Signature Verified Successfully` |
| 23 | admin1 | Ver que ya no hay formularios de carga; `escenario23()` | `HTTP 409 PROCESO_CONGELADO`, registrado en la auditoría |

**Nota 2.** El quickstart dice `http://localhost:8090` porque supone la publicación local. En este
entorno la API publica en GitHub (`PUBLICACION_DESTINO=github`) y Cloudflare Pages la sirve. La API
sube un commit por archivo y Cloudflare los despliega de uno en uno, así que la primera publicación
tarda unos minutos. Ese archivo `2026-II.json` reemplaza al que dejó T165.

**Nota 3.** Para verificar las firmas:

```powershell
New-Item -ItemType Directory -Force $env:TEMP\verificar | Out-Null; Set-Location $env:TEMP\verificar
```

```powershell
Invoke-WebRequest https://serums-huellas-pruebas.pages.dev/procesos/2026-II.json -OutFile 2026-II.json; Invoke-WebRequest https://serums-huellas-pruebas.pages.dev/clave-publica.pem -OutFile clave-publica.pem
```

```powershell
python "C:\Users\rogge\Documents\Ciclo 8\Arquitectura de Software\Trabajo-Final\pruebas-manuales\22-verificar.py" 2026-II.json clave-publica.pem
```

`22-verificar.py` hace lo mismo que el `verificar.sh` publicado, pero sin `jq`. Usa el OpenSSL que
viene con Git para Windows.

### Corrección mediante resolución (24 a 31)

| # | Usuario | Qué hacer | Qué debe pasar |
|---|---------|-----------|----------------|
| 24 | admin1 | Ver «No hay resoluciones registradas»; `escenario24()` | `HTTP 422 RESOLUCION_REQUERIDA` |
| 25 | admin1 | Registrar la resolución (nota 4) y pulsar «Solicitar reapertura» | Resolución en la tabla; reapertura «Solicitada» |
| 26 | admin1, luego aprobador1 | admin1 ve que no hay botón de confirmar y ejecuta `escenario26()`; aprobador1 abre el documento, revisa el alcance y confirma | admin1: `HTTP 403 PERMISO_DENEGADO` (nota 5). aprobador1: proceso «En corrección», solo con el padrón desbloqueado |
| 27 | admin1 | Ver que no hay formulario de oferta; `escenario27()` | `HTTP 409 ELEMENTO_NO_AUTORIZADO`, registrado en la auditoría |
| 28 | admin1, admin2, aprobador2, admin1 | admin1 y admin2 suben `28-padron_correccion_fuera_de_alcance.csv`; aprobador2 aprueba; admin1 marca listo | Rechazo `CAMBIO_FUERA_DE_ALCANCE`; el informe señala el cambio que sobra: `*****673 QUIMICO_FARMACEUTICO`, nota 11.5704 → 12.0000 |
| 29 | admin1, admin2, aprobador2, admin1 | Lo mismo con `29-padron_correccion_valida.csv` | «Listo para convocar»; huellas nuevas ligadas a la resolución; las anteriores siguen consultables; informe de cambios guardado; fila 2 `CORRECCION` en la página pública |
| 30 | admin1 | Ver «Usada en una reapertura»; `escenario30()` | `HTTP 409 RESOLUCION_YA_USADA` |
| 31 | admin1 | `escenario31()` | `HTTP 409 RESOLUCION_INMUTABLE` |

**Nota 4.** Datos de la resolución:

| Campo | Valor |
|-------|-------|
| Número | RD 100-2027-DIGEP |
| Fecha | 15/01/2027 |
| Tipo | Rectificación |
| Motivo | Rectificación de la nota de un postulante |
| Documento | `25-resolucion_rectificacion.pdf` |
| Cambio 1 | Elemento: Padrón. Clave: `97162849\|OBSTETRICIA`. Acción: Modificar |

**Nota 5.** El quickstart dice `SOLICITANTE_NO_PUEDE_CONFIRMAR`. Ese código es para un usuario que
tiene los dos roles. admin1 solo es Administrador, así que recibe `PERMISO_DENEGADO`, igual que en la
prueba automática.

### Integridad (32 a 35)

| # | Usuario | Qué hacer | Qué debe pasar |
|---|---------|-----------|----------------|
| 32 | auditor1 | Alterar la nota con el comando de la nota 6; luego pulsar «Verificar huellas» | Padrón: NO coincide; proceso «Integridad comprometida»; incidente abierto; avisos para aprobador1 y auditor1; fila `INCIDENTE` en la página pública |
| 33 | admin1 | `escenario33()` | `HTTP 409 INTEGRIDAD_COMPROMETIDA` |
| 34 | aprobador1 | Restaurar desde el incidente | Incidente «Restaurado»; el proceso vuelve a «Listo para convocar»; la evidencia de la alteración se conserva; una nueva verificación coincide |
| 35 | aprobador1 | Registrar la resolución `RD 200-2027-DIGEP` que cierra el incidente, con una descripción | Incidente «Resuelto»; fila `INCIDENTE_RESUELTO` en la página pública |

**Nota 6.** Altera a mano la nota de un postulante del padrón aprobado, como haría alguien con acceso
directo a la base:

```powershell
docker exec serums-dev-postgres-1 psql -U serums_owner -d serums -c "UPDATE postulante_habilitado SET nota = 20 WHERE numero_documento = '97162849' AND carga_id = (SELECT carga_a_id FROM padron_version WHERE estado = 'APROBADO' AND proceso_id = (SELECT id FROM proceso WHERE anio = 2026 AND periodo = 'II'));"
```

Debe responder `UPDATE 1`.

### Carga por institución, auditoría y seguridad (36 a 40)

| # | Usuario | Qué hacer | Qué debe pasar |
|---|---------|-----------|----------------|
| 36 | admin1, luego inst-diresa-aya | admin1 crea el proceso 2027-I y, en su página, ejecuta `configurarEjemplo()` (nota 7). inst-diresa-aya sube `36-oferta_aya_con_essalud.csv` | Rechazo con `INSTITUCION_AJENA` en la fila 3 |
| 37 | inst-diresa-aya, inst-essalud, admin1 | Cada institución sube su archivo `37-…`; admin1 consolida | La oferta nacional suma las dos y lista las instituciones que faltan |
| 38 | auditor1 | Abrir la auditoría del proceso 2026-II | Están todas las acciones anteriores, incluidos los rechazos y las descargas; «cadena íntegra» verdadero |
| 39 | admin1 | En la página del proceso 2027-I, `escenario39()`; luego recargar | `HTTP 422`; en el registro, la carga `oferta-eicar.csv` «Rechazada» con `ARCHIVO_INFECTADO`, sin enlace de descarga |
| 40 | admin1 | Dejar la web sin usar 15 minutos (o usar el atajo de la nota 8) y luego intentar cualquier acción | Mensaje de sesión cerrada por inactividad; hay que iniciar sesión de nuevo |

**Nota 7.** `configurarEjemplo()` guarda en el proceso abierto la misma configuración de la sección
3, para no teclearla otra vez en los procesos secundarios. No la use en 2026-II: allí la configuración
a mano es parte de SC-001.

**Nota 8.** Atajo para no esperar 15 minutos: marca todas las sesiones abiertas como inactivas.

```powershell
docker exec serums-dev-postgres-1 psql -U serums_owner -d serums -c "UPDATE sesion SET ultimo_uso = now() - interval '16 minutes';"
```

El escenario 39 arma la cadena de prueba EICAR en la memoria del navegador, así que no hace falta
crear un archivo que el antivirus de Windows bloquearía. EICAR es una cadena estándar e inofensiva
que todos los antivirus reconocen como prueba.

## 6. SC-001: preparar un proceso en menos de 30 minutos

- **Quién**: una persona que conozca la web, idealmente no quien la programó.
- **Qué se mide**: desde «Crear proceso» en el escenario 1 hasta «Listo para convocar» en el
  escenario 20, siguiendo la tabla. Se incluyen los rechazos esperados y los cambios de usuario. No se
  cuenta el tiempo de la consola (escenarios 6, 14, 18 y 19), que solo confirma lo que ya se vio en
  la pantalla. Detenga el cronómetro mientras la usa.
- **Meta**: menos de 30 minutos.

## 7. SC-009: corregir un archivo usando solo el reporte

- **Quiénes**: al menos 3 personas sin formación técnica que no hayan visto el sistema.
- **Preparación**: para cada participante, admin1 crea su proceso (2028-I, 2028-II y 2029-I) y
  ejecuta `configurarEjemplo()` en él. Haga esto antes de que llegue el participante.
- **Prueba**, para cada participante:
  1. Inicie sesión como admin1 y abra el proceso del participante. Suba su archivo
     `sc-009/participante-N-proceso-….xlsx`: la carga queda «Con errores», con 10 errores.
  2. **Inicie el cronómetro.** Entregue al participante el archivo en Excel y el reporte de errores
     de la web (la tabla o el CSV descargado). No le dé ninguna otra ayuda.
  3. El participante corrige el archivo en Excel, lo guarda y lo sube él mismo en la web.
  4. **Detenga el cronómetro** cuando la carga quede «Aceptada» (versión «Esperando segunda carga»).
     Si queda con errores, el participante sigue corrigiendo sin ayuda.
- **Meta**: cada participante termina en menos de 15 minutos.
- `sc-009/clave-errores-sembrados.csv` tiene los 10 errores, para que quien mide los conozca. No se
  le muestra al participante. Los errores son: profesión no admitida, nota fuera de rango, dos
  documentos inválidos, dos campos vacíos, un documento duplicado (filas 12206 y 22026), un proceso
  distinto y un valor que no es SÍ o NO.

## 8. Al terminar

- Anote los resultados en [`evidencia/quickstart.md`](evidencia/quickstart.md).
- Detenga la API (`Ctrl+C`) y **borre el token** de GitHub en *Fine-grained tokens*.
- Si quiere, apague los servicios:

```powershell
docker compose -f deploy/docker-compose.dev.yml --env-file deploy/.env stop
```
