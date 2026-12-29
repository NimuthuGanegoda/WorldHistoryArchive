  const c=DB.countryBySlug[slug]; if(!c) return notFound("civilization");
  const kds=kingdomsOfCountry(slug), ks=kingsOfCountry(slug), ss=sitesOfCountry(slug);
  document.title=c.name+" — World History Archive";
  app.innerHTML=crumbs([["Home","#/"],["Civilizations","#/countries"],[c.name,""]])+`
  <div class="wrap">
    <div class="detail-hero">
      <span class="chip gold">${esc(c.code||"")} · Civilization</span>
      <h1>${esc(c.name)}</h1>
      <p class="lede" style="max-width:720px;margin-top:18px">${esc(c.description||"")}</p>
      ${factbar([["Dynasties & eras",kds.length],["Rulers",ks.length],["Monuments",ss.length],["Chronicle span",kds.length?`${fmtYear(Math.min(...kds.map(k=>k.startYear||0).filter(Boolean))||"—")}`:"—"]])}
      <p><a class="btn" href="#/map?country=${esc(slug)}">See it on the atlas</a></p>
    </div>
  </div>
  ${relCards("Dynasties & eras", kds.slice(0,6).map(k=>`<a class="card bigcard" href="#/kingdoms/${k.slug}"><span class="chip gold">${esc(k.country||"")}</span><h3>${esc(k.title)}</h3><p>${esc(k.description||"")}</p><div class="foot">${esc(k.reign)} · ${kingsOfKingdom(k.slug).length} rulers</div></a>`))}
  ${relCards("Rulers", ks.slice(0,6).map(k=>`<a class="card bigcard" href="#/kings/${k.slug}"><span class="chip gold">${esc(k.kingdom)}</span><h3>${esc(k.title)}</h3><p>${esc(k.biography||"")}</p><div class="foot">${esc(k.reign)}</div></a>`))}
  ${relCards("Monuments", ss.slice(0,6).map(s=>`<a class="card bigcard" href="#/sites/${s.id}"><span class="chip gold">${esc(s.type)}</span><h3 style="font-size:22px">${esc(s.name)}</h3><p>${esc(s.description||"")}</p><div class="foot">${esc(s.period||"")}</div></a>`))}`;
}
function KingDetail(slug){
  const k=DB.kingBySlug[slug]; if(!k) return notFound("ruler");
  document.title=k.title+" — World History Archive";
  const sections=(k.sections||[]).filter(s=>(s.content||[]).some(x=>String(x).trim()));
  app.innerHTML=crumbs([["Home","#/"],["Rulers","#/kings"],[k.title,""]])+`
  <div class="wrap">
    <div class="detail-hero">
      <span class="chip gold">${esc(k.kingdom)}</span> <span class="chip">${esc(k.country||"")}</span>
      <h1>${esc(k.title)}</h1>
      <p class="lede" style="max-width:720px;margin-top:18px">${esc(k.biography||"")}</p>
      ${factbar([["Reign",k.reign],["Dynasty",k.kingdom],["Civilization",k.country],["Era begins",fmtYear(k.startYear)]])}
    </div>
    <div class="layout">
      <div class="prose">
        ${sections.length?sections.map(s=>`<h2>${esc(s.heading)}</h2>${(s.content||[]).filter(Boolean).map(p=>`<p>${esc(p)}</p>`).join("")}`).join(""):`<p>${esc(k.biography||"")}</p>`}
        ${k.internationalConnections?`<h2>Connections beyond the realm</h2><p>${esc(k.internationalConnections)}</p>`:""}
        ${videosHTML(k.filmography)}
      </div>
      <div style="display:grid;gap:16px">
        ${sourcesHTML(k.primarySources)}
        <div class="aside"><h4>Follow the thread</h4><ul>
          ${k.kingdomSlug?`<li><a href="#/kingdoms/${esc(k.kingdomSlug)}" style="color:var(--gold2)">The ${esc(k.kingdom)} dynasty →</a></li>`:""}
          ${k.countrySlug?`<li><a href="#/countries/${esc(k.countrySlug)}" style="color:var(--gold2)">Civilization: ${esc(k.country)} →</a></li>`:""}
          ${k.countrySlug?sitesOfCountry(k.countrySlug).slice(0,3).map(s=>`<li><a href="#/sites/${esc(s.id)}">${esc(s.name)}</a></li>`).join(""):""}
        </ul></div>
      </div>
    </div>
  </div>
  ${relCards("More rulers of "+k.kingdom, kingsOfKingdom(k.kingdomSlug).filter(x=>x.slug!==slug).slice(0,3).map(x=>`<a class="card bigcard" href="#/kings/${x.slug}"><span class="chip gold">${esc(x.reign)}</span><h3>${esc(x.title)}</h3><p>${esc(x.biography||"")}</p><div class="foot">Read biography →</div></a>`))}`;
}
function KingdomDetail(slug){
  const kd=DB.kingdomBySlug[slug]; if(!kd) return notFound("dynasty");
  document.title=kd.title+" — World History Archive";
  const rulers=kingsOfKingdom(slug), sites=sitesOfKingdom(slug);
  const sections=(kd.sections||[]).filter(s=>(s.content||[]).some(x=>String(x).trim()));
  app.innerHTML=crumbs([["Home","#/"],["Dynasties","#/kingdoms"],[kd.title,""]])+`
  <div class="wrap">
    <div class="detail-hero">
      <span class="chip gold">${esc(kd.country||"")}</span> <span class="chip">${esc(kd.reign||"")}</span>
      <h1>${esc(kd.title)}</h1>
      <p class="lede" style="max-width:720px;margin-top:18px">${esc(kd.description||kd.biography||"")}</p>
      ${factbar([["Period",kd.reign],["Capital",kd.capital],["Rulers documented",rulers.length],["Monuments",sites.length]])}
    </div>
    <div class="layout">
      <div class="prose">
        ${kd.biography&&kd.biography!==kd.description?`<p>${esc(kd.biography)}</p>`:""}
        ${sections.map(s=>`<h2>${esc(s.heading)}</h2>${(s.content||[]).filter(Boolean).map(p=>`<p>${esc(p)}</p>`).join("")}`).join("")}
        ${videosHTML(kd.filmography)}
      </div>
      <div style="display:grid;gap:16px">
        ${sourcesHTML(kd.primarySources)}
        <div class="aside"><h4>Follow the thread</h4><ul>
          ${kd.countrySlug?`<li><a href="#/countries/${esc(kd.countrySlug)}" style="color:var(--gold2)">Civilization: ${esc(kd.country)} →</a></li>`:""}
          <li><a href="#/kings?kingdom=${esc(slug)}" style="color:var(--gold2)">All rulers of this dynasty →</a></li>
        </ul></div>
      </div>
    </div>
  </div>
  ${relCards("Rulers of "+kd.title, rulers.slice(0,6).map(k=>`<a class="card bigcard" href="#/kings/${k.slug}"><span class="chip gold">${esc(k.reign)}</span><h3>${esc(k.title)}</h3><p>${esc(k.biography||"")}</p><div class="foot">Read biography →</div></a>`))}
  ${relCards("Monuments of this era", sites.slice(0,6).map(s=>`<a class="card bigcard" href="#/sites/${s.id}"><span class="chip gold">${esc(s.type)}</span><h3 style="font-size:22px">${esc(s.name)}</h3><p>${esc(s.description||"")}</p><div class="foot">${esc(s.period||"")}</div></a>`))}`;
}
function SiteDetail(id){
  const s=DB.siteById[id]; if(!s) return notFound("site");
  document.title=s.name+" — World History Archive";
  const facts=[["Type",s.type],["Period",s.period||s.constructed],["Built by",s.builtBy],["Kingdom",s.kingdom]];
  const body=[["History",s.history],["Construction",s.construction],["Architecture",s.architecture],["Significance",s.significance],
    ...(s.sections||[]).flatMap(sec=>[[sec.heading,(sec.content||[]).join("\n\n")]])];
  app.innerHTML=crumbs([["Home","#/"],["Monuments","#/sites"],[s.name,""]]) + `
  <div class="wrap">
