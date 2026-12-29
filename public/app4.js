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
