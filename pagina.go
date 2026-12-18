package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1456 — Oort Cloud Explorer</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(1000px 560px at 85% -10%,#23235c,transparent),radial-gradient(820px 520px at -10% 110%,#1e1b4b,transparent),#070818;color:#eef0ff}
.wrap{max-width:1220px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(165,180,252,.35);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#c7d2fe;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a5b4fc,#818cf8);color:#141233}
h1{font-size:clamp(30px,5vw,54px);margin:18px 0 4px;letter-spacing:-.02em}.sub{color:#b9c2f2;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(320px,560px) 1fr;gap:18px;margin-top:22px}
@media(max-width:900px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.06);border:1px solid rgba(165,180,252,.28);border-radius:28px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.45)}
.sphere{position:relative;width:min(100%,500px);aspect-ratio:1;margin:8px auto;border-radius:50%;background:radial-gradient(circle at 50% 50%,#312e81 0%,#1e1b4b 34%,#12102e 68%,#0a0920 100%);box-shadow:inset 0 0 80px rgba(165,180,252,.35),0 0 60px rgba(99,102,241,.35);overflow:hidden}
.ring{position:absolute;left:50%;top:50%;transform:translate(-50%,-50%);border:1.5px solid rgba(165,180,252,.45);border-radius:50%;transition:all .35s}
.ring.hot{border-color:#a5b4fc;border-width:3px;box-shadow:0 0 24px rgba(165,180,252,.75),inset 0 0 24px rgba(165,180,252,.35)}
.sun{position:absolute;left:50%;top:50%;width:22px;height:22px;transform:translate(-50%,-50%);border-radius:50%;background:radial-gradient(circle,#fff7cc,#facc15 60%,#f59e0b);box-shadow:0 0 34px #facc15}
.marker{position:absolute;left:50%;top:50%;width:18px;height:18px;border-radius:50%;background:#fff;border:4px solid #a5b4fc;box-shadow:0 0 22px #a5b4fc;transition:transform .25s}
.star{position:absolute;width:3px;height:3px;border-radius:50%;background:#e0e7ff;opacity:.8}
.big{font-size:clamp(44px,7vw,72px);font-weight:850;line-height:1;letter-spacing:-.03em}.unit{color:#a5b4fc;font-size:24px;font-weight:700}
.zonename{font-size:clamp(22px,3.4vw,34px);font-weight:800;color:#c7d2fe;margin:6px 0 2px}
input[type=range]{width:100%;accent-color:#a5b4fc;height:34px;cursor:pointer}
.scale{display:flex;justify-content:space-between;color:#8b93d8;font-size:12px;font-family:monospace;flex-wrap:wrap;gap:4px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:14px;margin-top:16px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(165,180,252,.25);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:clamp(20px,2.6vw,30px);display:block;overflow-wrap:anywhere}.kpi span{color:#aab3ea;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.landmarks{display:flex;flex-wrap:wrap;gap:8px;margin-top:12px}
.landmarks button{border:1px solid rgba(165,180,252,.45);background:rgba(99,102,241,.16);color:#e0e7ff;border-radius:999px;padding:9px 14px;font-weight:700;cursor:pointer}
.landmarks button:hover{background:rgba(165,180,252,.35)}
.row{display:flex;flex-wrap:wrap;gap:12px;align-items:center;margin-top:12px}
input[type=number]{flex:1 1 180px;min-width:0;border-radius:999px;border:1px solid rgba(165,180,252,.4);background:#0b0a24;color:#eef0ff;padding:13px 18px;font-size:17px}
.btn{border:0;border-radius:999px;padding:13px 24px;font-weight:850;background:linear-gradient(90deg,#a5b4fc,#818cf8);color:#141233;cursor:pointer}
.note{color:#9aa3e4;font-size:14px;line-height:1.55;margin-top:16px}
h2{margin:4px 0 10px}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1456 · OORT</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="zoom"></h2>
<div class="sphere" id="sphere"><div class="sun"></div><div class="marker" id="marker"></div></div>
<input type="range" id="slider" min="0" max="5428" step="1" value="4699" aria-label="log zoom">
<div class="scale"><span>1 AU</span><span>10</span><span>100</span><span>1,000</span><span>10,000</span><span>100,000</span><span>268,000 AU</span></div>
<p class="note" data-i18n="zoomhint"></p></section>
<section class="card">
<div class="big"><span id="au">–</span><span class="unit"> AU</span></div>
<div class="zonename" id="zonename">–</div>
<p class="note" id="origin" style="margin-top:2px"></p>
<div class="kpis">
<div class="kpi"><span data-i18n="km"></span><b id="k-km">–</b></div>
<div class="kpi"><span data-i18n="lightyears"></span><b id="k-ly">–</b></div>
<div class="kpi"><span data-i18n="lighttime"></span><b id="k-light">–</b></div>
<div class="kpi"><span data-i18n="voyager"></span><b id="k-voyager">–</b></div>
<div class="kpi"><span data-i18n="parker"></span><b id="k-parker">–</b></div>
<div class="kpi"><span data-i18n="nearest"></span><b id="k-nearest">–</b></div>
</div>
<h2 style="margin-top:22px" data-i18n="landmarks"></h2>
<div class="landmarks" id="landmarks"></div>
<h2 style="margin-top:22px" data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<div class="row"><input type="number" id="input" min="0.01" step="any" value="50000"><button class="btn" id="run" data-i18n="explore"></button></div>
<p id="msg" class="note"></p>
</section>
</div>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Oort Cloud Explorer",subtitle:"Zoom out of the Solar System on a logarithmic sphere: planets, Kuiper belt, scattered disc, Hills cloud and the vast outer Oort shell where long-period comets are born — local and offline.",zoom:"Vast sphere zoom",zoomhint:"Logarithmic zoom: each equal step multiplies the distance by ten. Rings mark 30 · 55 · 2,000 · 20,000 · 100,000 · 268,000 AU.",km:"Kilometres",lightyears:"Light-years",lighttime:"Light travel time",voyager:"Voyager ≈17 km/s",parker:"Parker ≈192 km/s",nearest:"Nearest landmark",landmarks:"Landmarks",try:"Explore any distance",tryhint:"Type a distance in AU (Earth = 1, Neptune ≈ 30, outer Oort edge ≈ 100,000) and explore locally.",explore:"Explore",limits:"Honest limits: a scale explorer with approximate textbook boundaries (Hills ~2,000–20,000 AU, outer Oort to ~100,000 AU) and constant reference speeds. It is not an ephemeris and does not predict real comet orbits.",ok:"Exploration updated.",err:"Enter a positive distance in AU.",years:"years",days:"days",hours:"hours",minutes:"minutes",seconds:"seconds",origin:"Comet reservoir",planets:"Planets",kuiper:"Kuiper belt",scattered:"Scattered disc",hills:"Hills cloud / inner Oort",outer_oort:"Outer Oort cloud",beyond:"Beyond the Oort cloud"},
pt:{title:"Explorador da Nuvem de Oort",subtitle:"Afaste o zoom do Sistema Solar numa esfera logarítmica: planetas, cinturão de Kuiper, disco espalhado, nuvem de Hills e a vasta casca externa de Oort onde nascem os cometas de longo período — local e offline.",zoom:"Zoom na esfera vasta",zoomhint:"Zoom logarítmico: cada passo igual multiplica a distância por dez. Os anéis marcam 30 · 55 · 2.000 · 20.000 · 100.000 · 268.000 AU.",km:"Quilômetros",lightyears:"Anos-luz",lighttime:"Tempo de viagem da luz",voyager:"Voyager ≈17 km/s",parker:"Parker ≈192 km/s",nearest:"Marco mais próximo",landmarks:"Marcos",try:"Explore qualquer distância",tryhint:"Digite uma distância em AU (Terra = 1, Netuno ≈ 30, borda externa de Oort ≈ 100.000) e explore localmente.",explore:"Explorar",limits:"Limites honestos: explorador de escala com fronteiras aproximadas de livro-texto (Hills ~2.000–20.000 AU, Oort externa até ~100.000 AU) e velocidades de referência constantes. Não é uma efeméride e não prevê órbitas reais de cometas.",ok:"Exploração atualizada.",err:"Digite uma distância positiva em AU.",years:"anos",days:"dias",hours:"horas",minutes:"minutos",seconds:"segundos",origin:"Reservatório de cometas",planets:"Planetas",kuiper:"Cinturão de Kuiper",scattered:"Disco espalhado",hills:"Nuvem de Hills / Oort interna",outer_oort:"Nuvem de Oort externa",beyond:"Além da nuvem de Oort"},
es:{title:"Explorador de la Nube de Oort",subtitle:"Aleja el zoom del Sistema Solar en una esfera logarítmica: planetas, cinturón de Kuiper, disco disperso, nube de Hills y la vasta cáscara externa de Oort donde nacen los cometas de largo período — local y sin conexión.",zoom:"Zoom en la esfera vasta",zoomhint:"Zoom logarítmico: cada paso igual multiplica la distancia por diez. Los anillos marcan 30 · 55 · 2.000 · 20.000 · 100.000 · 268.000 AU.",km:"Kilómetros",lightyears:"Años luz",lighttime:"Tiempo de viaje de la luz",voyager:"Voyager ≈17 km/s",parker:"Parker ≈192 km/s",nearest:"Hito más cercano",landmarks:"Hitos",try:"Explora cualquier distancia",tryhint:"Escribe una distancia en AU (Tierra = 1, Neptuno ≈ 30, borde externo de Oort ≈ 100.000) y explora localmente.",explore:"Explorar",limits:"Límites honestos: explorador de escala con fronteras aproximadas de libro de texto (Hills ~2.000–20.000 AU, Oort externa hasta ~100.000 AU) y velocidades de referencia constantes. No es una efeméride y no predice órbitas reales de cometas.",ok:"Exploración actualizada.",err:"Escribe una distancia positiva en AU.",years:"años",days:"días",hours:"horas",minutes:"minutos",seconds:"segundos",origin:"Reservorio de cometas",planets:"Planetas",kuiper:"Cinturón de Kuiper",scattered:"Disco disperso",hills:"Nube de Hills / Oort interna",outer_oort:"Nube de Oort externa",beyond:"Más allá de la nube de Oort"}};
let lang=localStorage.getItem("ara1456-lang")||"en"; if(!I18N[lang])lang="en";
let data=null, landmarks=[];
const RINGS=[["planets",30],["kuiper",55],["scattered",2000],["hills",20000],["outer_oort",100000],["beyond",268000]];
const sphere=document.getElementById("sphere");
RINGS.forEach(function(r){const d=document.createElement("div");d.className="ring";d.dataset.zone=r[0];
 const f=Math.log10(r[1])/Math.log10(268000)*100; d.style.width=f+"%"; d.style.height=f+"%"; sphere.appendChild(d);});
for(let i=0;i<70;i++){const s=document.createElement("div");s.className="star";
 const a=i*2.399963, rad=8+((i*37)%42); s.style.left=(50+rad*Math.cos(a))+"%"; s.style.top=(50+rad*Math.sin(a))+"%"; sphere.appendChild(s);}
function fmt(v,digits){return v.toLocaleString(lang==="pt"?"pt-BR":lang==="es"?"es-ES":"en-US",{maximumFractionDigits:digits===undefined?2:digits});}
function lightText(sec){const t=I18N[lang];
 if(sec<3600)return fmt(sec/60,1)+" "+t.minutes;
 if(sec<86400*2)return fmt(sec/3600,1)+" "+t.hours;
 if(sec<86400*730)return fmt(sec/86400,1)+" "+t.days;
 return fmt(sec/86400/365.25,3)+" "+t.years;}
function render(){if(!data)return;const t=I18N[lang],d=data;
 document.getElementById("au").textContent=fmt(d.au,d.au<10?2:0);
 document.getElementById("zonename").textContent=t[d.zone];
 document.getElementById("origin").textContent=t.origin+": "+t[d.zone];
 document.getElementById("k-km").textContent=fmt(d.km,0)+" km";
 document.getElementById("k-ly").textContent=fmt(d.light_years,4);
 document.getElementById("k-light").textContent=lightText(d.light_time_seconds);
 document.getElementById("k-voyager").textContent=fmt(d.voyager_years,1)+" "+t.years;
 document.getElementById("k-parker").textContent=fmt(d.parker_years,1)+" "+t.years;
 document.getElementById("k-nearest").textContent=d.nearest_landmark+" ("+fmt(d.nearest_landmark_au,0)+" AU)";
 const f=d.log_fraction, ang=-0.65, box=sphere.clientWidth||500, rad=f*box*0.48;
 document.getElementById("marker").style.transform="translate(calc(-50% + "+(rad*Math.cos(ang))+"px), calc(-50% + "+(rad*Math.sin(ang))+"px))";
 document.querySelectorAll(".ring").forEach(function(r){r.classList.toggle("hot",r.dataset.zone===d.zone);});
 document.getElementById("slider").value=Math.round(Math.log10(Math.max(1,Math.min(268000,d.au)))*1000);}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(function(e){e.textContent=I18N[lang][e.dataset.i18n];});
 document.querySelectorAll("[data-lang]").forEach(function(b){b.classList.toggle("on",b.dataset.lang===lang);});
 render();}
async function explore(au){try{const r=await fetch("/api/explore",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({au:au})});
  if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}}
document.querySelectorAll("[data-lang]").forEach(function(b){b.onclick=function(){lang=b.dataset.lang;localStorage.setItem("ara1456-lang",lang);apply();};});
let timer=null;
document.getElementById("slider").addEventListener("input",function(e){
 const au=Math.pow(10,e.target.value/1000);
 document.getElementById("input").value=Math.round(au*100)/100;
 clearTimeout(timer); timer=setTimeout(function(){explore(au);},90);});
document.getElementById("run").onclick=function(){explore(parseFloat(document.getElementById("input").value));};
fetch("/api/demo").then(function(r){return r.json();}).then(function(d){
 data=d.example; landmarks=d.landmarks;
 const box=document.getElementById("landmarks");
 landmarks.forEach(function(lm){const b=document.createElement("button");
  b.textContent=lm.name+" · "+lm.au.toLocaleString("en-US")+" AU";
  b.onclick=function(){document.getElementById("input").value=lm.au; explore(lm.au);};
  box.appendChild(b);});
 apply();});
apply();
</script></body></html>`
