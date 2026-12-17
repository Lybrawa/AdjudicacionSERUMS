/* global URL, Request, Response */
export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.hostname !== 'adjudicacionserums.site') {
      return new Response(null, { status: 404 });
    }
    if (url.protocol !== 'https:') {
      url.protocol = 'https:';
      return Response.redirect(url.href, 308);
    }
    const { pathname } = url;
    // Rutas dinámicas (API Go 3-VM + SSE + Keycloak OIDC): pasan directo al VPC Service de OCI.
    if (
      pathname.startsWith('/api/') ||
      pathname.startsWith('/realms/') ||
      pathname.startsWith('/resources/')
    ) {
      url.protocol = 'http:';
      const upstream = new Request(url, request);
      return env.OCI.fetch(upstream, { redirect: 'manual' });
    }
    // Todo el resto (SPA y estáticos) se sirve desde el CDN global de Cloudflare.
    return env.ASSETS.fetch(request);
  },
};
