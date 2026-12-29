function Home(){
  const featured=dailyKings(6);
  const wonders=DB.sites.filter(s=>s.isWorldWonder).slice(0,4);
  app.innerHTML=`
  <div class="wrap hero">
    <div>
      <p class="kicker" style="margin:0">Open historical archive · ${DB.countries.length} civilizations</p>
      <h1 class="display" style="margin-top:18px">Three thousand years, <span style="color:var(--gold2);font-style:italic">one index.</span></h1>
      <p class="lede">Civilizations, dynasties, rulers and the monuments they left behind — cross-linked, so following any thread leads somewhere worth going. Spin the globe, open the atlas, or search the whole record.</p>
      <div class="hero-cta">
        <a class="btn gold" href="#/map">Open the atlas</a>
        <a class="btn" href="#/countries">Browse civilizations</a>
        <button class="btn" type="button" onclick="openPalette()">Search the index <kbd>Ctrl K</kbd></button>
      </div>
      <div class="stats">
        <div class="stat"><b>${DB.countries.length}</b><span>Civilizations</span></div>
        <div class="stat"><b>${DB.kingdoms.length}</b><span>Dynasties</span></div>
        <div class="stat"><b>${DB.kings.length}</b><span>Rulers</span></div>
        <div class="stat"><b>${DB.sites.length}</b><span>Monuments</span></div>
      </div>
    </div>
    <div class="globe-box">
      <canvas id="globe" aria-label="Interactive globe of archive sites"></canvas>
      <span class="globe-tag">● LIVE GLOBE · ${DB.sites.length} MONUMENTS</span>
      <span class="globe-hint">DRAG TO SPIN · CLICK A MARKER TO VISIT</span>
      <div id="globeTip"></div>
    </div>
  </div>

  <div class="wrap"><div class="rule"></div></div>
  <section class="wrap block">
    <div class="sec-head"><div><p class="kicker" style="margin:0">Start with a world</p><h2 class="sec" style="margin-top:10px">Civilizations</h2></div>
    <a class="btn" href="#/countries">All ${DB.countries.length} civilizations</a></div>
    <div class="grid4">${DB.countries.map(c=>`
      <a class="card ccard" href="#/countries/${c.slug}">
        <div style="display:flex;justify-content:space-between"><span class="chip gold">${esc(c.code||"")}</span><span class="muted small">${c.kingdomsCount||kingdomsOfCountry(c.slug).length} eras</span></div>
        <h3>${esc(c.name)}</h3><p>${esc(c.description||"")}</p>
        <div class="foot"><span>${c.kingsCount??kingsOfCountry(c.slug).length} RULERS · ${c.sitesCount??sitesOfCountry(c.slug).length} SITES</span><span style="color:var(--gold2)">↗</span></div>
      </a>`).join("")}</div>
  </section>

  <section class="wrap block">
    <div class="sec-head"><div><p class="kicker" style="margin:0">Featured today · ${new Date().toLocaleDateString(undefined,{weekday:"long",day:"numeric",month:"long"})}</p><h2 class="sec" style="margin-top:10px">Lives in the record</h2></div>
    <a class="btn" href="#/kings">Full ruler registry</a></div>
    <div class="grid3">${featured.map(k=>`
      <a class="card bigcard" href="#/kings/${k.slug}">
        <div style="display:flex;justify-content:space-between;gap:8px;flex-wrap:wrap"><span class="chip gold">${esc(k.kingdom)}</span><span class="muted small">${esc(k.reign)}</span></div>
        <h3>${esc(k.title)}</h3><p>${esc(k.biography||"")}</p>
        <div class="foot">Read biography →</div></a>`).join("")}</div>
  </section>

  <section class="wrap block">
    <div class="sec-head"><div><p class="kicker" style="margin:0">World wonders</p><h2 class="sec" style="margin-top:10px">Monuments the world agrees on</h2></div>
    <a class="btn" href="#/sites">All ${DB.sites.length} monuments</a></div>
    <div class="grid4">${wonders.map(s=>`
      <a class="card bigcard" href="#/sites/${s.id}">
        <div style="display:flex;justify-content:space-between"><span class="chip gold">Wonder</span><span class="muted small">${esc(s.period||"")}</span></div>
        <h3 style="font-size:22px">${esc(s.name)}</h3><p>${esc(s.description||"")}</p>
        <div class="foot">Visit site →</div></a>`).join("")}</div>
  </section>

  <section class="wrap block" style="padding-bottom:30px">
    <div style="border:1px solid var(--line2);border-radius:20px;padding:38px;background:linear-gradient(135deg,#1a222a,#10151b);display:grid;grid-template-columns:1fr auto;gap:24px;align-items:center" class="cta-band">
      <div><p class="kicker" style="margin:0">The thread method</p>
      <p class="serif" style="font-size:clamp(24px,3vw,36px);line-height:1.25;margin:14px 0 0;max-width:640px">A ruler opens their dynasty. A dynasty opens its civilization. A civilization opens the places that still stand.</p></div>
      <a class="btn gold" href="#/timeline">Walk the timeline</a>
    </div>
  </section>`;
  initGlobe();
}
/* ---------- GLOBE ---------- */
