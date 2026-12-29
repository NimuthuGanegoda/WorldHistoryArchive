    const slice=arr.slice(0,shown);
    list.innerHTML=slice.length?slice.map((k,i)=>`
      <a class="rowline" href="#/kings/${k.slug}">
        <span class="num">${String(i+1).padStart(3,"0")}</span>
        <span><h3>${esc(k.title)}</h3><span class="muted" style="font-family:var(--mono);font-size:10px;letter-spacing:.08em;text-transform:uppercase">${esc(k.kingdom)} · ${esc(k.reign)}</span><p>${esc(k.biography||"")}</p></span>
        <span class="side"><b>${esc(k.reign||"")}</b>${esc(k.country||"")}</span>
      </a>`).join("")
      :`<div class="empty">No rulers match those filters. <button class="btn" style="margin-left:10px" id="clr">Clear filters</button></div>`;
    more.style.display=arr.length>shown?"":"none";
    const clr=$("#clr"); if(clr) clr.onclick=()=>{q.value="";fc.value="";fk.value="";shown=40;render();};
  }
  [q,fc,fk,sort].forEach(el=>el.addEventListener("input",()=>{shown=40;render()}));
  more.onclick=()=>{shown+=40;render()};
  render();
}
function Kingdoms(){
  const params=new URLSearchParams(location.hash.split("?")[1]||"");
  app.innerHTML=listHead(DB.kingdoms.length+" dynasties & eras","Dynasties & eras","Ancient kingdoms, imperial dynasties and colonial administrations — the connective tissue between civilizations and their rulers.")+`
  <div class="wrap" style="padding-top:24px;padding-bottom:20px">
    <div class="filters">
      <input type="search" id="q" placeholder="Search dynasties…" value="${esc(params.get("q")||"")}" aria-label="Search dynasties">
      <select id="fc" aria-label="Filter by civilization">${countryOptions(params.get("country")||"")}</select>
      <span class="count" id="cnt"></span>
    </div><div id="list"></div>
  </div>`;
  const q=$("#q"),fc=$("#fc"),list=$("#list"),cnt=$("#cnt");
  function render(){
    const query=q.value.trim().toLowerCase();
    const arr=DB.kingdoms.filter(k=>{
      if(fc.value && k.countrySlug!==fc.value) return false;
      if(query && !((k.title+" "+(k.description||"")+" "+(k.biography||"")+" "+(k.capital||"")).toLowerCase().includes(query))) return false;
      return true;
    });
    cnt.textContent=arr.length+" DYNASTIES"+(fc.value||query?" · FILTERED":"");
    list.innerHTML=arr.length?arr.map((k,i)=>`
      <a class="rowline" href="#/kingdoms/${k.slug}">
        <span class="num">${String(i+1).padStart(3,"0")}</span>
        <span><h3>${esc(k.title)}</h3><span class="muted" style="font-family:var(--mono);font-size:10px;letter-spacing:.08em;text-transform:uppercase">${esc(k.country||"")} · ${esc(k.reign)}${k.capital?" · Capital "+esc(k.capital):""}</span><p>${esc(k.description||k.biography||"")}</p></span>
        <span class="side"><b>${k.rulerCount??kingsOfKingdom(k.slug).length}</b>rulers</span>
      </a>`).join("")
      :`<div class="empty">No dynasties match. <button class="btn" style="margin-left:10px" onclick="document.getElementById('q').value='';document.getElementById('fc').value='';document.getElementById('fc').dispatchEvent(new Event('input'))">Clear filters</button></div>`;
  }
  q.addEventListener("input",render); fc.addEventListener("input",render); render();
}
function Sites(){
  const params=new URLSearchParams(location.hash.split("?")[1]||"");
  app.innerHTML=listHead(DB.sites.length+" monuments","Monuments & sites","Stupas, temples, star fortresses, demolished heritage and the world's wonders — with coordinates for the atlas.")+`
  <div class="wrap" style="padding-top:24px;padding-bottom:20px">
    <div class="filters">
      <input type="search" id="q" placeholder="Search monuments…" value="${esc(params.get("q")||"")}" aria-label="Search monuments">
      <select id="fc" aria-label="Filter by civilization">${countryOptions(params.get("country")||"")}</select>
      <label style="display:flex;gap:7px;align-items:center;font-size:13px;color:var(--paper2)"><input type="checkbox" id="wonder" style="accent-color:var(--gold);width:17px;height:17px"> World wonders only</label>
      <span class="count" id="cnt"></span>
    </div><div id="list"></div>
  </div>`;
  const q=$("#q"),fc=$("#fc"),w=$("#wonder"),list=$("#list"),cnt=$("#cnt");
  function render(){
    const query=q.value.trim().toLowerCase();
    const arr=DB.sites.filter(s=>{
      if(fc.value && s.countrySlug!==fc.value) return false;
      if(w.checked && !s.isWorldWonder) return false;
      if(query && !((s.name+" "+(s.description||"")+" "+s.type+" "+(s.kingdom||"")).toLowerCase().includes(query))) return false;
      return true;
    });
    cnt.textContent=arr.length+" SITES"+(fc.value||query||w.checked?" · FILTERED":"");
    list.innerHTML=arr.length?arr.map((s,i)=>`
      <a class="rowline" href="#/sites/${s.id}">
        <span class="num">${String(i+1).padStart(3,"0")}</span>
        <span><h3>${esc(s.name)} ${s.isWorldWonder?'<span class="chip gold" style="vertical-align:middle">Wonder</span>':""}</h3>
        <span class="muted" style="font-family:var(--mono);font-size:10px;letter-spacing:.08em;text-transform:uppercase">${esc(s.type)} · ${esc(s.period||"")} · ${esc(s.kingdom||"")}</span><p>${esc(s.description||"")}</p></span>
        <span class="side"><b>${esc(s.period||"—")}</b>${s.coordinates?esc(s.coordinates.lat.toFixed(1))+"°, "+esc(s.coordinates.lng.toFixed(1))+"°":""}</span>
      </a>`).join("")
      :`<div class="empty">No sites match. Try clearing the filters.</div>`;
  }
  [q,fc,w].forEach(el=>el.addEventListener("input",render)); render();
}
/* ---------- DETAILS ---------- */
function factbar(items){
  return `<div class="factbar">${items.filter(i=>i[1]).map(i=>`<div><span class="k">${esc(i[0])}</span><span class="v">${esc(i[1])}</span></div>`).join("")}</div>`;
}
function relCards(title,cards){
  if(!cards.length) return "";
  return `<section class="wrap block" style="padding-top:20px"><div class="sec-head"><h2 class="sec" style="font-size:30px">${title}</h2></div><div class="rel">${cards}</div></section>`;
}
function notFound(kind){
  app.innerHTML=`<div class="wrap" style="padding:80px 24px;text-align:center">
    <p class="serif" style="font-size:70px;margin:0;color:var(--gold)">404</p>
    <h1 class="serif" style="font-size:34px;font-weight:500">That ${kind} is not in the archive.</h1>
    <p class="muted">It may have been renamed, or the link is old.</p>
    <div style="display:flex;gap:10px;justify-content:center;flex-wrap:wrap;margin-top:20px"><a class="btn gold" href="#/">Home</a><a class="btn" href="#/kings">Browse rulers</a></div></div>`;
}
function CountryDetail(slug){
