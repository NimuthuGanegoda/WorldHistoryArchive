function MapPage(){
  const params=new URLSearchParams(location.hash.split("?")[1]||"");
  app.innerHTML=listHead("Interactive atlas","The archive, placed","Every monument with coordinates, plotted on a world grid. Drag to pan, scroll to zoom, click a marker for its record.")+`
  <div class="wrap" style="padding-top:24px;padding-bottom:20px">
    <div class="mapbox">
      <div class="mapbar">
        <select id="mcountry" aria-label="Filter map by civilization">${countryOptions("")}</select>
        <label style="display:flex;gap:7px;align-items:center;font-size:13px"><input type="checkbox" id="mwonder" style="accent-color:var(--gold);width:16px;height:16px"> Wonders only</label>
        <input type="search" id="mq" placeholder="Find a place…" aria-label="Find a place on the map" style="flex:1;min-width:160px">
        <button class="btn" id="mreset" style="padding:8px 14px">Reset view</button>
        <span class="count" id="mcnt"></span>
      </div>
      <canvas id="mapCanvas" aria-label="World map of archive monuments"></canvas>
      <div class="mapinfo" id="minfo">Loading places…</div>
    </div>
    <p class="muted small" style="margin-top:12px">Markers are plotted from each monument's recorded coordinates in the archive dataset.</p>
  </div>`;
  const cv=$("#mapCanvas"), ctx=cv.getContext("2d"), info=$("#minfo");
  const fc=$("#mcountry"), mw=$("#mwonder"), mq=$("#mq"), cnt=$("#mcnt");
  let scale=1, ox=0, oy=0, drag=false, lx=0, ly=0, W=0,H=0, DPR=1, moved=false;
  fc.value=params.get("country")||"";
  function visibleSites(){
    const q=mq.value.trim().toLowerCase();
    return DB.sites.filter(s=>{
      if(!s.coordinates) return false;
      if(fc.value && s.countrySlug!==fc.value) return false;
      if(mw.checked && !s.isWorldWonder) return false;
      if(q && !s.name.toLowerCase().includes(q)) return false;
      return true;
    });
  }
  function size(){
    DPR=Math.min(devicePixelRatio||1,2);
    const r=cv.getBoundingClientRect(); W=r.width; H=r.height;
    cv.width=W*DPR; cv.height=H*DPR;
    if(!ox&&!oy){ ox=0; oy=0; }
  }
  function baseScale(){ return W/400; } // lng -200..200 -> 400 units
  function proj(lat,lng){
    const bs=baseScale()*scale;
    return [W/2 + lng*bs + ox, H/2 - lat*bs + oy];
  }
  function unproj(x,y){
    const bs=baseScale()*scale;
    return [(x-W/2-ox)/bs, -(y-H/2-oy)/bs]; // lng, lat
  }
  function draw(){
    ctx.setTransform(DPR,0,0,DPR,0,0);
    ctx.clearRect(0,0,W,H);
    ctx.fillStyle="#0b1218"; ctx.fillRect(0,0,W,H);
    // graticule
    ctx.strokeStyle="rgba(120,170,190,.13)"; ctx.lineWidth=1;
    for(let lng=-180;lng<=180;lng+=20){ const [x1]=proj(0,lng); ctx.beginPath();ctx.moveTo(x1,0);ctx.lineTo(x1,H);ctx.stroke(); }
    for(let lat=-80;lat<=80;lat+=20){ const [,y1]=proj(lat,0); ctx.beginPath();ctx.moveTo(0,y1);ctx.lineTo(W,y1);ctx.stroke(); }
    ctx.strokeStyle="rgba(120,170,190,.3)";
    const [ex]=proj(0,0); ctx.beginPath();ctx.moveTo(ex,0);ctx.lineTo(ex,H);ctx.stroke();
    const [,ey]=proj(0,0); ctx.beginPath();ctx.moveTo(0,ey);ctx.lineTo(W,ey);ctx.stroke();
    // simplified continent outlines (lng,lat) so markers sit on land
    const LAND=[
      [[-168,66],[-140,70],[-125,71],[-110,68],[-95,69],[-85,66],[-80,62],[-78,58],[-70,58],[-65,50],[-60,46],[-68,44],[-70,42],[-74,40],[-76,36],[-80,32],[-81,26],[-84,30],[-89,30],[-94,29],[-97,26],[-97,22],[-94,18],[-90,21],[-87,21],[-83,15],[-79,9],[-77,8],[-80,13],[-86,13],[-92,14],[-97,16],[-102,18],[-105,20],[-110,24],[-114,29],[-117,33],[-122,37],[-124,42],[-124,47],[-130,54],[-145,60],[-160,58],[-168,66]],
      [[-77,7],[-72,12],[-64,10],[-60,8],[-52,5],[-50,0],[-44,-3],[-35,-8],[-39,-13],[-40,-21],[-48,-26],[-52,-33],[-58,-39],[-63,-41],[-65,-45],[-68,-50],[-69,-54],[-71,-54],[-74,-50],[-73,-44],[-72,-37],[-70,-30],[-70,-20],[-70,-18],[-75,-15],[-77,-12],[-80,-5],[-80,1],[-77,4],[-77,7]],
      [[-17,15],[-16,20],[-14,24],[-10,29],[-6,35],[2,37],[10,37],[11,34],[20,32],[30,31],[33,27],[35,24],[38,20],[40,15],[43,12],[48,11],[51,12],[51,10],[48,5],[42,-2],[40,-10],[38,-18],[35,-24],[32,-29],[27,-35],[20,-35],[17,-32],[14,-26],[13,-18],[12,-10],[9,-1],[9,4],[-8,4],[-13,8],[-17,15]],
      [[-9,37],[-9,43],[-2,44],[0,46],[-5,48],[-1,50],[3,53],[7,54],[8,57],[5,58],[5,61],[10,59],[18,56],[21,55],[24,58],[28,60],[30,60],[28,66],[25,71],[18,69],[12,65],[14,62],[18,60],[-25,66],[-22,70],[-20,76],[-12,80],[0,82],[10,80],[20,78],[30,70],[40,66],[45,68],[50,69],[60,69],[70,72],[80,73],[90,75],[100,77],[110,74],[120,73],[130,72],[140,72],[150,70],[160,70],[170,67],[178,66],[178,64],[162,60],[158,52],[150,45],[141,42],[135,35],[130,32],[122,31],[120,24],[110,20],[108,15],[105,9],[103,2],[100,8],[98,10],[94,17],[92,21],[89,22],[86,20],[80,15],[77,8],[73,20],[72,19],[68,23],[61,25],[57,26],[52,26],[50,29],[48,30],[44,29],[40,31],[36,36],[30,36],[27,37],[23,36],[19,42],[16,38],[12,44],[10,44],[7,44],[4,43],[0,39],[-2,37],[-9,37]],
      [[113,-22],[114,-28],[115,-34],[118,-35],[124,-33],[129,-32],[132,-32],[135,-35],[138,-36],[140,-38],[145,-38],[147,-38],[150,-37],[153,-32],[153,-27],[151,-24],[149,-20],[146,-19],[144,-15],[142,-11],[142,-14],[141,-17],[139,-18],[136,-15],[135,-12],[132,-11],[129,-14],[126,-14],[122,-17],[118,-20],[114,-22]],
      [[-45,60],[-40,63],[-32,68],[-22,70],[-20,76],[-25,80],[-35,82],[-50,80],[-60,76],[-65,70],[-58,64],[-52,60],[-45,60]]
    ];
    for(const poly of LAND){
      ctx.beginPath();
      poly.forEach((p,i)=>{const [x,y]=proj(p[1],p[0]); i?ctx.lineTo(x,y):ctx.moveTo(x,y);});
      ctx.closePath();
      ctx.fillStyle="rgba(63,84,74,.55)"; ctx.fill();
      ctx.strokeStyle="rgba(180,205,190,.35)"; ctx.lineWidth=1; ctx.stroke();
    }
    const sites=visibleSites();
    cnt.textContent=sites.length+" MARKERS";
    window.__mapSites=sites.map(s=>({s,xy:proj(s.coordinates.lat,s.coordinates.lng)}));
    for(const {s,xy} of window.__mapSites){
      const [x,y]=xy; if(x<-20||x>W+20||y<-20||y>H+20) continue;
      ctx.beginPath();
      if(s.isWorldWonder){ ctx.fillStyle="#e3c07e"; ctx.arc(x,y,5,0,7); ctx.fill(); ctx.beginPath(); ctx.arc(x,y,9,0,7); ctx.strokeStyle="rgba(227,192,126,.55)"; ctx.stroke(); }
      else{ ctx.fillStyle="#c9a35c"; ctx.arc(x,y,3.4,0,7); ctx.fill(); }
    }
  }
  function fitSite(id){
    const s=DB.siteById[id]; if(!s||!s.coordinates) return;
    scale=2.6;
    const bs=baseScale()*scale;
    ox=-(s.coordinates.lng*bs); oy=(s.coordinates.lat*bs);
    draw(); showSite(s);
  }
  function showSite(s){
    info.innerHTML=`<b>${esc(s.name)}</b> · ${esc(s.type)} · ${esc(s.period||"")} — ${esc((s.description||"").slice(0,140))}… <a href="#/sites/${esc(s.id)}" style="color:var(--gold2)">Open record →</a>`;
  }
  size(); draw();
  addEventListener("resize",()=>{size();draw();});
  cv.addEventListener("pointerdown",e=>{drag=true;moved=false;lx=e.clientX;ly=e.clientY;cv.setPointerCapture(e.pointerId)});
  cv.addEventListener("pointermove",e=>{
    if(!drag) return;
    const dx=e.clientX-lx, dy=e.clientY-ly;
    if(Math.abs(dx)+Math.abs(dy)>3) moved=true;
    ox+=dx; oy+=dy; lx=e.clientX; ly=e.clientY; draw();
  });
  cv.addEventListener("pointerup",e=>{
    drag=false;
    if(moved) return;
    const r=cv.getBoundingClientRect(), mx=e.clientX-r.left, my=e.clientY-r.top;
    let best=null,bd=1e9;
    for(const it of (window.__mapSites||[])){ const d=Math.hypot(it.xy[0]-mx,it.xy[1]-my); if(d<bd){bd=d;best=it.s;} }
    if(best&&bd<18) showSite(best); else if(best) showSite(best);
  });
  cv.addEventListener("wheel",e=>{
    e.preventDefault();
    const f=e.deltaY<0?1.15:0.87;
    scale=Math.max(.7,Math.min(14,scale*f)); draw();
  },{passive:false});
  [fc,mw,mq].forEach(el=>el.addEventListener("input",()=>{draw();}));
  $("#mreset").onclick=()=>{scale=1;ox=0;oy=0;fc.value="";mq.value="";mw.checked=false;draw();info.textContent="View reset. Click any marker to open its record.";};
  if(params.get("site")) later(()=>fitSite(params.get("site")),60);
  else if(params.get("country")){ const c=DB.countryBySlug[params.get("country")]; if(c&&c.center){ scale=2.2; const bs=baseScale()*scale; ox=-c.center[1]*bs; oy=c.center[0]*bs; draw(); } }
  info.innerHTML=`<b>${visibleSites().length} places plotted.</b> Click a gold marker to read its record.`;
}
