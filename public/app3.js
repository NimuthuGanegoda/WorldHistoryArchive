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
    ${sub?`<p class="lede" style="max-width:680px;margin-top:14px">${sub}</p>` :""}</div>`;
}
