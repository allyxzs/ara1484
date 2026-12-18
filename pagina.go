package main

// Trilingual web page (EN default, PT, ES).
const pageHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title data-i18n="title"></title>
<style>
*{box-sizing:border-box} body{margin:0;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;background:radial-gradient(1100px 600px at 85% -10%,#a3e63533,transparent),radial-gradient(900px 500px at -10% 110%,#22d3ee2b,transparent),#07090f;color:#eef1f8}
.wrap{max-width:1180px;margin:0 auto;padding:22px 18px 48px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:14px;align-items:center;flex-wrap:wrap}
.logo{width:54px;height:54px;border-radius:16px;background:linear-gradient(135deg,#a3e635,#22d3ee);display:grid;place-items:center;font-weight:900;color:#0b0d14;font-size:15px;box-shadow:0 10px 34px #a3e63555}
h1{margin:0;font-size:clamp(24px,4vw,38px);letter-spacing:-.02em}
.sub{color:#a7aec4;margin-top:3px;max-width:640px}
.pills{display:flex;gap:8px;flex-wrap:wrap}
.pill{border:1px solid #ffffff2a;background:#ffffff10;color:#dfe5f2;border-radius:999px;padding:7px 14px;cursor:pointer;font-weight:700}
.pill.on{background:#a3e635;color:#0b0d14;border-color:#a3e635}
.hero{margin-top:20px;border:1px solid #ffffff1f;background:linear-gradient(160deg,#ffffff14,#ffffff05);backdrop-filter:blur(14px);border-radius:26px;padding:20px;overflow:hidden}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(230px,1fr));gap:14px;margin-top:16px}
.card{border:1px solid #ffffff1c;background:#ffffff0a;border-radius:20px;padding:16px;backdrop-filter:blur(10px)}
.big{font-size:clamp(30px,4.4vw,46px);font-weight:900;letter-spacing:-.03em;color:#a3e635}
.lbl{color:#a7aec4;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
label{display:block;color:#c6cce0;font-size:13px;margin:10px 0 4px}
input,select{width:100%;background:#0c0f18;border:1px solid #ffffff26;color:#eef1f8;border-radius:12px;padding:10px 12px;font-size:15px}
button.act{margin-top:14px;background:linear-gradient(135deg,#a3e635,#22d3ee);border:0;color:#0b0d14;font-weight:900;border-radius:999px;padding:12px 22px;cursor:pointer;font-size:15px}
.bar{height:10px;border-radius:99px;background:#ffffff17;overflow:hidden} .bar i{display:block;height:100%;background:linear-gradient(90deg,#22d3ee,#a3e635);border-radius:99px}
table{width:100%;border-collapse:collapse;font-size:14px} th,td{text-align:left;padding:8px 6px;border-bottom:1px solid #ffffff14;overflow-wrap:anywhere}
.tag{display:inline-block;border:1px solid #a3e63588;color:#a3e635;border-radius:999px;padding:1px 9px;font-size:12px;font-weight:700}
footer{color:#8b93ab;font-size:13px;margin-top:26px}
@media(max-width:560px){.wrap{padding:16px 12px 36px} .hero{padding:14px}}
</style>
</head>
<body>
<div class="wrap">
<header>
<div class="brand"><div class="logo" id="logoTxt"></div><div><h1 data-i18n="title"></h1><div class="sub" data-i18n="subtitle"></div></div></div>
<nav class="pills" aria-label="Language">
<button class="pill" data-lang="en">EN</button><button class="pill" data-lang="pt">PT</button><button class="pill" data-lang="es">ES</button>
</nav>
</header>
<section class="hero">
<svg viewBox="0 0 1000 280" style="width:100%;height:auto;display:block" role="img" aria-label="Mountain dome skyline">
<defs><linearGradient id="sky" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#0b1220"/><stop offset="1" stop-color="#13251a"/></linearGradient></defs>
<rect width="1000" height="280" rx="18" fill="url(#sky)"/>
<circle cx="880" cy="52" r="26" fill="#fef9c3"/><circle cx="120" cy="44" r="3" fill="#fff"/><circle cx="300" cy="70" r="2.5" fill="#fff"/><circle cx="560" cy="38" r="3" fill="#fff"/><circle cx="720" cy="84" r="2.5" fill="#fff"/>
<path d="M0 280 L170 130 L300 220 L470 90 L640 215 L790 120 L1000 230 L1000 280 Z" fill="#101c12"/>
<g><path d="M425 96 A45 45 0 0 1 515 96 Z" fill="#a3e635"/><rect x="425" y="96" width="90" height="26" fill="#e7f5d0"/><path d="M470 58 L545 8" stroke="#fff" stroke-width="5" stroke-linecap="round"/></g>
<g><path d="M748 126 A36 36 0 0 1 820 126 Z" fill="#22d3ee"/><rect x="748" y="126" width="72" height="20" fill="#d9f6fd"/><path d="M784 96 L845 55" stroke="#fff" stroke-width="4" stroke-linecap="round"/></g>
<g><path d="M138 136 A32 32 0 0 1 202 136 Z" fill="#facc15"/><rect x="138" y="136" width="64" height="18" fill="#fef3c7"/></g>
</svg>
<div class="lbl" data-i18n="skyline"></div>
<div class="grid" id="stats"></div></section>
<section class="grid">
<div class="card"><label data-i18n="hemisphere"></label><select id="hemi"><option value="" data-i18n="all"></option><option value="N" data-i18n="north"></option><option value="S" data-i18n="south"></option></select>
<label data-i18n="search"></label><input id="q" type="text" placeholder="Chile, Mauna…">
<label data-i18n="minalt"></label><input id="minalt" type="number" value="0" min="0" step="100">
<button class="act" id="go" data-i18n="apply"></button></div>
</section>
<section class="grid" id="cards"></section>
<footer data-i18n="footer"></footer>
</div>
<script>
const I18N={"en": {"title": "Ground Observatories Atlas", "subtitle": "The great ground observatories of the world — mountain domes, altitude, seeing and clear nights, computed locally.", "hemisphere": "Hemisphere", "all": "All", "north": "Northern", "south": "Southern", "search": "Search name or country", "minalt": "Min. altitude (m)", "apply": "Filter observatories", "skyline": "Mountain dome skyline", "total": "Observatories", "highest": "Highest site", "clearest": "Most clear nights", "bestseeing": "Best seeing", "footer": "ARA 1484 · local-first · catalogue snapshot 2026-12-18, site conditions vary by season · 127.0.0.1:14840", "altitude": "Altitude", "aperture": "Largest telescope", "seeing": "Seeing", "clearnights": "Clear nights/yr", "score": "Site score", "country": "Country"}, "pt": {"title": "Atlas de Observatórios Terrestres", "subtitle": "Os grandes observatórios terrestres do mundo — cúpulas na montanha, altitude, seeing e noites limpas, calculado localmente.", "hemisphere": "Hemisfério", "all": "Todos", "north": "Norte", "south": "Sul", "search": "Buscar nome ou país", "minalt": "Altitude mín. (m)", "apply": "Filtrar observatórios", "skyline": "Silhueta de cúpulas na montanha", "total": "Observatórios", "highest": "Local mais alto", "clearest": "Mais noites limpas", "bestseeing": "Melhor seeing", "footer": "ARA 1484 · local e privado · catálogo de 2026-12-18, condições variam por estação · 127.0.0.1:14840", "altitude": "Altitude", "aperture": "Maior telescópio", "seeing": "Seeing", "clearnights": "Noites limpas/ano", "score": "Nota do local", "country": "País"}, "es": {"title": "Atlas de Observatorios Terrestres", "subtitle": "Los grandes observatorios terrestres del mundo — cúpulas en la montaña, altitud, seeing y noches despejadas, calculado localmente.", "hemisphere": "Hemisferio", "all": "Todos", "north": "Norte", "south": "Sur", "search": "Buscar nombre o país", "minalt": "Altitud mín. (m)", "apply": "Filtrar observatorios", "skyline": "Silueta de cúpulas en la montaña", "total": "Observatorios", "highest": "Sitio más alto", "clearest": "Más noches despejadas", "bestseeing": "Mejor seeing", "footer": "ARA 1484 · local y privado · catálogo del 2026-12-18, las condiciones varían por estación · 127.0.0.1:14840", "altitude": "Altitud", "aperture": "Mayor telescopio", "seeing": "Seeing", "clearnights": "Noches despejadas/año", "score": "Nota del sitio", "country": "País"}};
let lang=localStorage.getItem('ara-lang')||'en'; if(!I18N[lang])lang='en';
function t(k){return I18N[lang][k]||I18N.en[k]||k}
function applyLang(){
 document.documentElement.lang=lang==='pt'?'pt-BR':lang;
 document.querySelectorAll('[data-i18n]').forEach(e=>{e.textContent=t(e.dataset.i18n)});
 document.querySelectorAll('[data-lang]').forEach(b=>b.classList.toggle('on',b.dataset.lang===lang));
 localStorage.setItem('ara-lang',lang);
 if(window.onLang)window.onLang();
}
document.querySelectorAll('[data-lang]').forEach(b=>b.addEventListener('click',()=>{lang=b.dataset.lang;applyLang()}));
document.getElementById('logoTxt').textContent='1484';
let last=null;
async function load(){
 const body={hemisphere:document.getElementById('hemi').value,query:document.getElementById('q').value,min_altitude:+document.getElementById('minalt').value};
 const r=await fetch('/api/filter',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
 last=await r.json(); render();
}
function render(){
 if(!last)return;
 const s=document.getElementById('stats'); s.innerHTML='';
 [[last.stats.total,t('total')],[last.stats.highest_m+' m',t('highest')],[last.stats.most_clear_nights,t('clearest')],[last.stats.best_seeing_arcsec+'″',t('bestseeing')]].forEach(p=>{
  const d=document.createElement('div');d.className='card';d.innerHTML='<div class="big">'+p[0]+'</div><div class="lbl">'+p[1]+'</div>';s.appendChild(d)});
 const c=document.getElementById('cards'); c.innerHTML='';
 last.observatories.forEach(x=>{
  const d=document.createElement('div');d.className='card';
  d.innerHTML='<div style="display:flex;justify-content:space-between;gap:8px;flex-wrap:wrap"><strong style="font-size:20px">'+x.name+'</strong><span class="tag">'+(x.hemisphere==='N'?t('north'):t('south'))+'</span></div>'
  +'<div class="big">'+x.altitude_m+' m</div><div class="lbl">'+t('altitude')+' · '+x.country+'</div>'
  +'<p>'+(x.highlight[lang]||x.highlight.en)+'</p>'
  +'<div>'+t('aperture')+' <strong>'+x.largest_m+' m</strong> · '+t('seeing')+' <strong>'+x.seeing_arcsec+'″</strong></div>'
  +'<div>'+t('clearnights')+' <strong>'+x.clear_nights+'</strong> · '+t('score')+' <strong>'+x.score.toFixed(1)+'</strong></div>'
  +'<div class="bar"><i style="width:'+Math.min(100,x.score)+'%"></i></div>';
  c.appendChild(d)});
}
window.onLang=render;
document.getElementById('go').addEventListener('click',load);
load();
applyLang();
</script>
</body>
</html>
`
