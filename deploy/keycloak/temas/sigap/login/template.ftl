<#--
  Armazón del acceso SIGAP (T082, FR-025, FR-026): video de fondo, panel de vidrio, logo propio,
  botones de tema como la web y aviso de prototipo. Todo valor de Keycloak se escapa (el formato
  HTML de FreeMarker escapa ${...}; los mensajes pasan por kcSanitize).
  Acepta cualquier otro argumento (otros...) para que las páginas de «base» también lo usen.
-->
<#macro registrationLayout bodyClass="" displayInfo=false displayMessage=true displayRequiredFields=false otros...>
<!DOCTYPE html>
<html lang="es" data-tema="claro" data-densidad="comoda">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="robots" content="noindex, nofollow">
  <meta name="color-scheme" content="light dark">
  <title>${msg("loginTitle")}</title>
  <#-- tema.js va primero y sin defer: pone el tema antes de pintar, sin destello (R-05). -->
  <#if properties.scripts?has_content>
    <#list properties.scripts?split(' ') as script>
  <script src="${url.resourcesPath}/${script}"></script>
    </#list>
  </#if>
  <#if properties.styles?has_content>
    <#list properties.styles?split(' ') as style>
  <link href="${url.resourcesPath}/${style}" rel="stylesheet">
    </#list>
  </#if>
  <#if scripts??>
    <#list scripts as script>
  <script src="${script}"></script>
    </#list>
  </#if>
  <script type="module">
    import { startSessionPolling } from "${url.resourcesPath}/js/authChecker.js";
    startSessionPolling("${url.ssoLoginInOtherTabsUrl?no_esc}");
  </script>
</head>
<body class="acceso ${bodyClass}">
  <a class="saltar" href="#contenido">${msg("saltarContenido")}</a>

  <div class="fondo" aria-hidden="true">
    <video class="video" muted loop playsinline preload="auto" tabindex="-1"
           data-dia="${url.resourcesPath}/medios/acceso-dia.mp4"
           data-noche="${url.resourcesPath}/medios/acceso-noche.mp4"
           data-poster-dia="${url.resourcesPath}/medios/acceso-dia-1920.webp"
           data-poster-noche="${url.resourcesPath}/medios/acceso-noche-1920.webp"
           data-poster-dia-960="${url.resourcesPath}/medios/acceso-dia-960.webp"
           data-poster-noche-960="${url.resourcesPath}/medios/acceso-noche-960.webp"></video>
  </div>

  <header class="cabecera">
    <span class="logo">
      <svg viewBox="0 0 32 32" aria-hidden="true" class="simbolo">
        <rect width="32" height="32" rx="9" fill="currentColor" opacity=".14"/>
        <path d="M5 23 12.5 12l4 5.5 3-4L27 23z" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"/>
        <circle cx="22" cy="8.5" r="2.4" fill="currentColor"/>
      </svg>
      <b class="sigla">SIGAP</b>
      <span class="solo-lector"> — Sistema Integrado de Gestión y Adjudicación de Plazas</span>
    </span>
    <div class="botones">
      <button type="button" class="boton-icono" data-accion="pausa" aria-pressed="false"
              aria-label="${msg("fondoPausar")}" title="${msg("fondoPausar")}"
              data-texto-pausar="${msg("fondoPausar")}" data-texto-reproducir="${msg("fondoReproducir")}">
        <svg viewBox="0 0 24 24" aria-hidden="true" class="icono-pausa"><path d="M7 5h3v14H7zM14 5h3v14h-3z"/></svg>
        <svg viewBox="0 0 24 24" aria-hidden="true" class="icono-reproducir"><path d="M8 5v14l11-7z"/></svg>
      </button>
      <button type="button" class="boton-icono dia-noche" data-accion="dia-noche"
              aria-label="${msg("temaOscuro")}" title="${msg("temaOscuro")}"
              data-texto-oscuro="${msg("temaOscuro")}" data-texto-claro="${msg("temaClaro")}">
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 3a7.5 7.5 0 0 0 8.4 11.6A9 9 0 1 1 12 3z"/></svg>
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>
      </button>
      <button type="button" class="boton-icono" data-accion="alto" aria-pressed="false"
              aria-label="${msg("altoActivar")}" title="${msg("altoActivar")}"
              data-texto-activar="${msg("altoActivar")}" data-texto-quitar="${msg("altoQuitar")}">
        <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 3v18a9 9 0 0 0 0-18z" class="relleno"/></svg>
      </button>
    </div>
  </header>

  <main id="contenido" class="zona">
    <section class="hero" aria-label="SIGAP">
      <p class="estado-hero"><span class="punto" aria-hidden="true"></span>${msg("heroEstado")}</p>
      <p class="hero-titulo">${msg("heroTituloLinea1")}<br><span class="hero-tinte">${msg("heroTituloLinea2")}</span></p>
    </section>

    <div class="col-acceso">
      <section class="panel" aria-labelledby="titulo-acceso">
        <div class="cab-panel"><span>${msg("accesoSeccion")}</span></div>
        <h1 id="titulo-acceso"><#nested "header"></h1>

      <#if displayMessage && message?has_content && (message.type != 'warning' || !isAppInitiatedAction??)>
        <div class="aviso" data-tono="<#if message.type = 'error'>error<#elseif message.type = 'success'>exito<#else>info</#if>" role="<#if message.type = 'error'>alert<#else>status</#if>">
          <#if message.type = 'error'>
          <#-- Ilustración propia de línea: la cordillera del logo con un cruce. -->
          <svg class="ilustracion" viewBox="0 0 48 32" aria-hidden="true">
            <path d="M3 28 15 12l6 8 5-6 9 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"/>
            <circle cx="38" cy="9" r="7" fill="none" stroke="currentColor" stroke-width="2"/>
            <path d="m35 6 6 6m0-6-6 6" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
          </svg>
          </#if>
          <span>${kcSanitize(message.summary)?no_esc}</span>
        </div>
      </#if>

      <#nested "form">

      <#if auth?has_content && auth.showTryAnotherWayLink()>
        <form id="kc-select-try-another-way-form" action="${url.loginAction}" method="post">
          <input type="hidden" name="tryAnotherWay" value="on">
          <button type="submit" class="enlace">${msg("doTryAnotherWay")}</button>
        </form>
      </#if>

      <#nested "socialProviders">

      <#if displayInfo>
        <div class="info"><#nested "info"></div>
      </#if>
      </section>
    </div>
  </main>

  <p class="aviso-prototipo">
    <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M12 8h.01M11 12h1v4h1"/></svg>
    <span>${msg("avisoPrototipo")}</span>
  </p>
</body>
</html>
</#macro>
