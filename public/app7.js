function SiteDetail(id){
  const s=DB.siteById[id]; if(!s) return notFound("site");
  document.title=s.name+" — World History Archive";
  const facts=[["Type",s.type],["Period",s.period||s.constructed],["Built by",s.builtBy],["Kingdom",s.kingdom]];
  const body=[["History",s.history],["Construction",s.construction],["Architecture",s.architecture],["Significance",s.significance],
    ...(s.sections||[]).flatMap(sec=>[[sec.heading,(sec.content||[]).join("\n\n")]])];
  app.innerHTML=crumbs([["Home","#/"],["Monuments","#/sites"],[s.name,""]])+`
  <div class="wrap">
    <div class="detail-hero">
      <span class="chip gold">${esc(s.type)}</span> ${s.isWorldWonder?`<span class="chip gold">World wonder</span>` :""}
      <h1>${esc(s.name)}</h1>
      <p class="lede" style="max-width:720px;margin-top:18px">${esc(s.description||"")}</p>
      ${factbar(facts)}
      ${s.wonderHistoricalContext?`<div class="aside" style="position:static;margin-bottom:22px"><h4>Wonder chronicle · ${esc(s.wonderCategory||"")}</h4><p style="font-size:14px;line-height:1.7;color:var(--paper2);margin:0">${esc(s.wonderHistoricalContext)}</p></div>` :""}
      <div style="display:flex;gap:10px;flex-wrap:wrap">
        ${s.coordinates?`<a class="btn gold" href="#/map?site=${esc(s.id)}">Find on the atlas</a><a class="btn" href="https://www.google.com/maps/search/?api=1&query=${s.coordinates.lat},${s.coordinates.lng}" target="_blank" rel="noopener">Open in Google Maps ↗</a>` :""}
      </div>
    </div>
    <div class="layout">
      <div class="prose">
        ${body.filter(b=>b[1]&&String(b[1]).trim()).map(b=>`<h2>${esc(b[0])}</h2>${String(b[1]).split("\n\n").map(p=>`<p>${esc(p)}</p>`).join("")}`).join("")}
        ${videosHTML(s.filmography)}
      </div>
      <div style="display:grid;gap:16px">
        <div class="aside"><h4>Record details</h4><ul>
          ${[["Dimensions",s.dimensions],["Materials",s.materials],["Epigraphy",s.epigraphy],["Current status",s.currentStatus],["Wonder status",s.wonderStatus],["Coordinates",s.coordinates?`${s.coordinates.lat.toFixed(4)}°, ${s.coordinates.lng.toFixed(4)}°` :""]]
            .filter(x=>x[1]).map(x=>`<li><b style="color:var(--paper)">${esc(x[0])}:</b> ${esc(x[1])}</li>`).join("")}
        </ul></div>
        ${sourcesHTML(s.primarySources)}
        <div class="aside"><h4>Follow the thread</h4><ul>
          ${s.kingdomSlug?`<li><a href="#/kingdoms/${esc(s.kingdomSlug)}" style="color:var(--gold2)">${esc(s.kingdom)} →</a></li>` :""}
          ${s.countrySlug?`<li><a href="#/countries/${esc(s.countrySlug)}" style="color:var(--gold2)">${esc(s.country||"Civilization")} →</a></li>` :""}
          ${s.builtByKingId&&DB.kingBySlug[s.builtByKingId]?`<li><a href="#/kings/${esc(s.builtByKingId)}" style="color:var(--gold2)">Built under ${esc(DB.kingBySlug[s.builtByKingId].title)} →</a></li>` :""}
        </ul></div>
      </div>
    </div>
  </div>`;
}
/* ---------- TIMELINE ---------- */
function Timeline(){
  const entries=[
    ...DB.kings.filter(k=>k.startYear).map(k=>({year:k.startYear,kind:"Ruler",title:k.title,sub:k.reign+" · "+k.kingdom,href:"#/kings/"+k.slug})),
    ...DB.kingdoms.filter(k=>k.startYear).map(k=>({year:k.startYear,kind:"Dynasty",title:k.title,sub:k.reign+" · "+(k.country||""),href:"#/kingdoms/"+k.slug})),
  ].sort((a,b)=>a.year-b.year);
  const min=-3000,max=2026;
  app.innerHTML=listHead(entries.filter(e=>e.kind==="Ruler").length+" rulers · "+entries.filter(e=>e.kind==="Dynasty").length+" dynasties","Timeline","Drag the marker to a year — the record below shows what begins around that moment, from the pharaohs to the present day.")+`
  <div class="wrap" style="padding-top:10px;padding-bottom:20px">
    <div style="display:flex;align-items:baseline;gap:18px;flex-wrap:wrap">
      <span class="tl-now" id="tlNow"></span><span class="muted small">Showing entries beginning within ±150 years</span>
      <span style="margin-left:auto" class="count" id="tlCnt"></span>
    </div>
    <div class="tl-scale"><input type="range" id="tlRange" min="${min}" max="${max}" step="5" value="0" aria-label="Year"></div>
    <div class="tl-years"><span>3000 BCE</span><span>1000 BCE</span><span>1 CE</span><span>1000 CE</span><span>Today</span></div>
    <div class="filters">
      <button class="pill on" data-k="all">All</button><button class="pill" data-k="Ruler">Rulers</button><button class="pill" data-k="Dynasty">Dynasties</button>
    </div>
    <div id="tlList"></div>
  </div>`;
  const range=$("#tlRange"), now=$("#tlNow"), list=$("#tlList"), cnt=$("#tlCnt");
  let kind="all";
  $$(".pill").forEach(b=>b.onclick=()=>{kind=b.dataset.k;$$(".pill").forEach(x=>x.classList.toggle("on",x===b));render();});
  function render(){
    const y=+range.value;
    now.textContent=fmtYear(y);
    const arr=entries.filter(e=>Math.abs(e.year-y)<=150 && (kind==="all"||e.kind===kind));
    cnt.textContent=arr.length+" ENTRIES NEAR "+fmtYear(y).toUpperCase();
    list.innerHTML=arr.length?arr.map((e,i)=>`
      <a class="rowline" href="${e.href}">
        <span class="num" style="color:var(--gold2)">${fmtYear(e.year)}</span>
        <span><h3>${esc(e.title)}</h3><span class="muted" style="font-family:var(--mono);font-size:10px;letter-spacing:.08em;text-transform:uppercase">${esc(e.sub)}</span></span>
        <span class="side"><b>${esc(e.kind)}</b></span>
      </a>`).join("")
      :`<div class="empty">No entries begin near ${fmtYear(y)}. Drag further along the line.</div>`;
  }
  range.addEventListener("input",render); render();
}
/* ---------- MAP ---------- */
