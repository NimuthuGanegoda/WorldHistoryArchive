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
function initGlobe(){
  const cv=$("#globe"); if(!cv) return;
  const ctx=cv.getContext("2d");
  const tip=$("#globeTip");
  let W,H,DPR,rot=0.6,rotX=0.32,drag=false,lx=0,ly=0,raf=null,hover=null;
  const pts=[];
  DB.sites.forEach(s=>{ if(s.coordinates) pts.push({lat:s.coordinates.lat,lng:s.coordinates.lng,label:s.name,sub:s.type||s.period||"",href:"#/sites/"+s.id,big:false}); });
  DB.countries.forEach(c=>{ if(c.center&&c.center.length===2) pts.push({lat:c.center[0],lng:c.center[1],label:c.name,sub:"Civilization",href:"#/countries/"+c.slug,big:true}); });
  function size(){
    DPR=Math.min(devicePixelRatio||1,2);
    const r=cv.getBoundingClientRect(); W=r.width; H=r.height;
    cv.width=W*DPR; cv.height=H*DPR; ctx.setTransform(DPR,0,0,DPR,0,0);
  }
  size(); addEventListener("resize",size);
  const toXYZ=(lat,lng)=>{const la=lat*Math.PI/180,lo=lng*Math.PI/180;return [Math.cos(la)*Math.sin(lo),Math.sin(la),Math.cos(la)*Math.cos(lo)]};
  function project(p){
    let [x,y,z]=p;
    // rotate around Y then X
    let x1=x*Math.cos(rot)-z*Math.sin(rot), z1=x*Math.sin(rot)+z*Math.cos(rot);
    let y1=y*Math.cos(rotX)-z1*Math.sin(rotX), z2=y*Math.sin(rotX)+z1*Math.cos(rotX);
    const R=Math.min(W,H)*0.42, cx=W/2, cy=H/2;
    return {sx:cx+x1*R, sy:cy-y1*R, z:z2, x:x1,y:y1};
  }
  function draw(){
    ctx.clearRect(0,0,W,H);
    const R=Math.min(W,H)*0.42, cx=W/2, cy=H/2;
    // sphere
    const g=ctx.createRadialGradient(cx-R*0.35,cy-R*0.4,R*0.1,cx,cy,R*1.15);
    g.addColorStop(0,"#2b3d4d"); g.addColorStop(.55,"#16222d"); g.addColorStop(1,"#0a1118");
    ctx.beginPath(); ctx.arc(cx,cy,R,0,7); ctx.fillStyle=g; ctx.fill();
    ctx.strokeStyle="rgba(201,163,92,.35)"; ctx.lineWidth=1; ctx.stroke();
    // graticule
    ctx.lineWidth=.6;
    for(let lat=-60;lat<=60;lat+=30){
      ctx.beginPath(); let started=false;
      for(let lng=-180;lng<=180;lng+=4){ const p=project(toXYZ(lat,lng)); if(p.z>0.02){ if(!started){ctx.moveTo(p.sx,p.sy);started=true}else ctx.lineTo(p.sx,p.sy);} else started=false; }
      ctx.strokeStyle="rgba(150,180,200,.14)"; ctx.stroke();
    }
    for(let lng=-180;lng<180;lng+=30){
      ctx.beginPath(); let started=false;
      for(let lat=-85;lat<=85;lat+=4){ const p=project(toXYZ(lat,lng)); if(p.z>0.02){ if(!started){ctx.moveTo(p.sx,p.sy);started=true}else ctx.lineTo(p.sx,p.sy);} else started=false; }
      ctx.strokeStyle="rgba(150,180,200,.11)"; ctx.stroke();
    }
    // points back-to-front
    const proj=pts.map(p=>({...p,...project(toXYZ(p.lat,p.lng))})).filter(p=>p.z>0.03).sort((a,b)=>a.z-b.z);
    window.__globeProj=proj;
    for(const p of proj){
      const r=p.big?5:2.6+p.z*1.6;
      ctx.beginPath();
