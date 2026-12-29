function closePalette(){ pal.classList.remove("open"); }
$("#openSearch").addEventListener("click",openPalette);
pal.addEventListener("click",e=>{ if(e.target===pal) closePalette(); });
palInput.addEventListener("input",runPal);
palInput.addEventListener("keydown",e=>{
  if(e.key==="ArrowDown"){e.preventDefault();setSel(palSel+1);}
  else if(e.key==="ArrowUp"){e.preventDefault();setSel(palSel-1);}
  else if(e.key==="Enter"){ const h=palHits[palSel]; if(h){closePalette();location.hash=h.href;} }
});
document.addEventListener("keydown",e=>{
  if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==="k"){e.preventDefault(); pal.classList.contains("open")?closePalette():openPalette();}
  if(e.key==="Escape") closePalette();
});
/* ---------- BOOT ---------- */
$("#mobileNav").innerHTML=[["#/","Home"],["#/countries","Civilizations"],["#/kingdoms","Dynasties"],["#/kings","Rulers"],["#/sites","Monuments"],["#/timeline","Timeline"],["#/map","Atlas"],["#/about","About"]].map(x=>`<a href="${x[0]}">${x[1]}</a>`).join("");
addEventListener("hashchange",()=>{closePalette();route();});
load().then(()=>{
  if(DB) $("#footStats").textContent=`${DB.countries.length} CIVILIZATIONS · ${DB.kingdoms.length} DYNASTIES · ${DB.kings.length} RULERS · ${DB.sites.length} MONUMENTS`;
  route();
});
