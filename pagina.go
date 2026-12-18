package main

// pageHTML is the trilingual season-wheel dashboard (EN default, PT, ES).
const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1796 — Season Calendar Planner</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 15% -10%,#3a2410 0,transparent 60%),radial-gradient(800px 480px at 95% 0,#14202e 0,transparent 55%),#100b06;color:#f5ede4}
.wrap{max-width:1240px;margin:0 auto;padding:26px 20px 40px}
header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:16px;align-items:center;min-width:0}
.logo{width:68px;height:68px;border-radius:18px;background:linear-gradient(145deg,#fb923c,#b45309);display:grid;place-items:center;font-weight:800;font-size:20px;color:#1c1005;box-shadow:0 10px 30px rgba(251,146,60,.35)}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:-.02em}
.slogan{color:#c9b8a6;margin-top:4px}
.langs{display:flex;gap:8px;flex-wrap:wrap}
.langs button{border:1px solid #5b4632;background:rgba(255,255,255,.05);color:#e8dccb;border-radius:999px;padding:9px 16px;font-weight:700;cursor:pointer}
.langs button.on{background:#fb923c;color:#1c1005;border-color:#fb923c}
.pills{display:flex;flex-wrap:wrap;gap:10px;margin:20px 0}
.pill{background:rgba(255,255,255,.06);border:1px solid rgba(251,146,60,.35);border-radius:999px;padding:10px 18px;font-weight:700}
.pill b{color:#fb923c}
.grid{display:grid;grid-template-columns:minmax(320px,1.15fr) minmax(300px,1fr);gap:18px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:linear-gradient(160deg,rgba(255,255,255,.07),rgba(255,255,255,.02));border:1px solid rgba(251,146,60,.25);border-radius:24px;padding:20px;backdrop-filter:blur(8px)}
.card h2{margin:0 0 14px;font-size:13px;letter-spacing:.16em;color:#fb923c}
.big{font-size:56px;font-weight:800;line-height:1}
.big small{font-size:18px;color:#c9b8a6}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(120px,1fr));gap:12px;margin-top:16px}
.stat{background:rgba(0,0,0,.25);border-radius:16px;padding:14px}
.stat .v{font-size:28px;font-weight:800}.stat .l{color:#c9b8a6;font-size:13px;margin-top:2px}
.ev{display:flex;flex-wrap:wrap;gap:8px;align-items:center;padding:10px 0;border-bottom:1px solid rgba(255,255,255,.08)}
.ev:last-child{border-bottom:0}
.tag{border-radius:999px;padding:3px 11px;font-size:12px;font-weight:800;color:#140d06}
.ev .when{margin-left:auto;color:#c9b8a6;font-size:13px}
form{display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:10px;margin-top:14px}
label{font-size:13px;color:#c9b8a6;display:grid;gap:5px}
input,select{background:rgba(0,0,0,.35);border:1px solid #5b4632;color:#f5ede4;border-radius:12px;padding:10px;font:inherit;min-width:0}
.btns{display:flex;flex-wrap:wrap;gap:10px;margin-top:14px}
button.act{background:#fb923c;color:#1c1005;border:0;border-radius:999px;padding:11px 22px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#fb923c;border:1px solid #fb923c;border-radius:999px;padding:11px 22px;font-weight:700;cursor:pointer}
ul{margin:0;padding-left:20px}li{margin:7px 0;line-height:1.45}
.legend{display:flex;flex-wrap:wrap;gap:12px;margin-top:10px;color:#c9b8a6;font-size:13px}
.legend i{display:inline-block;width:12px;height:12px;border-radius:3px;margin-right:6px}
footer{color:#a08b74;margin-top:24px;font-size:13px}
.err{color:#f87171;font-weight:700;margin-top:10px}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand"><div class="logo">1796</div>
    <div><h1 data-i18n="title"></h1><div class="slogan" data-i18n="slogan"></div></div>
  </div>
  <nav class="langs" aria-label="Language">
    <button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
  </nav>
</header>
<div class="pills" id="pills"></div>
<div class="grid">
  <section class="card"><h2 data-i18n="wheel"></h2>
    <div id="wheel"></div><div class="legend" id="legend"></div>
  </section>
  <section class="card"><h2 data-i18n="balance"></h2>
    <div class="big" id="balance">–</div>
    <div class="stats" id="stats"></div>
    <h2 style="margin-top:22px" data-i18n="recommendations"></h2>
    <ul id="recs"></ul>
  </section>
  <section class="card"><h2 data-i18n="events"></h2><div id="events"></div>
    <form id="addform">
      <label><span data-i18n="name"></span><input id="f-name" required maxlength="60"></label>
      <label><span data-i18n="date"></span><input id="f-date" type="date" required></label>
      <label><span data-i18n="type"></span><select id="f-type">
        <option value="peak"></option><option value="break"></option><option value="key"></option>
        <option value="competition"></option><option value="training"></option></select></label>
      <label><span data-i18n="intensity"></span><input id="f-int" type="number" min="1" max="10" value="7"></label>
    </form>
    <div class="btns"><button class="act" id="addbtn" data-i18n="add"></button>
    <button class="ghost" id="resetbtn" data-i18n="reset"></button></div>
    <div class="err" id="err"></div>
  </section>
  <section class="card"><h2 data-i18n="conflicts"></h2><div id="conflicts"></div>
    <h2 style="margin-top:22px" data-i18n="phases"></h2><div id="phases"></div>
  </section>
</div>
<footer data-i18n="footer"></footer>
</div>
<script>
const I18N = {
en:{
title:"Season Calendar Planner",
slogan:"Peaks, breaks and key dates on one season wheel",
wheel:"SEASON WHEEL",
weeks:"weeks",
balance:"Balance",
peaks:"Peaks",
breaks:"Breaks",
keydates:"Key dates",
nextkey:"Next key date",
indays:"in {d} days",
today:"today",
ago:"{d} days ago",
events:"Key dates",
add:"Add event",
name:"Name",
date:"Date",
type:"Type",
intensity:"Intensity (1–10)",
recalc:"Recalculate",
reset:"Reset demo",
conflicts:"Conflicts",
noconflicts:"No spacing conflicts — the calendar breathes.",
recommendations:"Recommendations",
phases:"Phases",
maxload:"Max weekly load",
avgload:"Average weekly load",
longestgap:"Longest stretch without a break",
days:"days",
week:"Week",
load:"load",
phase_base:"base",
phase_build:"build",
phase_taper:"taper",
phase_peak:"peak",
phase_recovery:"recovery",
phase_break:"break",
type_peak:"peak",
type_break:"break",
type_key:"key date",
type_competition:"competition",
type_training:"training",
rec_add_break:"Insert a real break: the longest stretch without one is too long.",
rec_space_peaks:"Peaks closer than 21 days compete with each other — space them out.",
rec_rebuild_after_break:"A peak lands right after a break: rebuild for at least two weeks first.",
rec_split_same_day:"Two important events share a day — split them.",
rec_taper_before_peak:"Taper the week before each peak: cut volume, keep sharpness.",
rec_recovery_after_peak:"Protect the week after each peak for recovery.",
rec_plan_key_dates:"Add key dates (deadlines, selections, reviews) so nothing sneaks up.",
rec_reduce_load:"One week carries too much planned load — spread it out.",
rec_balanced:"Spacing looks balanced: peaks, breaks and load are in rhythm.",
conf_same_day:"same day",
conf_peaks_too_close:"peaks too close",
conf_peak_after_break:"peak right after break",
footer:"Local and private · 127.0.0.1:17960 · zero dependencies · fictional demo data",
error:"Could not calculate: "
},
pt:{
title:"Planejador de Temporada",
slogan:"Picos, pausas e datas-chave numa roda da temporada",
wheel:"RODA DA TEMPORADA",
weeks:"semanas",
balance:"Equilíbrio",
peaks:"Picos",
breaks:"Pausas",
keydates:"Datas-chave",
nextkey:"Próxima data-chave",
indays:"em {d} dias",
today:"hoje",
ago:"há {d} dias",
events:"Datas-chave",
add:"Adicionar evento",
name:"Nome",
date:"Data",
type:"Tipo",
intensity:"Intensidade (1–10)",
recalc:"Recalcular",
reset:"Restaurar demo",
conflicts:"Conflitos",
noconflicts:"Sem conflitos de espaçamento — o calendário respira.",
recommendations:"Recomendações",
phases:"Fases",
maxload:"Carga semanal máxima",
avgload:"Carga semanal média",
longestgap:"Maior trecho sem pausa",
days:"dias",
week:"Semana",
load:"carga",
phase_base:"base",
phase_build:"construção",
phase_taper:"redução",
phase_peak:"pico",
phase_recovery:"recuperação",
phase_break:"pausa",
type_peak:"pico",
type_break:"pausa",
type_key:"data-chave",
type_competition:"competição",
type_training:"treino",
rec_add_break:"Insira uma pausa de verdade: o maior trecho sem pausa está longo demais.",
rec_space_peaks:"Picos a menos de 21 dias competem entre si — espace-os.",
rec_rebuild_after_break:"Um pico cai logo após a pausa: reconstrua por ao menos duas semanas antes.",
rec_split_same_day:"Dois eventos importantes no mesmo dia — separe-os.",
rec_taper_before_peak:"Reduza na semana anterior a cada pico: menos volume, mesma afiação.",
rec_recovery_after_peak:"Proteja a semana após cada pico para recuperação.",
rec_plan_key_dates:"Adicione datas-chave (prazos, seleções, revisões) para nada surpreender.",
rec_reduce_load:"Uma semana concentra carga demais — distribua.",
rec_balanced:"O espaçamento está equilibrado: picos, pausas e carga em ritmo.",
conf_same_day:"mesmo dia",
conf_peaks_too_close:"picos próximos demais",
conf_peak_after_break:"pico logo após a pausa",
footer:"Local e privado · 127.0.0.1:17960 · zero dependências · dados fictícios de demonstração",
error:"Não foi possível calcular: "
},
es:{
title:"Planificador de Temporada",
slogan:"Picos, descansos y fechas clave en una rueda de temporada",
wheel:"RUEDA DE TEMPORADA",
weeks:"semanas",
balance:"Equilibrio",
peaks:"Picos",
breaks:"Descansos",
keydates:"Fechas clave",
nextkey:"Próxima fecha clave",
indays:"en {d} días",
today:"hoy",
ago:"hace {d} días",
events:"Fechas clave",
add:"Añadir evento",
name:"Nombre",
date:"Fecha",
type:"Tipo",
intensity:"Intensidad (1–10)",
recalc:"Recalcular",
reset:"Restablecer demo",
conflicts:"Conflictos",
noconflicts:"Sin conflictos de espaciado: el calendario respira.",
recommendations:"Recomendaciones",
phases:"Fases",
maxload:"Carga semanal máxima",
avgload:"Carga semanal media",
longestgap:"Tramo más largo sin descanso",
days:"días",
week:"Semana",
load:"carga",
phase_base:"base",
phase_build:"construcción",
phase_taper:"reducción",
phase_peak:"pico",
phase_recovery:"recuperación",
phase_break:"descanso",
type_peak:"pico",
type_break:"descanso",
type_key:"fecha clave",
type_competition:"competición",
type_training:"entrenamiento",
rec_add_break:"Inserta un descanso real: el tramo más largo sin uno es demasiado largo.",
rec_space_peaks:"Picos a menos de 21 días compiten entre sí: sepáralos.",
rec_rebuild_after_break:"Un pico cae justo tras un descanso: reconstruye al menos dos semanas antes.",
rec_split_same_day:"Dos eventos importantes el mismo día: sepáralos.",
rec_taper_before_peak:"Reduce la semana previa a cada pico: menos volumen, misma chispa.",
rec_recovery_after_peak:"Protege la semana posterior a cada pico para recuperar.",
rec_plan_key_dates:"Añade fechas clave (plazos, selecciones, revisiones) para que nada sorprenda.",
rec_reduce_load:"Una semana concentra demasiada carga: repártela.",
rec_balanced:"El espaciado está equilibrado: picos, descansos y carga en ritmo.",
conf_same_day:"mismo día",
conf_peaks_too_close:"picos demasiado cerca",
conf_peak_after_break:"pico justo tras el descanso",
footer:"Local y privado · 127.0.0.1:17960 · cero dependencias · datos ficticios de demostración",
error:"No se pudo calcular: "
}};
const COLORS={base:"#38bdf8",build:"#fb923c",taper:"#facc15",peak:"#f87171",recovery:"#a78bfa",break:"#4ade80"};
let lang=localStorage.getItem("ara1796-lang")||"en";
let report=null;
function t(k){return I18N[lang][k]||k}
function rel(d){if(d===0)return t("today");if(d>0)return t("indays").replace("{d}",d);return t("ago").replace("{d}",-d)}
function wheel(r){
  const cx=260,cy=260,R=225,r0=128;let s='<svg viewBox="0 0 520 520" width="100%" role="img">';
  r.week_plan.forEach(function(wk,i){
    const a0=-Math.PI/2+i*2*Math.PI/r.weeks,a1=-Math.PI/2+(i+0.92)*2*Math.PI/r.weeks;
    const rr=r0+ (R-r0)*Math.min(1,0.25+wk.load/30);
    const p=function(a,rad){return (cx+Math.cos(a)*rad).toFixed(1)+","+(cy+Math.sin(a)*rad).toFixed(1)};
    s+='<path d="M'+p(a0,r0)+" L"+p(a0,rr)+" A"+rr+","+rr+" 0 0 1 "+p(a1,rr)+" L"+p(a1,r0)+" A"+r0+","+r0+" 0 0 0 "+p(a0,r0)+' Z" fill="'+COLORS[wk.phase]+'" opacity="0.92"><title>'+t("week")+" "+wk.index+" · "+t("phase_"+wk.phase)+" · "+t("load")+" "+wk.load+"</title></path>";
  });
  s+='<circle cx="'+cx+'" cy="'+cy+'" r="'+(r0-8)+'" fill="rgba(0,0,0,.35)" stroke="rgba(251,146,60,.4)"/>';
  s+='<text x="'+cx+'" y="'+(cy-6)+'" text-anchor="middle" fill="#f5ede4" font-size="54" font-weight="800">'+r.weeks+'</text>';
  s+='<text x="'+cx+'" y="'+(cy+26)+'" text-anchor="middle" fill="#c9b8a6" font-size="17">'+t("weeks")+"</text>";
  s+='<text x="'+cx+'" y="'+(cy+52)+'" text-anchor="middle" fill="#fb923c" font-size="14">'+r.start+" → "+r.end+"</text></svg>";
  return s;
}
function render(){
  if(!report)return;const r=report;
  document.getElementById("wheel").innerHTML=wheel(r);
  document.getElementById("legend").innerHTML=Object.keys(COLORS).map(function(p){
    return '<span><i style="background:'+COLORS[p]+'"></i>'+t("phase_"+p)+"</span>"}).join("");
  document.getElementById("pills").innerHTML=
    '<span class="pill">'+r.athlete+"</span>"+
    '<span class="pill">'+r.start+" → "+r.end+"</span>"+
    (r.next_key?'<span class="pill">'+t("nextkey")+": <b>"+r.next_key.name+"</b> · "+rel(r.next_key.days_from_reference)+"</span>":"");
  document.getElementById("balance").innerHTML=r.stats.balance_score+"<small>/100</small>";
  const st=[[r.stats.peaks,t("peaks")],[r.stats.breaks,t("breaks")],[r.stats.key_dates,t("keydates")],
    [r.stats.max_week_load,t("maxload")+" ("+t("week")+" "+r.stats.max_week+")"],
    [r.stats.avg_week_load,t("avgload")],[r.stats.longest_gap_days+" "+t("days"),t("longestgap")]];
  document.getElementById("stats").innerHTML=st.map(function(x){
    return '<div class="stat"><div class="v">'+x[0]+'</div><div class="l">'+x[1]+"</div></div>"}).join("");
  document.getElementById("recs").innerHTML=r.recommendations.map(function(c){return "<li>"+t("rec_"+c)+"</li>"}).join("");
  document.getElementById("events").innerHTML=r.events.map(function(e){
    return '<div class="ev"><span class="tag" style="background:'+(COLORS[e.type==="competition"?"build":e.type==="key"?"taper":e.type==="training"?"base":e.type])+'">'+t("type_"+e.type)+"</span><b>"+e.name+'</b><span class="when">'+e.date+" · "+t("week")+" "+e.week+" · "+rel(e.days_from_reference)+"</span></div>"}).join("");
  document.getElementById("conflicts").innerHTML=r.conflicts.length?
    "<ul>"+r.conflicts.map(function(c){return "<li><b>"+t("conf_"+c.code)+"</b>: "+c.a+" × "+c.b+" ("+c.days+" "+t("days")+")</li>"}).join("")+"</ul>":
    "<p>"+t("noconflicts")+"</p>";
  document.getElementById("phases").innerHTML=r.phases.map(function(p){
    return '<div class="ev"><span class="tag" style="background:'+COLORS[p.phase]+'">'+t("phase_"+p.phase)+'</span><span class="when">'+p.weeks+" "+t("weeks")+"</span></div>"}).join("");
  document.querySelectorAll("#f-type option").forEach(function(o){o.textContent=t("type_"+o.value)});
}
function applyLang(l){
  lang=l;localStorage.setItem("ara1796-lang",l);document.documentElement.lang=l==="pt"?"pt-BR":l;
  document.querySelectorAll("[data-i18n]").forEach(function(el){el.textContent=t(el.dataset.i18n)});
  document.querySelectorAll(".langs button").forEach(function(b){b.classList.toggle("on",b.dataset.lang===l)});
  render();
}
document.querySelectorAll(".langs button").forEach(function(b){b.addEventListener("click",function(){applyLang(b.dataset.lang)})});
function loadDemo(){fetch("/api/demo").then(function(x){return x.json()}).then(function(r){report=r;document.getElementById("err").textContent="";render()})}
document.getElementById("addbtn").addEventListener("click",function(){
  const name=document.getElementById("f-name").value.trim(),date=document.getElementById("f-date").value;
  if(!name||!date||!report)return;
  const input=JSON.parse(JSON.stringify(report.input));
  input.events.push({name:name,date:date,type:document.getElementById("f-type").value,
    intensity:parseInt(document.getElementById("f-int").value,10)||5});
  fetch("/api/plan",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(input)})
    .then(function(x){return x.json().then(function(j){return{ok:x.ok,j:j}})})
    .then(function(res){if(res.ok){report=res.j;document.getElementById("err").textContent="";render()}
      else document.getElementById("err").textContent=t("error")+(res.j.error||"")});
});
document.getElementById("resetbtn").addEventListener("click",loadDemo);
applyLang(lang);loadDemo();
</script>
</body>
</html>
`
