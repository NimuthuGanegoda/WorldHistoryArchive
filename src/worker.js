export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    // SPA: unknown paths fall back to index.html
    let res = await env.ASSETS.fetch(new Request(url.origin + "/index.html", request));
    if (url.pathname !== "/" && !url.pathname.startsWith("/data/") && !url.pathname.endsWith(".css") && !url.pathname.endsWith(".js")) {
      // try the asset first; if missing, serve the app shell
      const direct = await env.ASSETS.fetch(request);
      return direct.status === 404 ? res : direct;
    }
    return res;
  }
};
