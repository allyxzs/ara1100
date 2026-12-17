package main

// Trilingual night page for ARA 1100 (EN default, PT, ES), indigo #818cf8.
const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1100 — Healthy Sleep Companion</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 85% -10%,rgba(129,140,248,.35),transparent),radial-gradient(700px 500px at -10% 110%,rgba(67,56,202,.35),transparent),#0b0e24;color:#e0e7ff}
.wrap{max-width:1160px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.15);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 15px;background:transparent;color:#c7d2fe;font-weight:700;cursor:pointer}
.pill button.on{background:#818cf8;color:#111133}
h1{font-size:clamp(30px,5vw,54px);margin:20px 0 4px}.moon{color:#818cf8}
.sub{color:#a5b4fc;max-width:760px;line-height:1.55}
.warn{border:1px solid rgba(251,191,36,.55);background:rgba(251,191,36,.1);border-radius:20px;padding:15px 18px;line-height:1.55;margin-top:16px}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin:20px 0}
.stat{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.13);border-radius:24px;padding:18px;backdrop-filter:blur(14px)}
.stat b{font-size:42px;display:block;line-height:1.05}.stat span{color:#a5b4fc;font-size:13px;text-transform:uppercase;letter-spacing:.07em}
.card{background:rgba(255,255,255,.055);border:1px solid rgba(255,255,255,.13);border-radius:28px;padding:20px;backdrop-filter:blur(14px);margin-top:18px}
.night{display:grid;grid-template-columns:92px 1fr 118px;gap:12px;align-items:center;padding:10px 0;border-bottom:1px solid rgba(255,255,255,.08)}
.bar{height:20px;border-radius:99px;background:rgba(255,255,255,.1);overflow:hidden;position:relative}
.bar i{display:block;height:100%;background:linear-gradient(90deg,#6366f1,#818cf8);border-radius:99px}
.form{display:flex;flex-wrap:wrap;gap:12px;align-items:end}
label{display:flex;flex-direction:column;gap:6px;font-size:13px;color:#a5b4fc;font-weight:700}
input{border-radius:14px;border:1px solid rgba(255,255,255,.22);background:rgba(0,0,0,.35);color:#e0e7ff;padding:11px 13px;font-size:16px}
.btn{border:0;border-radius:999px;padding:13px 24px;font-weight:800;background:#818cf8;color:#111133;cursor:pointer}
.tips li{line-height:1.6}.note{color:#8b93c9;font-size:14px;line-height:1.55;margin-top:16px}
@media(max-width:560px){.night{grid-template-columns:76px 1fr 96px}}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1100</strong></div>
<nav class="pill"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1><span class="moon">☾</span> <span data-i18n="title"></span></h1><p class="sub" data-i18n="subtitle"></p>
<p class="warn" data-i18n="disclaimer"></p>
<section class="stats">
<div class="stat"><b id="st-avg">–</b><span data-i18n="avg"></span></div>
<div class="stat"><b id="st-cons">–</b><span data-i18n="consistency"></span></div>
<div class="stat"><b id="st-bed">–</b><span data-i18n="meanbed"></span></div>
<div class="stat"><b id="st-wake">–</b><span data-i18n="meanwake"></span></div>
<div class="stat"><b id="st-debt">–</b><span data-i18n="debt"></span></div>
</section>
<section class="card"><h2 data-i18n="log"></h2><div id="nights"></div></section>
<section class="card"><h2 data-i18n="add"></h2>
<div class="form">
<label><span data-i18n="fbed"></span><input id="in-bed" type="time" value="23:15"></label>
<label><span data-i18n="fwake"></span><input id="in-wake" type="time" value="07:00"></label>
<label><span data-i18n="fquality"></span><input id="in-q" type="number" min="1" max="5" step="1" value="4"></label>
<label><span data-i18n="fawake"></span><input id="in-aw" type="number" min="0" max="20" step="1" value="1"></label>
<label><span data-i18n="fscreen"></span><input id="in-sc" type="number" min="0" max="300" step="5" value="20"></label>
<button class="btn" id="addbtn" data-i18n="addbtn"></button>
</div><p class="note" id="msg"></p></section>
<section class="card"><h2 data-i18n="tips"></h2><ul class="tips" id="tips"></ul></section>
<p class="note" data-i18n="limits"></p></div>
<script>
const I18N={
en:{title:"Healthy Sleep Companion",subtitle:"A quiet night log: bedtime, wake time, duration, self-rated quality and routine consistency — with gentle, general sleep-hygiene tips. Private and offline.",disclaimer:"Health note: this is a general wellness log, not medical advice. It does not diagnose or treat sleep disorders and does not replace a health professional. If you snore heavily, stop breathing at night, or feel excessive daytime sleepiness, please see a doctor.",avg:"avg duration (h)",consistency:"consistency /100",meanbed:"mean bedtime",meanwake:"mean wake",debt:"sleep debt (h)",log:"Sleep log — last nights",add:"Add a night",fbed:"Bedtime",fwake:"Wake time",fquality:"Quality 1–5",fawake:"Awakenings",fscreen:"Screen min before bed",addbtn:"Add night",tips:"General tips for your routine",limits:"Honest limits: scores are illustrative, based only on what you type here. Nothing leaves this machine (127.0.0.1, no telemetry). General information only — not a diagnosis.",ok:"Night added and summary updated.",err:"Please check the times and quality (1–5).",score:"score",tip_short:"Your average is below your target: try moving bedtime 15 minutes earlier for a week.",tip_irregular:"Bedtimes vary a lot: a steadier schedule (even on weekends) usually helps quality.",tip_screen:"Screens in the last hour are frequent: try dimming lights and putting the phone away 30–60 minutes before bed.",tip_caffeine:"Caffeine close to bedtime appeared: many people sleep better keeping caffeine to the morning.",tip_awakenings:"Some nights had 3+ awakenings: keep the room cool, dark and quiet, and note possible causes.",tip_quality:"Self-rated quality is low: review light, noise, temperature and evening routine; persistent poor sleep deserves professional care.",tip_good:"Your routine looks steady — keep the regular schedule and morning daylight."},
pt:{title:"Companheiro de Sono Saudável",subtitle:"Um registro noturno tranquilo: horário de dormir e acordar, duração, qualidade autoavaliada e consistência da rotina — com dicas gerais e gentis de higiene do sono. Privado e offline.",disclaimer:"Ressalva de saúde: isto é um registro geral de bem-estar, não orientação médica. Não diagnostica nem trata distúrbios do sono e não substitui um profissional de saúde. Se você ronca muito, para de respirar à noite ou sente sonolência excessiva de dia, procure um médico.",avg:"duração média (h)",consistency:"consistência /100",meanbed:"dormir (média)",meanwake:"acordar (média)",debt:"dívida de sono (h)",log:"Registro de sono — últimas noites",add:"Adicionar uma noite",fbed:"Dormiu às",fwake:"Acordou às",fquality:"Qualidade 1–5",fawake:"Despertares",fscreen:"Tela (min) antes de dormir",addbtn:"Adicionar noite",tips:"Dicas gerais para a sua rotina",limits:"Limites honestos: as notas são ilustrativas, baseadas só no que você digita aqui. Nada sai desta máquina (127.0.0.1, sem telemetria). Informação geral apenas — não é diagnóstico.",ok:"Noite adicionada e resumo atualizado.",err:"Confira os horários e a qualidade (1–5).",score:"nota",tip_short:"Sua média está abaixo da meta: tente dormir 15 minutos mais cedo por uma semana.",tip_irregular:"Os horários de dormir variam muito: uma rotina mais estável (também no fim de semana) costuma ajudar a qualidade.",tip_screen:"Telas na última hora são frequentes: tente reduzir a luz e deixar o celular de lado 30–60 minutos antes de dormir.",tip_caffeine:"Apareceu cafeína perto da hora de dormir: muita gente dorme melhor deixando a cafeína para a manhã.",tip_awakenings:"Algumas noites tiveram 3+ despertares: mantenha o quarto fresco, escuro e silencioso e anote possíveis causas.",tip_quality:"A qualidade autoavaliada está baixa: revise luz, ruído, temperatura e rotina da noite; sono ruim persistente merece cuidado profissional.",tip_good:"Sua rotina parece estável — mantenha o horário regular e a luz do dia pela manhã."},
es:{title:"Compañero de Sueño Saludable",subtitle:"Un registro nocturno tranquilo: hora de dormir y despertar, duración, calidad autoevaluada y consistencia de la rutina — con consejos generales y amables de higiene del sueño. Privado y sin conexión.",disclaimer:"Nota de salud: esto es un registro general de bienestar, no consejo médico. No diagnostica ni trata trastornos del sueño y no sustituye a un profesional de salud. Si roncas mucho, dejas de respirar de noche o sientes somnolencia excesiva de día, consulta a un médico.",avg:"duración media (h)",consistency:"consistencia /100",meanbed:"dormir (media)",meanwake:"despertar (media)",debt:"deuda de sueño (h)",log:"Registro de sueño — últimas noches",add:"Añadir una noche",fbed:"Se durmió a las",fwake:"Despertó a las",fquality:"Calidad 1–5",fawake:"Despertares",fscreen:"Pantalla (min) antes de dormir",addbtn:"Añadir noche",tips:"Consejos generales para tu rutina",limits:"Límites honestos: las notas son ilustrativas, basadas solo en lo que escribes aquí. Nada sale de esta máquina (127.0.0.1, sin telemetría). Información general solamente — no es un diagnóstico.",ok:"Noche añadida y resumen actualizado.",err:"Revisa los horarios y la calidad (1–5).",score:"nota",tip_short:"Tu media está por debajo de la meta: prueba dormir 15 minutos antes durante una semana.",tip_irregular:"Los horarios de dormir varían mucho: una rutina más estable (también el fin de semana) suele ayudar a la calidad.",tip_screen:"Las pantallas en la última hora son frecuentes: prueba bajar la luz y dejar el móvil 30–60 minutos antes de dormir.",tip_caffeine:"Apareció cafeína cerca de la hora de dormir: mucha gente duerme mejor dejando la cafeína para la mañana.",tip_awakenings:"Algunas noches tuvieron 3+ despertares: mantén el cuarto fresco, oscuro y silencioso y anota posibles causas.",tip_quality:"La calidad autoevaluada es baja: revisa luz, ruido, temperatura y rutina nocturna; el mal sueño persistente merece atención profesional.",tip_good:"Tu rutina parece estable — mantén el horario regular y la luz del día por la mañana."}};
let lang=localStorage.getItem("ara1100-lang")||"en"; if(!I18N[lang])lang="en";
let entries=null,data=null;
function render(){ if(!data)return; const t=I18N[lang];
 document.getElementById("st-avg").textContent=data.avg_duration_h.toFixed(2);
 document.getElementById("st-cons").textContent=data.consistency.toFixed(0);
 document.getElementById("st-bed").textContent=data.mean_bedtime;
 document.getElementById("st-wake").textContent=data.mean_wake;
 document.getElementById("st-debt").textContent=data.sleep_debt_h.toFixed(2);
 document.getElementById("nights").innerHTML=data.nights.map(n=>
  '<div class="night"><span>'+n.date.slice(5)+'<br><small>'+n.bedtime+' → '+n.wake+'</small></span><div class="bar"><i style="width:'+Math.min(100,n.duration_h/10*100)+'%"></i></div><span><strong>'+n.duration_h.toFixed(2)+' h</strong><br><small>★'+n.quality+' · '+t.score+' '+n.score.toFixed(0)+'</small></span></div>').join("");
 document.getElementById("tips").innerHTML=data.tips.map(k=>"<li>"+t[k]+"</li>").join("");}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 render();}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1100-lang",lang);apply();});
document.getElementById("addbtn").onclick=async()=>{
 const e={date:"2026-12-17",bedtime:document.getElementById("in-bed").value,wake:document.getElementById("in-wake").value,
  quality:+document.getElementById("in-q").value,awakenings:+document.getElementById("in-aw").value,
  screen_min:+document.getElementById("in-sc").value,caffeine_h:-1};
 try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},
   body:JSON.stringify({entries:entries.concat([e]),target_h:8})});
  if(!r.ok)throw 0; data=await r.json(); entries=entries.concat([e]); render();
  document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(_){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;
 entries=d.nights.map(n=>({date:n.date,bedtime:n.bedtime,wake:n.wake,quality:n.quality,awakenings:n.awakenings,screen_min:0,caffeine_h:-1}));
 apply();});
apply();
</script></body></html>
`
