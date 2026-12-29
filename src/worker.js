export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    // Serve real assets (app*.js, style*.css, data/*.json, images) as-is.
    // Only extensionless page routes fall back to the SPA shell, so deep
    // links and hash routes work without breaking script/style loading.
    const direct = await env.ASSETS.fetch(request);
    if (direct.status !== 404) return direct;
    if (/\.[a-z0-9]+$/i.test(url.pathname)) return direct; // missing file: honest 404
    return env.ASSETS.fetch(new Request(url.origin + "/index.html", request));
  }
};
