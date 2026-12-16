package main

// PaginaHTML é a torre de controle: cabine envidraçada no topo, radar
// circular com varredura e blips dos workloads, painel de voos ao lado
// e a pista de pouso embaixo, onde entram os manifests.
func PaginaHTML() string {
	return `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 772 — Kubernetes Auditor · Torre de Controle</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:"Segoe UI",system-ui,sans-serif;background:#0a1a26;color:#d9f4ff}
.cabine{background:linear-gradient(180deg,#123043,#0d2739);border-bottom:6px solid #f5b301;padding:14px 22px;display:flex;justify-content:space-between;align-items:center;flex-wrap:wrap;gap:10px}
.cabine h1{margin:0;font-size:24px;letter-spacing:1px}.cabine h1 b{color:#f5b301}
.cabine p{margin:2px 0 0;color:#8fc3d9;font-size:13px}
.janelas{display:flex;gap:6px}.janelas i{width:44px;height:30px;background:#9fd8ef;clip-path:polygon(18% 0,100% 0,82% 100%,0 100%);opacity:.85}
main{display:grid;grid-template-columns:460px 1fr;gap:16px;padding:16px 22px;max-width:1280px;margin:auto}
@media(max-width:900px){main{grid-template-columns:1fr}}
.radarbox{background:#04141f;border:3px solid #1d4a63;border-radius:18px;padding:14px;text-align:center}
canvas{max-width:100%;height:auto}
.nota{font-size:40px;font-weight:800;color:#f5b301}.veredito{text-transform:uppercase;letter-spacing:2px;color:#8fc3d9;font-size:13px}
.painel{background:#0e2a3d;border:1px solid #1d4a63;border-radius:14px;padding:14px 18px}
.painel h2{margin:4px 0 10px;font-size:15px;letter-spacing:2px;color:#f5b301;text-transform:uppercase}
.voo{display:flex;justify-content:space-between;gap:8px;padding:7px 10px;background:#0a2133;border-left:6px solid #37d67a;border-radius:6px;margin-bottom:6px;font-family:monospace;font-size:13px}
.voo.media{border-color:#ffc400}.voo.alta{border-color:#ff7a1a}.voo.critica{border-color:#ff3b30}.voo.baixa{border-color:#7ee2a8}
.achado{font-size:13px;padding:6px 0;border-bottom:1px dashed #1d4a63}
.sev{font-weight:800;font-family:monospace}.critica{color:#ff6b61}.alta{color:#ff9a4d}.media{color:#ffd54d}.baixa{color:#7ee2a8}
.pista{max-width:1280px;margin:0 auto 22px;padding:0 22px}
.asfalto{background:#22282d;border-radius:12px;padding:16px 18px;position:relative}
.asfalto:before{content:"";position:absolute;left:0;right:0;top:50%;height:8px;background:repeating-linear-gradient(90deg,#fff 0 46px,transparent 46px 92px);opacity:.18}
.asfalto h2{margin:0 0 8px;font-size:15px;letter-spacing:2px;color:#fff;text-transform:uppercase;position:relative}
textarea{width:100%;height:150px;background:#10161b;color:#cfefff;border:1px solid #3a454e;border-radius:8px;padding:10px;font-family:monospace;font-size:12px;position:relative}
button{background:#f5b301;border:0;border-radius:8px;padding:10px 18px;font-weight:800;cursor:pointer;margin:10px 8px 0 0;position:relative}
button.sec{background:#1d4a63;color:#d9f4ff}
footer{text-align:center;color:#5f8aa0;font-size:12px;padding-bottom:18px}
</style></head><body>
<header class="cabine"><div><h1>🗼 ARA <b>772</b> — Kubernetes Auditor</h1>
<p>Torre de controle do cluster: segurança, custo e saúde dos manifests. Só localhost, nada sai da máquina.</p></div>
<div class="janelas"><i></i><i></i><i></i><i></i><i></i></div></header>
<main>
<section class="radarbox"><canvas id="radar" width="420" height="420"></canvas>
<div class="nota" id="nota">—</div><div class="veredito" id="veredito">aguardando contato</div>
<p id="resumo" style="color:#8fc3d9;font-size:13px"></p></section>
<section class="painel"><h2>✈ Painel de voos (workloads)</h2><div id="voos"></div>
<h2 style="margin-top:16px">📡 Ocorrências no radar</h2><div id="achados"></div></section>
</main>
<section class="pista"><div class="asfalto"><h2>🛬 Pista 09 — cole os manifests JSON</h2>
<textarea id="entrada" spellcheck="false" placeholder='[{"kind":"Deployment","metadata":{"name":"api"},"spec":{...}}]'></textarea>
<button id="auditar">Autorizar auditoria</button><button class="sec" id="demo">Voltar à demo</button>
<span id="erro" style="color:#ff9a4d"></span></div></section>
<footer>ARA 772 · 127.0.0.1:7720 · custo estimado é fictício (R$ 90/CPU-mês + R$ 18/GiB-mês sobre requests)</footer>
<script>
let blips=[],angulo=0;
const cores={ok:"#37d67a",baixa:"#7ee2a8",media:"#ffc400",alta:"#ff7a1a",critica:"#ff3b30"};
function pos(nome){let h=0;for(const c of nome)h=(h*31+c.charCodeAt(0))%9973;return{h:0.18+(h%70)/100,a:(h*137)%360*Math.PI/180}}
function desenhar(){const cv=document.getElementById("radar"),x=cv.getContext("2d"),c=210,R=198;
x.clearRect(0,0,420,420);x.fillStyle="#03170d";x.beginPath();x.arc(c,c,R,0,7);x.fill();
x.strokeStyle="#14532d";for(const r of[50,100,150,198]){x.beginPath();x.arc(c,c,r,0,7);x.stroke()}
x.beginPath();x.moveTo(c-R,c);x.lineTo(c+R,c);x.moveTo(c,c-R);x.lineTo(c,c+R);x.stroke();
const g=x.createConicGradient?null:null;
x.fillStyle="rgba(55,214,122,.20)";x.beginPath();x.moveTo(c,c);x.arc(c,c,R,angulo-0.55,angulo);x.closePath();x.fill();
x.strokeStyle="#37d67a";x.beginPath();x.moveTo(c,c);x.lineTo(c+R*Math.cos(angulo),c+R*Math.sin(angulo));x.stroke();
for(const b of blips){const px=c+R*b.h*Math.cos(b.a),py=c+R*b.h*Math.sin(b.a);
let d=((angulo-b.a)%(Math.PI*2)+Math.PI*2)%(Math.PI*2);const alfa=Math.max(.25,1-d/4);
x.globalAlpha=alfa;x.fillStyle=cores[b.pior]||"#fff";x.beginPath();x.arc(px,py,b.pior==="critica"?8:6,0,7);x.fill();
x.globalAlpha=1;x.fillStyle="#bfe9ff";x.font="11px monospace";x.fillText(b.nome,px+9,py+4)}
x.fillStyle="#37d67a";x.beginPath();x.arc(c,c,4,0,7);x.fill();
angulo+=0.012;requestAnimationFrame(desenhar)}
function mostrar(r){document.getElementById("nota").textContent=r.nota+"/100";
document.getElementById("veredito").textContent=r.veredito;
document.getElementById("resumo").textContent=r.recursos+" recursos · "+r.containers+" containers · saúde "+r.saude_pct+"% · custo fictício R$ "+r.custo_mes_estimado.toFixed(2)+"/mês";
blips=r.workloads.map(w=>({nome:w.nome,pior:w.pior_severidade,...pos(w.kind+"/"+w.nome)}));
document.getElementById("voos").innerHTML=r.workloads.map(w=>'<div class="voo '+w.pior_severidade+'"><span>✈ '+w.kind+"/"+w.nome+" · ns="+(w.namespace||"—")+" · x"+w.replicas+'</span><span>'+w.achados+" ocorr. · R$ "+w.custo_mes_estimado.toFixed(2)+"</span></div>").join("");
document.getElementById("achados").innerHTML=r.achados.length?r.achados.map(a=>'<div class="achado"><span class="sev '+a.severidade+'">['+a.severidade.toUpperCase()+"]</span> <b>"+a.recurso+"</b> "+a.regra+" — "+a.detalhe+"<br><span style='color:#8fc3d9'>→ "+a.correcao+"</span></div>").join(""):"<p>Nenhuma ocorrência. Céu limpo! ☀</p>"}
async function demo(){const r=await fetch("/api/demo");mostrar(await r.json())}
document.getElementById("demo").onclick=demo;
document.getElementById("auditar").onclick=async()=>{const v=document.getElementById("entrada").value;
const r=await fetch("/api/auditar",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({manifests:v})});
if(!r.ok){document.getElementById("erro").textContent=await r.text();return}
document.getElementById("erro").textContent="";mostrar(await r.json())};
desenhar();demo();
</script></body></html>`
}
