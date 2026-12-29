  else if(params.get("country")){ const c=DB.countryBySlug[params.get("country")]; if(c&&c.center){ scale=2.2; const bs=baseScale()*scale; ox=-c.center[1]*bs; oy=c.center[0]*bs; draw(); } }
  info.innerHTML=`<b>${visibleSites().length} places plotted.</b> Click a gold marker to read its record.`;
}
/* ---------- ABOUT ---------- */
function About(){
  app.innerHTML=listHead("About","How this archive is put together","A rebuild of the original World History Archive — same dataset, new home.")+`
  <div class="wrap" style="padding:24px 24px 10px">
    <div class="layout">
      <div class="prose">
        <p>The World History Archive began as a Go program: a static-site generator and research tool with a four-tier knowledge graph — civilizations at the top, then dynasties, then rulers, then the monuments those eras left behind. Every record cross-references the others, and the dataset was validated for referential integrity before publication.</p>
        <p>This rebuild keeps that entire dataset — ${DB.countries.length} civilizations, ${DB.kingdoms.length} dynasties, ${DB.kings.length} rulers and ${DB.sites.length} monuments, including ${DB.sites.filter(s=>s.isWorldWonder).length} designated World Wonders — and presents it as a single browsable web app with a rotating globe, a plotted atlas, a year-by-year timeline and instant search.</p>
        <h2>How to read a record</h2>
        <p>Start anywhere. A ruler's page gives their reign, dynasty and civilization, plus the primary sources behind the record and documentaries to watch. A monument's page adds dimensions, materials and — where the record has it — the chronicle of its wonder status. Follow the thread box on each page to move sideways through history.</p>
        <h2>Sources &amp; filmography</h2>
        <p>Primary-source lists cite the chronicles, inscriptions and archives each record draws on — from the Mahāvamsa and the Behistun inscription to VOC dispatches and British Colonial Office files. Filmography entries link out to the documentaries and historical films catalogued with each record.</p>
      </div>
      <div style="display:grid;gap:16px">
        <div class="aside"><h4>The archive in numbers</h4><ul>
          <li><b>${DB.countries.length}</b> civilizations</li>
          <li><b>${DB.kingdoms.length}</b> dynasties &amp; eras</li>
          <li><b>${DB.kings.length}</b> rulers</li>
          <li><b>${DB.sites.length}</b> monuments &amp; sites</li>
          <li><b>${DB.sites.filter(s=>s.isWorldWonder).length}</b> World Wonders</li>
        </ul></div>
        <div class="aside"><h4>Deepest coverage</h4><ul>
          ${[...DB.countries].sort((a,b)=>kingsOfCountry(b.slug).length-kingsOfCountry(a.slug).length).slice(0,5).map(c=>`<li><a href="#/countries/${esc(c.slug)}" style="color:var(--gold2)">${esc(c.name)}</a> — ${kingsOfCountry(c.slug).length} rulers</li>`).join("")}
        </ul></div>
      </div>
    </div>
  </div>`;
}
/* ---------- SEARCH PALETTE ---------- */
const pal=$("#palette"), palInput=$("#palInput"), palResults=$("#palResults"), palPills=$("#palPills"), palCount=$("#palCount");
const PALL=[["all","Everything"],["kings","Rulers"],["kingdoms","Dynasties"],["sites","Monuments"],["countries","Civilizations"]];
let palKind="all", palHits=[], palSel=0;
palPills.innerHTML=PALL.map(([k,l])=>`<button class="pill${k==="all"?" on":""}" data-k="${k}">${l}</button>`).join("");
$$(".pill",palPills).forEach(b=>b.onclick=()=>{palKind=b.dataset.k;$$(".pill",palPills).forEach(x=>x.classList.toggle("on",x===b));runPal();});
function allRecords(){
  if(!DB) return [];
  return [
    ...DB.kings.map(k=>({kind:"Ruler",title:k.title,sub:`${k.kingdom} · ${k.reign}`,href:"#/kings/"+k.slug,hay:(k.title+" "+k.kingdom+" "+(k.biography||"")).toLowerCase()})),
    ...DB.kingdoms.map(k=>({kind:"Dynasty",title:k.title,sub:`${k.country||""} · ${k.reign||""}`,href:"#/kingdoms/"+k.slug,hay:(k.title+" "+(k.description||"")+" "+(k.capital||"")).toLowerCase()})),
    ...DB.sites.map(s=>({kind:"Monument",title:s.name,sub:`${s.type} · ${s.period||""}`,href:"#/sites/"+s.id,hay:(s.name+" "+s.type+" "+(s.description||"")).toLowerCase()})),
    ...DB.countries.map(c=>({kind:"Civilization",title:c.name,sub:c.code||"",href:"#/countries/"+c.slug,hay:(c.name+" "+(c.description||"")).toLowerCase()})),
  ];
}
function runPal(){
  const q=palInput.value.trim().toLowerCase();
  const kindMap={kings:"Ruler",kingdoms:"Dynasty",sites:"Monument",countries:"Civilization"};
  let hits=allRecords().filter(r=>{
    if(palKind!=="all"&&r.kind!==kindMap[palKind]) return false;
    if(!q) return true;
    return q.split(/\s+/).every(w=>r.hay.includes(w));
  });
  // relevance: title matches first
  if(q) hits.sort((a,b)=>{
    const sa=a.title.toLowerCase().startsWith(q)?0:a.title.toLowerCase().includes(q)?1:2;
    const sb=b.title.toLowerCase().startsWith(q)?0:b.title.toLowerCase().includes(q)?1:2;
    return sa-sb;
  });
  palHits=hits.slice(0,30); palSel=0;
  palCount.textContent=hits.length+" RESULTS";
  palResults.innerHTML=palHits.length?palHits.map((r,i)=>`
    <a class="palres${i===0?" sel":""}" href="${r.href}" data-i="${i}"><span><b>${esc(r.title)}</b><small>${esc(r.kind)} · ${esc(r.sub)}</small></span><span style="color:var(--gold2)">→</span></a>`).join("")
    :`<div style="padding:26px;text-align:center;color:var(--muted)">No matches${q?` for “${esc(q)}”`:""}. Try a ruler's name, a dynasty, or a place.</div>`;
  $$(".palres",palResults).forEach(a=>a.onmouseenter=()=>setSel(+a.dataset.i));
}
function setSel(i){
  palSel=Math.max(0,Math.min(palHits.length-1,i));
  $$(".palres",palResults).forEach((a,j)=>a.classList.toggle("sel",j===palSel));
  const el=$$(".palres",palResults)[palSel]; if(el) el.scrollIntoView({block:"nearest"});
}
function openPalette(){ if(!DB) return; pal.classList.add("open"); palInput.value=""; palKind="all"; $$(".pill",palPills).forEach(x=>x.classList.toggle("on",x.dataset.k==="all")); runPal(); later(()=>palInput.focus(),30); }
function closePalette(){ pal.classList.remove("open"); }
$("#openSearch").addEventListener("click",openPalette);
pal.addEventListener("click",e=>{ if(e.target===pal) closePalette(); });
palInput.addEventListener("input",runPal);
palInput.addEventListener("keydown",e=>{
  if(e.key==="ArrowDown"){e.preventDefault();setSel(palSel+1);}
  else if(e.key==="ArrowUp"){e.preventDefault();setSel(palSel-1);}
  else if(e.key==="Enter"){ const h=palHits[palSel]; if(h){closePalette();location.hash=h.href;} }
