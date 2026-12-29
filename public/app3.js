      if(p.big){ ctx.fillStyle="rgba(201,163,92,.95)"; ctx.arc(p.sx,p.sy,r,0,7); ctx.fill(); ctx.beginPath(); ctx.arc(p.sx,p.sy,r+3.4,0,7); ctx.strokeStyle="rgba(201,163,92,.5)"; ctx.stroke(); }
      else{ ctx.fillStyle=hover===p?"#ffe1a0":"rgba(227,192,126,.85)"; ctx.arc(p.sx,p.sy,hover===p?4.4:r,0,7); ctx.fill(); }
    }
    if(!drag && !hover) rot+=0.0016;
    raf=requestAnimationFrame(draw);
  }
  draw();
  function pick(e){
    const r=cv.getBoundingClientRect(), mx=e.clientX-r.left, my=e.clientY-r.top;
    const proj=window.__globeProj||[];
    let best=null,bd=1e9;
    for(const p of proj){ const d=Math.hypot(p.sx-mx,p.sy-my); if(d<bd){bd=d;best=p;} }
    return bd<16?best:null;
  }
  cv.addEventListener("pointerdown",e=>{drag=true;lx=e.clientX;ly=e.clientY;cv.setPointerCapture(e.pointerId);tip.style.display="none"});
  cv.addEventListener("pointermove",e=>{
    if(drag){ rot+=(e.clientX-lx)*0.006; rotX=Math.max(-1.1,Math.min(1.1,rotX+(e.clientY-ly)*0.004)); lx=e.clientX; ly=e.clientY; }
    else{
      hover=pick(e);
      if(hover){
        const r=cv.getBoundingClientRect();
        tip.innerHTML=`<b>${esc(hover.label)}</b><span style="font-family:var(--mono);font-size:10px;color:#8d2b20">${esc(hover.sub)}</span>`;
        tip.style.display="block"; tip.style.left=Math.min(r.width-180,Math.max(8,e.clientX-r.left+12))+"px"; tip.style.top=Math.max(8,e.clientY-r.top-64)+"px";
        cv.style.cursor="pointer";
      } else { tip.style.display="none"; cv.style.cursor="grab"; }
    }
  });
  cv.addEventListener("pointerup",e=>{ const wasDrag=drag; drag=false; if(hover && Math.abs(e.clientX-lx)<4) location.hash=hover.href; hover=null; });
  cv.addEventListener("pointerleave",()=>{tip.style.display="none";hover=null});
  timers.push({rhs:0}); // placeholder
  const orig=clearTimers;
  // stop loop on navigation: store raf cancel via timer list hack
  const stop=()=>cancelAnimationFrame(raf);
  timers.push(setInterval(()=>{ if(!document.body.contains(cv)){stop();} },800));
}
/* ---------- LIST PAGES ---------- */
function listHead(kicker,title,sub){
  return `<div class="wrap" style="padding-top:44px">
    <p class="kicker" style="margin:0">${kicker}</p>
    <h1 class="serif" style="font-size:clamp(38px,5vw,62px);font-weight:500;margin:12px 0 0;letter-spacing:-.03em">${title}</h1>
    ${sub?`<p class="lede" style="max-width:680px;margin-top:14px">${sub}</p>`:""}</div>`;
}
function Countries(){
  app.innerHTML=listHead("20 civilizations","World civilizations","The primary spheres of the archive. Open one to see its dynasties, rulers and surviving monuments.")+`
  <div class="wrap" style="padding-top:26px;padding-bottom:20px">
    <div class="filters"><input type="search" id="q" placeholder="Search civilizations…" aria-label="Search civilizations"><span class="count" id="cnt"></span></div>
    <div class="grid4" id="grid"></div>
  </div>`;
  const input=$("#q"), grid=$("#grid"), cnt=$("#cnt");
  function render(){
    const q=input.value.trim().toLowerCase();
    const list=DB.countries.filter(c=>!q||(c.name+" "+(c.description||"")+" "+(c.code||"")).toLowerCase().includes(q));
    cnt.textContent=list.length+" SHOWN";
    grid.innerHTML=list.length?list.map(c=>`
      <a class="card ccard" href="#/countries/${c.slug}">
        <div style="display:flex;justify-content:space-between"><span class="chip gold">${esc(c.code||"")}</span><span class="muted small">${kingdomsOfCountry(c.slug).length} eras</span></div>
        <h3>${esc(c.name)}</h3><p>${esc(c.description||"")}</p>
        <div class="foot"><span>${kingsOfCountry(c.slug).length} RULERS · ${sitesOfCountry(c.slug).length} SITES</span><span style="color:var(--gold2)">↗</span></div></a>`).join("")
      :`<div class="empty" style="grid-column:1/-1">No civilizations match “${esc(input.value)}”. <button class="btn" style="margin-left:10px" onclick="document.getElementById('q').value='';document.getElementById('q').dispatchEvent(new Event('input'))">Clear search</button></div>`;
  }
  input.addEventListener("input",render); render();
}
function countryOptions(sel){ return `<option value="">All civilizations</option>`+DB.countries.map(c=>`<option value="${esc(c.slug)}" ${c.slug===sel?"selected":""}>${esc(c.name)}</option>`).join(""); }
function kingdomOptions(sel){ return `<option value="">All dynasties</option>`+DB.kingdoms.map(k=>`<option value="${esc(k.slug)}" ${k.slug===sel?"selected":""}>${esc(k.title)}</option>`).join(""); }

