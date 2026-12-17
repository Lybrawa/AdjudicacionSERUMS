# Contrato: tema de inicio de sesión de Keycloak

Ubicación: `deploy/keycloak/temas/sigap/login/`. Se monta en el contenedor en
`/opt/keycloak/themes/sigap` y el reino lo usa con `"loginTheme": "sigap"` (R-09).

## Archivos

| Archivo | Contenido |
|---|---|
| `theme.properties` | `parent=base`, `locales=es`, `styles=css/tokens.css css/acceso.css`, `scripts=js/tema.js` |
| `template.ftl` | `<html lang="es" data-tema>`, video de fondo con velo, disposición en dos columnas (hero «Cada plaza, con reglas claras.» + panel de vidrio), logo SIGAP, botón sol/luna y botón de alto contraste con el revelado circular de la web (sin enlaces públicos en cabecera), y aviso de prototipo |
| `login.ftl` | Formulario de usuario y contraseña con el estilo de `Campo` y `Boton`, e interruptor accesible de mostrar/ocultar contraseña |
| `messages/messages_es.properties` | Textos en español con trato de «usted» |
| `resources/css/tokens.css` | Copia de `frontend/src/diseno/tokens.css` (la escribe `copiar-tokens.mjs`, no se edita a mano) |
| `resources/css/acceso.css` | Maquetación del acceso, solo con tokens |
| `resources/js/tema.js` | Igual que `tema-previo.js`: lee `serums.tema` o la preferencia del dispositivo |
| `resources/medios/` | `acceso-dia.mp4`, `acceso-noche.mp4` y sus pósteres WebP |

## Mensajes obligatorios

| Clave de Keycloak | Texto |
|---|---|
| `loginAccountTitle` | Iniciar sesión |
| `invalidUserMessage` | El usuario o la contraseña no son correctos. Revíselos e intente de nuevo. |
| `accountTemporarilyDisabledMessage` | Su cuenta está bloqueada por unos minutos por varios intentos fallidos. Espere e intente de nuevo. |
| `expiredActionMessage` | La página venció. Vuelva a iniciar sesión. |

Si el servicio de identidad no responde, Keycloak no puede mostrar su tema: la web (`Entrada`)
muestra «El servicio de inicio de sesión no está disponible. Intente de nuevo en unos minutos.»
(US7-5).

`invalidUserMessage` también se usa para la contraseña incorrecta: no revela si el usuario existe
(US7-2).

## Reglas

- Todo valor que viene de Keycloak se escapa (`?html` o `kcSanitize`).
- No hay recursos de otros dominios.
- El tema cumple las mismas verificaciones de estilo, sin amarillo y axe en los tres temas.
- Si el tema falla al cargar, Keycloak usa `base` y el inicio de sesión sigue funcionando.
