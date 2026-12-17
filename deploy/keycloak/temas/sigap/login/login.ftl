<#--
  Formulario de usuario y contraseña con el aspecto de Campo y Boton de la web (T082). El error
  de credenciales sale una sola vez, arriba, y los dos campos quedan marcados (US7-2). Se puede
  pegar la contraseña y usar el gestor de contraseñas (WCAG 3.3.8).
-->
<#import "template.ftl" as layout>
<#assign hayError = messagesPerField.existsError('username','password')>
<@layout.registrationLayout displayMessage=!hayError; section>
  <#if section = "header">
    ${msg("loginAccountTitle")}
  <#elseif section = "form">
    <#if hayError>
      <div class="aviso" data-tono="error" role="alert" id="error-acceso">
        <svg class="ilustracion" viewBox="0 0 48 32" aria-hidden="true">
          <path d="M3 28 15 12l6 8 5-6 9 14" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"/>
          <circle cx="38" cy="9" r="7" fill="none" stroke="currentColor" stroke-width="2"/>
          <path d="m35 6 6 6m0-6-6 6" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
        </svg>
        <span>${kcSanitize(messagesPerField.getFirstError('username','password'))?no_esc}</span>
      </div>
    </#if>
    <p class="intro">${msg("loginIntro")}</p>
    <#if realm.password>
      <form id="kc-form-login" class="formulario" action="${url.loginAction}" method="post" novalidate>
        <#if !usernameHidden??>
          <div class="campo">
            <label for="username" class="etiqueta">${msg("username")}</label>
            <input id="username" class="control" name="username" value="${(login.username!'')}" type="text"
                   autocomplete="username" autocapitalize="none" spellcheck="false" autofocus required
                   <#if hayError>aria-invalid="true" aria-describedby="error-acceso"</#if>>
          </div>
        </#if>
        <div class="campo">
          <label for="password" class="etiqueta">${msg("password")}</label>
          <div class="con-boton">
            <input id="password" class="control control-clave" name="password" type="password" autocomplete="current-password" required
                   <#if hayError>aria-invalid="true" aria-describedby="error-acceso"</#if>>
            <button type="button" class="ver-clave" data-accion="ver-clave" aria-pressed="false"
                    aria-label="${msg("mostrarClave")}" title="${msg("mostrarClave")}"
                    data-texto-mostrar="${msg("mostrarClave")}" data-texto-ocultar="${msg("ocultarClave")}">
              <svg viewBox="0 0 24 24" aria-hidden="true" class="icono-ojo"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z"/><circle cx="12" cy="12" r="3"/></svg>
              <svg viewBox="0 0 24 24" aria-hidden="true" class="icono-ojo-no"><path d="M3 3l18 18M10.6 10.6a2 2 0 0 0 2.8 2.8M9.9 5.1A10.4 10.4 0 0 1 12 5c6.5 0 10 7 10 7a18.5 18.5 0 0 1-4.2 5.2M6.6 6.6C4 8.3 2 12 2 12s3.5 7 10 7a9.9 9.9 0 0 0 3.4-.6"/></svg>
            </button>
          </div>
        </div>
        <#if (realm.rememberMe && !usernameHidden??) || realm.resetPasswordAllowed>
          <div class="opciones">
            <#if realm.rememberMe && !usernameHidden??>
              <label class="casilla">
                <input id="rememberMe" name="rememberMe" type="checkbox" <#if login.rememberMe??>checked</#if>>
                ${msg("rememberMe")}
              </label>
            </#if>
            <#if realm.resetPasswordAllowed>
              <a class="enlace" href="${url.loginResetCredentialsUrl}">${msg("doForgotPassword")}</a>
            </#if>
          </div>
        </#if>
        <input type="hidden" id="id-hidden-input" name="credentialId" <#if auth.selectedCredential?has_content>value="${auth.selectedCredential}"</#if>>
        <button class="boton" name="login" id="kc-login" type="submit">${msg("doLogIn")}</button>
      </form>
    </#if>
  </#if>
</@layout.registrationLayout>