function Kings(){
  const params=new URLSearchParams(location.hash.split("?")[1]||"");
  app.innerHTML=listHead(DB.kings.length+" rulers","Monarchs & rulers","Emperors, pharaohs, shoguns, governors and liberation leaders. Filter by civilization or dynasty, or search names and biographies.")+`
  <div class="wrap" style="padding-top:24px;padding-bottom:20px">
    <div class="filters">
      <input type="search" id="q" placeholder="Search rulers…" value="${esc(params.get("q")||"")}" aria-label="Search rulers">
      <select id="fc" aria-label="Filter by civilization">${countryOptions(params.get("country")||"")}</select>
      <select id="fk" aria-label="Filter by dynasty">${kingdomOptions(params.get("kingdom")||"")}</select>
      <select id="sort" aria-label="Sort rulers">
        <option value="alpha">Name A–Z</option><option value="chrono">Earliest first</option><option value="chronoDesc">Latest first</option>
      </select>
      <span class="count" id="cnt"></span>
    </div>
    <div id="list"></div>
    <div style="text-align:center;margin-top:22px"><button class="btn" id="moreBtn">Show more rulers</button></div>
  </div>`;
  let shown=40;
  const q=$("#q"),fc=$("#fc"),fk=$("#fk"),sort=$("#sort"),list=$("#list"),cnt=$("#cnt"),more=$("#moreBtn");
  function filtered(){
    const query=q.value.trim().toLowerCase();
    let arr=DB.kings.filter(k=>{
      if(fc.value && k.countrySlug!==fc.value) return false;
      if(fk.value && k.kingdomSlug!==fk.value) return false;
      if(query && !((k.title+" "+(k.biography||"")+" "+k.kingdom+" "+(k.reign||"")).toLowerCase().includes(query))) return false;
      return true;
    });
    if(sort.value==="alpha") arr.sort((a,b)=>a.title.localeCompare(b.title));
    else if(sort.value==="chrono") arr.sort((a,b)=>(a.startYear||0)-(b.startYear||0));
    else arr.sort((a,b)=>(b.startYear||0)-(a.startYear||0));
    return arr;
  }
  function render(){
    const arr=filtered();
    cnt.textContent=arr.length+" RULERS"+(fc.value||fk.value||q.value?" · FILTERED":"");
