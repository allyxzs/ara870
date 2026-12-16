package main

// paginaHTML: a MPC — carcaça bege de sampler clássico, LCD verde,
// pads de borracha coloridos por track, knobs de BPM/swing, transporte.
// Áudio sintetizado no navegador (WebAudio); WAV vem do servidor local.
const paginaHTML = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 870 — Beatmaking</title>
<style>
*{box-sizing:border-box}body{margin:0;min-height:100vh;background:#241f1a;
background-image:repeating-linear-gradient(90deg,#241f1a 0 118px,#201b16 118px 120px);
font-family:Verdana,Geneva,sans-serif;display:flex;align-items:center;justify-content:center;padding:24px}
.mpc{background:linear-gradient(160deg,#d8cfc0,#b8ac97);border-radius:18px;padding:22px 26px 26px;
box-shadow:0 24px 50px #000c,inset 0 2px 0 #fff9,inset 0 -3px 0 #0003;max-width:960px;width:100%;color:#2b2519}
.topo{display:flex;justify-content:space-between;align-items:flex-end;gap:16px;flex-wrap:wrap}
.marca{font-weight:bold;letter-spacing:.14em;font-size:13px}.marca b{font-size:26px;letter-spacing:.02em}
.lcd{background:#9db37c;border:3px inset #6d7d55;border-radius:6px;padding:10px 14px;
font-family:"Courier New",monospace;font-weight:bold;color:#24300f;min-width:300px;box-shadow:inset 0 0 18px #0003}
.lcd small{display:block;font-weight:normal}
.controles{display:flex;gap:22px;align-items:center;margin:16px 0;flex-wrap:wrap}
.knob{text-align:center;font-size:11px;letter-spacing:.12em;font-weight:bold}
.knob input{width:150px;accent-color:#c8451b}
select,button{font:inherit;font-weight:bold;border-radius:8px;border:2px solid #2b2519;padding:9px 16px;cursor:pointer}
select{background:#efe7d6}
#play{background:#c8451b;color:#fff;box-shadow:0 4px 0 #7c2a0e}#play:active{transform:translateY(3px);box-shadow:0 1px 0 #7c2a0e}
#wav{background:#2b2519;color:#f4ead8}
.grade{display:grid;gap:7px;margin-top:6px}
.linha{display:grid;grid-template-columns:86px repeat(16,1fr);gap:7px;align-items:center}
.rotulo{font-size:12px;font-weight:bold;letter-spacing:.08em;text-align:right;padding-right:4px}
.pad{aspect-ratio:1;border-radius:9px;border:none;cursor:pointer;background:#8f8471;
box-shadow:0 4px 0 #0006,inset 0 2px 3px #fff7;transition:transform .05s}
.pad.tempo{background:#7d7260}
.pad.on{box-shadow:0 4px 0 #0006,inset 0 2px 3px #fff9,0 0 14px currentColor}
.pad.agora{outline:3px solid #fff;outline-offset:1px;transform:scale(1.07)}
.rodape{margin-top:16px;font-size:12px;display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px}
</style></head><body>
<div class="mpc">
 <div class="topo">
  <div class="marca">ARA<b>870</b><br>BEATMAKING · MPC LOCAL</div>
  <div class="lcd" id="lcd">carregando pattern…<small>127.0.0.1:8700 · nada sai da sala</small></div>
 </div>
 <div class="controles">
  <label class="knob">GÊNERO<br><select id="genero"></select></label>
  <label class="knob">BPM <span id="bpmv"></span><br><input id="bpm" type="range" min="60" max="180" step="1"></label>
  <label class="knob">SWING <span id="swingv"></span><br><input id="swing" type="range" min="0" max="0.75" step="0.01"></label>
  <button id="play">▶ TOCAR</button>
  <button id="wav">⬇ WAV do loop</button>
 </div>
 <div class="grade" id="grade"></div>
 <div class="rodape"><span>Clique nos pads p/ ligar/desligar (clique de novo = ghost). O playhead anda com swing.</span>
 <span id="veredito"></span></div>
</div>
<script>
const CORES={kick:"#e4572e",snare:"#f2a03d",clap:"#f2a03d",hat:"#2ea8a0",ohat:"#7fd1c8",bass:"#7a4fa3"};
let presets=[],pat=null,tocando=false,passo=0,timer=null,ctx=null;
const $=id=>document.getElementById(id);
async function inicio(){
  presets=await (await fetch("/api/generos")).json();
  $("genero").innerHTML=presets.map(p=>'<option value="'+p.genero+'">'+p.genero+"</option>").join("");
  carregar(presets[0]);
}
function carregar(p){
  pat=JSON.parse(JSON.stringify(p));
  $("bpm").value=pat.bpm;$("swing").value=pat.swing;desenhar();
}
function desenhar(){
  $("bpmv").textContent=pat.bpm;$("swingv").textContent=Math.round(pat.swing*100)+"%";
  $("lcd").innerHTML=pat.nome+" · "+pat.genero+"<small>"+pat.bpm+" BPM · swing "+pat.swing.toFixed(2)+" · loop "+(60/pat.bpm*4).toFixed(2)+"s</small>";
  const g=$("grade");g.innerHTML="";
  pat.tracks.forEach((t,ti)=>{
    const linha=document.createElement("div");linha.className="linha";
    linha.innerHTML='<div class="rotulo">'+t.nome+"</div>";
    t.passos.forEach((v,i)=>{
      const b=document.createElement("button");
      b.className="pad"+(i%4===0?" tempo":"")+(v>0?" on":"");
      b.style.color=CORES[t.tipo];
      if(v>0)b.style.background=CORES[t.tipo],b.style.opacity=.45+.55*v/127;
      b.title=t.nome+" passo "+(i+1)+" vel "+v;
      b.onclick=()=>{t.passos[i]=v===0?110:(v>60?40:0);desenhar();analisar();};
      linha.appendChild(b);
    });
    g.appendChild(linha);
  });
}
async function analisar(){
  const a=await (await fetch("/api/analisar",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(pat)})).json();
  $("veredito").textContent=a.total_hits+" hits · "+a.veredito;
}
$("genero").onchange=e=>{carregar(presets.find(p=>p.genero===e.target.value));analisar();};
$("bpm").oninput=e=>{pat.bpm=+e.target.value;desenhar();};
$("swing").oninput=e=>{pat.swing=+e.target.value;desenhar();};
function som(tipo,vel,nota){
  const t=ctx.currentTime,g=ctx.createGain();g.gain.value=vel/127*.8;g.connect(ctx.destination);
  if(tipo==="kick"||tipo==="bass"){
    const o=ctx.createOscillator(),og=ctx.createGain();
    const f=tipo==="kick"?150:440*Math.pow(2,((nota||33)-69)/12);
    o.frequency.setValueAtTime(f,t);
    if(tipo==="kick")o.frequency.exponentialRampToValueAtTime(45,t+.12);
    og.gain.setValueAtTime(1,t);og.gain.exponentialRampToValueAtTime(.001,t+(tipo==="kick"?.3:.45));
    o.connect(og);og.connect(g);o.start(t);o.stop(t+.5);return;
  }
  const dur=tipo==="ohat"?.35:.18,buf=ctx.createBuffer(1,ctx.sampleRate*dur,ctx.sampleRate),d=buf.getChannelData(0);
  for(let i=0;i<d.length;i++)d[i]=(Math.random()*2-1)*Math.pow(1-i/d.length,tipo==="hat"?3:1.5);
  const s=ctx.createBufferSource();s.buffer=buf;
  const f=ctx.createBiquadFilter();f.type="highpass";f.frequency.value=tipo.includes("hat")?7000:1500;
  s.connect(f);f.connect(g);s.start(t);
}
function tick(){
  document.querySelectorAll(".pad.agora").forEach(e=>e.classList.remove("agora"));
  pat.tracks.forEach((t,ti)=>{
    const cel=$("grade").children[ti].children[passo+1];
    cel.classList.add("agora");
    if(t.passos[passo]>0)som(t.tipo,t.passos[passo],t.notas&&t.notas[passo]);
  });
  const durPasso=60/pat.bpm/4;
  const prox=(passo+1)%16;
  const espera=durPasso*(1+(prox%2?pat.swing:-pat.swing))*1000;
  passo=prox;
  timer=setTimeout(tick,espera);
}
$("play").onclick=()=>{
  if(tocando){clearTimeout(timer);tocando=false;$("play").textContent="▶ TOCAR";
    document.querySelectorAll(".pad.agora").forEach(e=>e.classList.remove("agora"));return;}
  ctx=ctx||new (window.AudioContext||window.webkitAudioContext)();
  tocando=true;passo=0;$("play").textContent="■ PARAR";tick();
};
$("wav").onclick=async()=>{
  const r=await fetch("/api/render",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(pat)});
  const a=document.createElement("a");a.href=URL.createObjectURL(await r.blob());
  a.download="ara870-"+pat.genero+".wav";a.click();
};
inicio().then(analisar);
</script></body></html>
`
