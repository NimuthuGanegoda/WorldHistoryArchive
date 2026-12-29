function videosHTML(vids){
  if(!vids||!vids.length) return "";
  return `<h2 class="serif" style="font-size:28px;font-weight:500;margin:34px 0 14px">Watch &amp; listen</h2>
  <div class="grid2">${vids.map(v=>`
    <a class="vid" href="${esc(v.watchUrl||("https://www.youtube.com/results?search_query="+encodeURIComponent(v.title)))}" target="_blank" rel="noopener">
      <span class="thumb">${v.youtubeId?`<img src="https://img.youtube.com/vi/${esc(v.youtubeId)}/hqdefault.jpg" alt="" loading="lazy" onerror="this.remove()">`:"▶ Documentary"}</span>
      <span class="vb"><b>${esc(v.title)}</b><span>${esc([v.category,v.year,v.director].filter(Boolean).join(" · "))}</span>
      ${v.description?`<span style="display:block;font-family:var(--sans);font-size:13px;line-height:1.55;color:var(--muted);margin-top:7px;text-transform:none;letter-spacing:0">${esc(v.description)}</span>`:""}</span>
    </a>`).join("")}</div>`;
}
