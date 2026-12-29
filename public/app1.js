"use strict";
const $=(s,r=document)=>r.querySelector(s), $$=(s,r=document)=>[...r.querySelectorAll(s)];
const esc=s=>String(s??"").replace(/[&<>"']/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
const app=$("#app");
let DB=null, loadErr=null, timers=[];
function later(fn,ms){const t=setTimeout(fn,ms);timers.push(t);return t}
function clearTimers(){timers.forEach(clearTimeout);timers=[]}
const fmtYear=y=>{ if(y==null||y===0) return "—"; return y<0 ? Math.abs(y)+" BCE" : y+" CE"; };
async function load(){
  try{
    const fetchData=async n=>{
      // Prefer the bundled copies under public/data/; fall back to the
      // original archive datasets in the repo root (data/*.json on GitHub).
      for(const u of ["data/"+n+".json","../data/"+n+".json","https://raw.githubusercontent.com/NimuthuGanegoda/WorldHistoryArchive/main/data/"+n+".json"]){
        try{ const r=await fetch(u); if(r.ok) return await r.json(); }catch(e){}
      }
      throw new Error("Could not load "+n);
    };
    const [c,kd,ki,s]=await Promise.all(["countries","kingdoms","kings","sites"].map(fetchData));
    DB={countries:c,kingdoms:kd,kings:ki,sites:s,
      countryBySlug:Object.fromEntries(c.map(x=>[x.slug,x])),
      kingdomBySlug:Object.fromEntries(kd.map(x=>[x.slug,x])),
      kingBySlug:Object.fromEntries(ki.map(x=>[x.slug,x])),
      siteById:Object.fromEntries(s.map(x=>[x.id,x]))};
  }catch(e){ loadErr=e; }
}
function kingsOfKingdom(slug){return DB.kings.filter(k=>k.kingdomSlug===slug)}
function kingsOfCountry(slug){return DB.kings.filter(k=>k.countrySlug===slug)}
function kingdomsOfCountry(slug){return DB.kingdoms.filter(k=>k.countrySlug===slug)}
function sitesOfCountry(slug){return DB.sites.filter(s2=>s2.countrySlug===slug)}
function sitesOfKingdom(slug){return DB.sites.filter(s2=>s2.kingdomSlug===slug)}
function dailyKings(n){
  const d=new Date().toISOString().slice(0,10); let h=0;
  for(const ch of d) h=(h*31+ch.charCodeAt(0))>>>0;
  const pool=[...DB.kings]; const out=[];
  let x=h||1;
  const rnd=()=>{x=(x*1664525+1013904223)>>>0;return x/4294967296};
  while(out.length<n && pool.length){ out.push(pool.splice(Math.floor(rnd()*pool.length),1)[0]); }
  return out;
}
function videosHTML(vids){
  if(!vids||!vids.length) return "";
  return `<h2 class="serif" style="font-size:28px;font-weight:500;margin:34px 0 14px">Watch &amp; listen</h2>
  <div class="grid2">${vids.map(v=>`
    <a class="vid" href="${esc(v.watchUrl||("https://www.youtube.com/results?search_query="+encodeURIComponent(v.title)))}" target="_blank" rel="noopener">
      <span class="thumb">${v.youtubeId?`<img src="https://img.youtube.com/vi/${esc(v.youtubeId)}/hqdefault.jpg" alt="" loading="lazy" onerror="this.remove()">`:"▶ Documentary"}</span>
      <span class="vb"><b>${esc(v.title)}</b><span>${esc([v.category,v.year,v.director].filter(Boolean).join(" · "))}</span>
      ${v.description?`<span style="display:block;font-family:var(--sans);font-size:13px;line-height:1.55;color:var(--muted);margin-top:7px;text-transform:none;letter-spacing:0">${esc(v.description)}</span>`:</span>""}</span>
    </a>`).join("")}</div>`;
}
function sourcesHTML(list){
  if(!list||!list.length) return "";
  return `<div class="aside"><h4>Primary sources</h4><ul>${list.map(s=>`<li>${esc(s)}</li>`).join("")}</ul></div>`;
}
function crumbs(parts){
  return `<div class="wrap crumbs">${parts.map((p,i)=> i===parts.length-1?`<span style="color:var(--paper)">${esc(p[0])}</span>`:`<a href="${p[1]}">${esc(p[0])}</a>`).join(' <span style="color:var(--line2)">/</span> ')}</div>`;
}
/* ---------- ROUTER ---------- */
function parseRoute(){
  const h=location.hash.replace(/^#/,"")||"/";
  const parts=h.split("/").filter(Boolean);
  return {parts, path:"/"+parts.join("/")};
}
function setNav(key){ $$("#mainNav a").forEach(a=>a.classList.toggle("on",a.dataset.nav===key)); }
function route(){
  clearTimers(); window.scrollTo(0,0);
  if(!DB){ if(loadErr){app.innerHTML=`<div class="wrap" style="padding:70px 24px"><h1 class="serif" style="font-size:36px">The archive data could not be loaded.</h1><p class="muted">Check your connection and reload the page.</p></div>`;} return; }
  const {parts}=parseRoute();
  const r=parts[0]||"home";
  try{
    if(r==="home") setNav("home"), Home();
    else if(r==="countries"&&parts[1]) setNav("countries"), CountryDetail(parts[1]);
    else if(r==="countries") setNav("countries"), Countries();
    else if(r==="kingdoms"&&parts[1]) setNav("kingdoms"), KingdomDetail(parts[1]);
    else if(r==="kingdoms") setNav("kingdoms"), Kingdoms();
    else if(r==="kings"&&parts[1]) setNav("kings"), KingDetail(parts[1]);
    else if(r==="kings") setNav("kings"), Kings();
    else if(r==="sites"&&parts[1]) setNav("sites"), SiteDetail(parts[1]);
    else if(r==="sites") setNav("sites"), Sites();
    else if(r==="timeline") setNav("timeline"), Timeline();
    else if(r==="map") setNav("map"), MapPage();
    else if(r==="about") setNav("about"), About();
    else setNav("home"), Home();
  }catch(e){ console.error(e); app.innerHTML=`<div class="wrap" style="padding:70px 24px"><h1 class="serif" style="font-size:36px">Something went off the record.</h1><p class="muted">${esc(e.message)}</p><p><a class="btn" href="#/">Back to home</a></p></div>`; }
  document.title = document.title; // pages set below via data attr not needed
}
/* ---------- HOME ---------- */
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
