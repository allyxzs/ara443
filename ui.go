package main

// A interface é a própria forja: parede de pedra, bigorna, fole, brasas
// subindo e as peças do lote esfriando na bancada, cada uma com o número
// de série (a seed) estampado a martelo. Fontes do sistema, sem CDN.
const paginaForja = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 443 · Forja — dados de teste determinísticos</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; color:#f0e0c8; font-family: Georgia, "Times New Roman", serif;
    background:
      radial-gradient(900px 420px at 50% -80px, #5a2a12 0%, transparent 60%),
      repeating-linear-gradient(0deg, #241812 0 46px, #1c120c 46px 48px),
      repeating-linear-gradient(90deg, #251a13 0 118px, #1a110b 118px 121px),
      #1c120c; }
  .brasas { position:fixed; inset:0; pointer-events:none; overflow:hidden; }
  .brasa { position:absolute; bottom:-12px; border-radius:50%; background:#ffb347;
    box-shadow:0 0 8px 2px rgba(255,140,46,.75); animation:subir linear infinite; opacity:0; }
  @keyframes subir { 0%{transform:translateY(0) translateX(0);opacity:0}
    12%{opacity:.95} 100%{transform:translateY(-105vh) translateX(38px);opacity:0} }
  header { max-width:1060px; margin:0 auto; padding:30px 20px 6px; display:flex; gap:22px; align-items:flex-end; flex-wrap:wrap; }
  h1 { margin:0; font-size:44px; letter-spacing:.5px; color:#f7e8cd; text-shadow:0 2px 0 #000, 0 0 26px rgba(255,140,46,.35); }
  h1 .num { color:#ff8c2e; }
  .slogan { margin:4px 0 0; font-style:italic; font-size:19px; color:#d9b98a; }
  .selo { margin-left:auto; border:2px solid #8c6a3f; color:#e8cf9f; padding:8px 12px; border-radius:3px;
    font-family:ui-monospace, Menlo, Consolas, monospace; font-size:12.5px; background:rgba(20,12,7,.72);
    transform:rotate(-1.4deg); }
  main { max-width:1060px; margin:0 auto; padding:16px 20px 60px; }
  .bancada { display:grid; grid-template-columns: 1fr 300px; gap:20px; }
  @media (max-width:820px){ .bancada{grid-template-columns:1fr} }
  .placa { background:linear-gradient(180deg,#3a2a1c,#2c1f14); border:2px solid #120b06; border-radius:8px;
    box-shadow:inset 0 1px 0 #6b4e2e, 0 10px 28px rgba(0,0,0,.55); padding:16px 18px; position:relative; }
  .placa::before,.placa::after { content:""; position:absolute; width:11px; height:11px; border-radius:50%;
    background:radial-gradient(circle at 35% 30%, #d8c49a, #6e5636 70%); top:9px; }
  .placa::before{left:9px}.placa::after{right:9px}
  .placa h2 { margin:2px 0 10px; font-size:17px; letter-spacing:2.5px; text-transform:uppercase; color:#ffcf8a;
    font-family:ui-monospace, Menlo, Consolas, monospace; font-weight:600; }
  textarea { width:100%; min-height:252px; resize:vertical; background:#17100a; color:#f3ddba;
    border:1px solid #6b4e2e; border-radius:4px; padding:12px; font-family:ui-monospace, Menlo, Consolas, monospace;
    font-size:13px; line-height:1.5; }
  textarea:focus, input:focus { outline:2px solid #ff8c2e; outline-offset:1px; }
  .controles { display:flex; gap:12px; align-items:end; flex-wrap:wrap; margin-top:14px; }
  label { font-family:ui-monospace, Menlo, Consolas, monospace; font-size:12px; letter-spacing:1.5px;
    text-transform:uppercase; color:#d9b98a; display:block; margin-bottom:5px; }
  input[type=number] { width:130px; background:#17100a; color:#ffe9c4; border:1px solid #6b4e2e; border-radius:4px;
    padding:10px; font-family:ui-monospace, Menlo, Consolas, monospace; font-size:17px; }
  button { cursor:pointer; border:2px solid #120b06; border-radius:5px; padding:11px 18px; font-size:16px;
    font-family:Georgia, serif; font-weight:700; color:#2a1405;
    background:linear-gradient(180deg,#ffd23f,#ff8c2e 55%,#e85d1f);
    box-shadow:0 4px 0 #7a2d0c, 0 8px 18px rgba(0,0,0,.5); }
  button:active { transform:translateY(3px); box-shadow:0 1px 0 #7a2d0c; }
  button.frio { background:linear-gradient(180deg,#8d8578,#5d564b); color:#f3ead9; box-shadow:0 4px 0 #2e2a24, 0 8px 18px rgba(0,0,0,.5); }
  .fole { text-align:center; }
  .fole svg { max-width:100%; }
  .fole p, .nota { color:#cdb08a; font-size:14.5px; line-height:1.55; }
  .resumo { display:flex; gap:14px; flex-wrap:wrap; align-items:center; margin:22px 0 6px; }
  .carimbo { border:3px double currentColor; padding:6px 14px; border-radius:4px; transform:rotate(-2deg);
    font-family:ui-monospace, Menlo, Consolas, monospace; letter-spacing:2px; font-size:14px; }
  .ok { color:#9fd08a; } .ruim { color:#ff7a5c; }
  .hash { font-family:ui-monospace, Menlo, Consolas, monospace; font-size:12.5px; color:#c9a87c; word-break:break-all; }
  h3.molde { margin:26px 0 10px; font-size:20px; color:#ffcf8a; }
  h3.molde span { color:#c9a87c; font-size:15px; font-style:italic; }
  .pecas { display:grid; grid-template-columns:repeat(auto-fill,minmax(228px,1fr)); gap:14px; }
  .peca { border:2px solid #120b06; border-radius:7px; padding:12px 14px 10px; color:#2a1405; position:relative;
    box-shadow:inset 0 1px 0 rgba(255,255,255,.45), 0 8px 18px rgba(0,0,0,.5); overflow:hidden; }
  .peca::after { content:""; position:absolute; inset:0; pointer-events:none; opacity:.5;
    background:
      radial-gradient(14px 9px at 18% 24%, rgba(0,0,0,.34), transparent 70%),
      radial-gradient(11px 8px at 78% 62%, rgba(0,0,0,.3), transparent 70%),
      radial-gradient(9px 7px at 55% 88%, rgba(0,0,0,.26), transparent 70%); }
  .serie { font-family:ui-monospace, Menlo, Consolas, monospace; font-size:12px; font-weight:700; letter-spacing:1px;
    border-bottom:1px dashed rgba(42,20,5,.55); padding-bottom:6px; margin-bottom:8px; }
  .campo { font-family:ui-monospace, Menlo, Consolas, monospace; font-size:12.8px; line-height:1.65; word-break:break-word; }
  .campo b { color:#5a2a12; }
  .temp { font-size:11.5px; font-style:italic; color:rgba(42,20,5,.78); margin-top:7px; }
  details { margin-top:26px; }
  summary { cursor:pointer; color:#ffcf8a; font-size:16px; }
  pre { background:#120b06; border:1px solid #6b4e2e; border-radius:5px; padding:14px; overflow:auto;
    font-family:ui-monospace, Menlo, Consolas, monospace; font-size:12.5px; color:#f3ddba; max-height:420px; }
  .erro { background:#3d1408; border:1px solid #e8481f; color:#ffd9c9; border-radius:5px; padding:12px 14px; margin-top:16px; }
  footer { max-width:1060px; margin:0 auto; padding:0 20px 34px; color:#a98a63; font-size:14px; font-style:italic; }
</style>
</head>
<body>
<div class="brasas" id="brasas"></div>
<header>
  <svg width="168" height="96" viewBox="0 0 168 96" role="img" aria-label="Bigorna com peça incandescente">
    <rect x="58" y="18" width="52" height="13" rx="3" fill="#ffd23f" stroke="#7a2d0c" stroke-width="2"/>
    <path d="M14 44 L74 36 L120 36 L154 44 L120 52 L96 52 L92 66 L76 66 L72 52 L40 52 Z" fill="#4a4038" stroke="#120b06" stroke-width="2.5"/>
    <rect x="62" y="66" width="44" height="10" fill="#3a322b" stroke="#120b06" stroke-width="2"/>
    <rect x="48" y="76" width="72" height="12" rx="2" fill="#2c251f" stroke="#120b06" stroke-width="2"/>
    <g fill="#ffb347"><circle cx="66" cy="12" r="2.4"/><circle cx="84" cy="7" r="1.8"/><circle cx="100" cy="13" r="2.1"/><circle cx="76" cy="4" r="1.4"/></g>
  </svg>
  <div>
    <h1>ARA <span class="num">443</span> · Forja</h1>
    <p class="slogan">Mesma seed, mesmo lote — peça por peça.</p>
  </div>
  <div class="selo">100% LOCAL<br>127.0.0.1:4430 · SEM REDE</div>
</header>
<main>
  <div class="bancada">
    <section class="placa">
      <h2>O molde (schema)</h2>
      <textarea id="schema" spellcheck="false" aria-label="Schema em JSON"></textarea>
      <div class="controles">
        <div><label for="seed">Seed (nº de série do lote)</label><input id="seed" type="number" value="443"></div>
        <button id="forjar" type="button">⚒ Forjar o lote</button>
        <button id="validar" type="button" class="frio">Conferir trincas</button>
        <button id="demo" type="button" class="frio">Molde de exemplo</button>
      </div>
      <p class="nota">Tipos de campo: <code>seq int float bool nome email escolha data uuid palavra ref</code>.
      Marque <code>"unico":true</code> para unicidade; <code>ref</code> aponta para
      <code>"entidade.campo"</code> já forjada. A validação confere unicidade, faixas,
      opções e referências quebradas.</p>
      <div id="erro"></div>
    </section>
    <aside class="placa fole">
      <h2>O fole</h2>
      <svg width="230" height="170" viewBox="0 0 230 170" role="img" aria-label="Fole de forja">
        <path d="M30 60 L150 34 L196 78 L150 122 L30 100 Z" fill="#7a4a26" stroke="#2a1405" stroke-width="3"/>
        <path d="M52 58 L150 42 M46 78 L168 78 M52 98 L150 114" stroke="#4a2a12" stroke-width="3" fill="none"/>
        <rect x="8" y="70" width="30" height="12" rx="5" fill="#3a2a1c" stroke="#120b06" stroke-width="2"/>
        <path d="M196 78 L222 84 L222 92 L196 86 Z" fill="#4a4038" stroke="#120b06" stroke-width="2"/>
        <g fill="#ff8c2e"><circle cx="216" cy="104" r="3"/><circle cx="204" cy="118" r="2.4"/><circle cx="224" cy="122" r="2"/></g>
        <text x="115" y="152" text-anchor="middle" font-family="monospace" font-size="12" fill="#d9b98a">sopra a seed, sai o lote</text>
      </svg>
      <p>Cada fixture é uma <b>peça forjada</b> com número de série estampado.
      As primeiras saem do molde <i>brancas de tão quentes</i> e esfriam até o
      ferro escuro conforme o lote avança — mas os dados são frios e exatos:
      mesma seed e mesmo schema geram o mesmo lote, byte a byte, em qualquer máquina.</p>
      <p>Nada sai daqui: sem rede, sem telemetria, e-mails só em
      <code>@exemplo.test</code>.</p>
    </aside>
  </div>
  <div id="resultado"></div>
  <details><summary>JSON do lote (para colar nos seus testes)</summary><pre id="json">—</pre></details>
</main>
<footer>ARA 443 · Forja — família ARA 4xx, ferramentas de desenvolvimento locais e privadas. O martelo é determinístico; a brasa é só enfeite.</footer>
<script>
var ultimo = null;
var temperas = ["#fff3c4","#ffe08a","#ffd23f","#ffb347","#ff8c2e","#f06a24","#e8481f","#c23a17","#8c2b12","#5d463a"];
var rotulos = ["branca de quente","amarelo-palha","dourada","laranja vivo","laranja","vermelho-cereja","vermelho fosco","quase fria","ferro morno","ferro frio"];
function esc(s){return String(s).replace(/[&<>"']/g,function(c){return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c];});}
function erro(msg){document.getElementById("erro").innerHTML = msg ? '<div class="erro">'+esc(msg)+"</div>" : "";}
function mostrar(schema, res){
  ultimo = {schema:schema, resultado:res};
  var html = '<div class="resumo"><span class="carimbo '+(res.valido?"ok":"ruim")+'">'+
    (res.valido ? "SEM TRINCAS" : res.problemas.length+" TRINCA(S)")+'</span>'+
    '<span>'+res.total+' peças · seed '+res.seed+'</span>'+
    '<span class="hash">sha256 '+esc(res.sha256)+'</span></div>';
  if(res.problemas.length){
    html += '<div class="erro">'+res.problemas.map(function(p){
      return esc(p.entidade)+" peça "+(p.indice+1)+" "+esc(p.campo||"")+" — "+esc(p.detalhe);
    }).join("<br>")+"</div>";
  }
  schema.entidades.forEach(function(e){
    html += '<h3 class="molde">Molde '+esc(e.nome)+' <span>'+e.qtd+' peças esfriando na bancada</span></h3><div class="pecas">';
    res.dados[e.nome].forEach(function(reg, i){
      var t = Math.min(temperas.length-1, Math.floor(i*temperas.length/Math.max(1,e.qtd)));
      html += '<article class="peca" style="background:linear-gradient(160deg,'+temperas[t]+','+temperas[Math.min(temperas.length-1,t+2)]+')">';
      html += '<div class="serie">'+esc(res.series[e.nome][i])+'</div>';
      e.campos.forEach(function(c){
        html += '<div class="campo"><b>'+esc(c.nome)+'</b> = '+esc(reg[c.nome])+'</div>';
      });
      html += '<div class="temp">têmpera: '+rotulos[t]+'</div></article>';
    });
    html += "</div>";
  });
  document.getElementById("resultado").innerHTML = html;
  document.getElementById("json").textContent = JSON.stringify(res.dados, null, 2);
}
function lerSchema(){
  var s = JSON.parse(document.getElementById("schema").value);
  s.seed = parseInt(document.getElementById("seed").value, 10);
  if (isNaN(s.seed)) throw new Error("seed precisa ser um número inteiro");
  return s;
}
function pedir(url, opcoes){
  return fetch(url, opcoes).then(function(r){
    return r.json().then(function(j){
      if(!r.ok) throw new Error(j.erro || ("HTTP "+r.status));
      return j;
    });
  });
}
document.getElementById("forjar").addEventListener("click", function(){
  erro("");
  var s; try { s = lerSchema(); } catch(e){ erro("Molde ilegível: "+e.message); return; }
  pedir("/api/gerar", {method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(s)})
    .then(function(j){ mostrar(j.schema, j.resultado); })
    .catch(function(e){ erro(e.message); });
});
document.getElementById("validar").addEventListener("click", function(){
  erro("");
  if(!ultimo){ erro("Forje um lote primeiro; depois eu confiro as trincas."); return; }
  pedir("/api/validar", {method:"POST", headers:{"Content-Type":"application/json"},
    body:JSON.stringify({schema:ultimo.schema, dados:ultimo.resultado.dados})})
    .then(function(j){
      if(j.valido){ erro(""); alert("Conferido a martelo: nenhuma trinca — unicidade, faixas e referências ok."); }
      else erro(j.problemas.map(function(p){return p.entidade+" peça "+(p.indice+1)+" "+(p.campo||"")+" — "+p.detalhe;}).join(" · "));
    }).catch(function(e){ erro(e.message); });
});
function carregarDemo(){
  pedir("/api/demo").then(function(j){
    document.getElementById("schema").value = JSON.stringify(j.schema, null, 2);
    document.getElementById("seed").value = j.schema.seed;
    mostrar(j.schema, j.resultado);
  }).catch(function(e){ erro(e.message); });
}
document.getElementById("demo").addEventListener("click", carregarDemo);
(function brasas(){
  var caixa = document.getElementById("brasas");
  for(var i=0;i<26;i++){
    var b=document.createElement("span"); b.className="brasa";
    var tam=2+Math.random()*3.4;
    b.style.width=tam+"px"; b.style.height=tam+"px";
    b.style.left=(Math.random()*100)+"%";
    b.style.animationDuration=(6+Math.random()*8)+"s";
    b.style.animationDelay=(-Math.random()*10)+"s";
    caixa.appendChild(b);
  }
})();
carregarDemo();
</script>
</body>
</html>
`
