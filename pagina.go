// pagina.go — UI do ARA 100: dashboard azul profundo, vidro fosco,
// neon azul-céu, pílula de navegação, cartões arredondados e o
// placar de exercícios como número-herói. A interação central é
// montar a tabela-verdade clicando nas células de resultado.
package main

const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 100 · Lógica Básica</title>
<style>
  * { box-sizing: border-box; margin: 0; }
  body {
    font-family: "Segoe UI", system-ui, sans-serif; color: #eaf4ff; min-height: 100vh;
    background:
      radial-gradient(900px 500px at 85% -10%, rgba(56,189,248,.35), transparent 60%),
      radial-gradient(700px 500px at -10% 110%, rgba(37,99,235,.45), transparent 60%),
      linear-gradient(150deg, #050f28, #0a2450 55%, #071633);
    padding: 22px clamp(14px, 4vw, 44px) 48px;
  }
  .pilula-nav {
    display: flex; gap: 6px; align-items: center; width: fit-content; margin: 0 auto 26px;
    background: rgba(255,255,255,.08); border: 1px solid rgba(125,211,252,.35);
    backdrop-filter: blur(14px); border-radius: 999px; padding: 6px;
  }
  .pilula-nav a { color: #bcd8f7; text-decoration: none; padding: 8px 18px; border-radius: 999px; font-size: 14px; font-weight: 600; }
  .pilula-nav a.ativo { background: linear-gradient(90deg,#2563eb,#38bdf8); color: #fff; box-shadow: 0 0 18px rgba(56,189,248,.55); }
  header { text-align: center; margin-bottom: 26px; }
  header .selo { color: #7dd3fc; letter-spacing: .35em; font-size: 12px; font-weight: 700; }
  header h1 { font-size: clamp(34px, 6vw, 56px); font-weight: 800; }
  header h1 span { background: linear-gradient(90deg,#38bdf8,#a5f3fc); -webkit-background-clip: text; background-clip: text; color: transparent; }
  header p { color: #9db9dd; margin-top: 6px; }
  .grade { display: grid; grid-template-columns: 300px 1fr; gap: 18px; max-width: 1120px; margin: 0 auto; }
  @media (max-width: 820px) { .grade { grid-template-columns: 1fr; } }
  .cartao {
    background: rgba(255,255,255,.07); border: 1px solid rgba(125,211,252,.28);
    border-radius: 26px; padding: 22px; backdrop-filter: blur(16px);
    box-shadow: 0 18px 40px rgba(0,0,0,.35);
  }
  .cartao h2 { font-size: 15px; letter-spacing: .14em; text-transform: uppercase; color: #7dd3fc; margin-bottom: 12px; }
  .heroi { text-align: center; }
  .heroi .numero { font-size: 96px; font-weight: 800; line-height: 1;
    background: linear-gradient(180deg,#e0f2fe,#38bdf8); -webkit-background-clip: text; background-clip: text; color: transparent;
    filter: drop-shadow(0 0 22px rgba(56,189,248,.45)); }
  .heroi .rotulo { color: #9db9dd; margin-top: 4px; }
  .mini { display: flex; justify-content: space-between; padding: 10px 2px; border-top: 1px solid rgba(255,255,255,.1); color: #c9e2fb; }
  .mini b { color: #fff; }
  .expr { font-size: 26px; font-weight: 700; text-align: center; padding: 10px 0 4px; }
  .dica { text-align: center; color: #9db9dd; font-size: 14px; margin-bottom: 14px; }
  table { border-collapse: separate; border-spacing: 6px; margin: 0 auto; }
  th { color: #7dd3fc; font-size: 14px; padding: 4px 10px; }
  td { text-align: center; }
  td.fixa { background: rgba(255,255,255,.08); border-radius: 12px; padding: 10px 16px; font-weight: 700; }
  td.celula { cursor: pointer; border-radius: 12px; padding: 10px 16px; font-weight: 800; min-width: 58px;
    background: rgba(56,189,248,.12); border: 1.5px dashed rgba(125,211,252,.6); transition: all .15s; user-select: none; }
  td.celula:hover { background: rgba(56,189,248,.28); }
  td.celula.v { background: linear-gradient(135deg,#0284c7,#38bdf8); border-style: solid; color: #fff; box-shadow: 0 0 14px rgba(56,189,248,.5); }
  td.celula.f { background: rgba(15,23,42,.8); border-style: solid; color: #94a3b8; }
  td.celula.certa { outline: 2px solid #4ade80; }
  td.celula.errada { outline: 2px solid #f87171; }
  .acoes { display: flex; gap: 10px; justify-content: center; margin-top: 16px; flex-wrap: wrap; }
  button { border: 0; cursor: pointer; font-weight: 700; border-radius: 999px; padding: 11px 22px; font-size: 14px; }
  button.primario { background: linear-gradient(90deg,#2563eb,#38bdf8); color: #fff; box-shadow: 0 0 18px rgba(56,189,248,.45); }
  button.fantasma { background: rgba(255,255,255,.1); color: #c9e2fb; border: 1px solid rgba(125,211,252,.4); }
  .veredito { text-align: center; margin-top: 14px; min-height: 22px; color: #a5f3fc; font-weight: 600; }
  .trilha { max-width: 1120px; margin: 18px auto 0; display: grid; grid-template-columns: repeat(auto-fit,minmax(160px,1fr)); gap: 14px; }
  .exercicio { cursor: pointer; text-align: left; color: inherit; font: inherit; }
  .exercicio:hover { border-color: #38bdf8; }
  .exercicio .t { font-weight: 700; }
  .exercicio .e { color: #7dd3fc; font-size: 18px; margin: 6px 0; word-break: break-word; }
  .exercicio .c { color: #9db9dd; font-size: 13px; }
  .livre { max-width: 1120px; margin: 18px auto 0; }
  .livre .linha { display: flex; gap: 10px; flex-wrap: wrap; }
  .livre input { flex: 1; min-width: 220px; background: rgba(5,15,40,.7); color: #eaf4ff;
    border: 1px solid rgba(125,211,252,.45); border-radius: 999px; padding: 12px 20px; font-size: 16px; }
  .livre pre { margin-top: 14px; background: rgba(5,15,40,.65); border-radius: 18px; padding: 16px; overflow-x: auto; color: #bae6fd; }
  footer { text-align: center; color: #7d9cc4; margin-top: 30px; font-size: 13px; }
</style>
</head>
<body>
<nav class="pilula-nav">
  <a href="#montar" class="ativo">Montar tabela</a>
  <a href="#trilha">Trilha</a>
  <a href="#livre">Expressão livre</a>
</nav>
<header>
  <div class="selo">ARA 100 · FUNDAMENTOS &amp; APRENDIZADO</div>
  <h1>Lógica <span>Básica</span></h1>
  <p>Raciocínio lógico passo a passo: clique nas células, monte a tabela-verdade e confira.</p>
</header>

<div class="grade">
  <section class="cartao heroi" aria-label="Placar">
    <h2>Placar de exercícios</h2>
    <div class="numero" id="placar">0</div>
    <div class="rotulo" id="placar-rotulo">células certas até agora</div>
    <div style="margin-top:16px">
      <div class="mini"><span>Exercícios na trilha</span><b id="m-exercicios">–</b></div>
      <div class="mini"><span>Linhas de tabela</span><b id="m-linhas">–</b></div>
      <div class="mini"><span>Tautologias</span><b id="m-tautologias">–</b></div>
      <div class="mini"><span>Onde roda</span><b>127.0.0.1:1000</b></div>
    </div>
  </section>

  <section class="cartao" id="montar">
    <h2 id="titulo-exercicio">Monte a tabela-verdade</h2>
    <div class="expr" id="expr">…</div>
    <p class="dica" id="dica">Clique em cada célula da última coluna: ? → V → F.</p>
    <div id="tabela"></div>
    <div class="acoes">
      <button class="primario" id="conferir">Conferir respostas</button>
      <button class="fantasma" id="limpar">Limpar</button>
      <button class="fantasma" id="proximo">Próximo exercício →</button>
    </div>
    <p class="veredito" id="veredito" role="status"></p>
  </section>
</div>

<section class="trilha" id="trilha" aria-label="Trilha de exercícios"></section>

<section class="cartao livre" id="livre">
  <h2>Expressão livre</h2>
  <p class="dica" style="text-align:left">Use ¬ ∧ ∨ → ↔ e parênteses (também vale ~ &amp; | -&gt; &lt;-&gt;). Ex.: ¬(p ∧ q) ∨ r</p>
  <div class="linha">
    <input id="entrada" value="(p ∧ q) → r" aria-label="Expressão lógica">
    <button class="primario" id="gerar">Gerar tabela</button>
  </div>
  <pre id="saida-livre">A tabela aparece aqui.</pre>
</section>

<footer>ARA 100 roda só na sua máquina (127.0.0.1:1000) — sem nuvem, sem conta, sem telemetria.</footer>

<script>
const $ = id => document.getElementById(id);
let exercicios = [], atual = 0, linhas = [], variaveis = [], palpites = [], placar = 0, conferido = false;

async function analisar(expr) {
  const r = await fetch("/api/avaliar", { method: "POST", headers: {"content-type":"application/json"},
    body: JSON.stringify({ expressao: expr }) });
  const dados = await r.json();
  if (!r.ok) throw new Error(dados.erro || "erro");
  return dados;
}

function desenharTabela() {
  let html = "<table><tr>" + variaveis.map(v => "<th>" + v + "</th>").join("") + "<th>resultado</th></tr>";
  linhas.forEach((l, i) => {
    html += "<tr>" + variaveis.map(v => '<td class="fixa">' + (l.valores[v] ? "V" : "F") + "</td>").join("");
    const p = palpites[i];
    const classe = p === null ? "celula" : "celula " + (p ? "v" : "f");
    html += '<td class="' + classe + '" data-i="' + i + '" title="clique para alternar">' +
      (p === null ? "?" : p ? "V" : "F") + "</td></tr>";
  });
  $("tabela").innerHTML = html + "</table>";
  document.querySelectorAll("td.celula").forEach(td => td.addEventListener("click", () => {
    const i = +td.dataset.i;
    palpites[i] = palpites[i] === null ? true : palpites[i] ? false : null;
    conferido = false; $("veredito").textContent = "";
    desenharTabela();
  }));
}

async function carregarExercicio(i) {
  atual = (i + exercicios.length) % exercicios.length;
  const ex = exercicios[atual];
  const a = await analisar(ex.expressao);
  variaveis = a.variaveis; linhas = a.linhas;
  palpites = linhas.map(() => null); conferido = false;
  $("titulo-exercicio").textContent = "Exercício " + (atual + 1) + " · " + ex.titulo;
  $("expr").textContent = ex.expressao;
  $("dica").textContent = ex.dica + " Clique nas células: ? → V → F.";
  $("veredito").textContent = "";
  desenharTabela();
}

$("conferir").addEventListener("click", () => {
  if (conferido) return;
  let certas = 0;
  document.querySelectorAll("td.celula").forEach(td => {
    const i = +td.dataset.i;
    const certa = palpites[i] === linhas[i].resultado;
    td.classList.add(certa ? "certa" : "errada");
    if (certa) certas++;
  });
  conferido = true;
  placar += certas;
  $("placar").textContent = placar;
  const ex = exercicios[atual];
  $("veredito").textContent = certas === linhas.length
    ? "Tabela perfeita! " + ex.expressao + " é " + ex.classificacao + " (" + ex.verdadeiras + "/" + ex.total + " linhas V)."
    : certas + " de " + linhas.length + " células certas. As bordas vermelhas mostram onde revisar — limpe e tente de novo.";
});
$("limpar").addEventListener("click", () => carregarExercicio(atual));
$("proximo").addEventListener("click", () => carregarExercicio(atual + 1));

$("gerar").addEventListener("click", async () => {
  try {
    const a = await analisar($("entrada").value);
    let txt = a.variaveis.join(" │ ") + " │ " + a.expressao + "\n";
    a.linhas.forEach(l => {
      txt += a.variaveis.map(v => l.valores[v] ? "V" : "F").join(" │ ") +
        " │ " + (l.resultado ? "V" : "F") + "\n";
    });
    txt += "\n" + a.classificacao + " — " + a.explicacao;
    $("saida-livre").textContent = txt;
  } catch (e) { $("saida-livre").textContent = "Ops: " + e.message; }
});

(async () => {
  const demo = await (await fetch("/api/demo")).json();
  exercicios = demo.exercicios;
  $("m-exercicios").textContent = demo.placar.exercicios;
  $("m-linhas").textContent = demo.placar.linhas;
  $("m-tautologias").textContent = demo.placar.tautologias;
  $("trilha").innerHTML = exercicios.map((ex, i) =>
    '<button class="cartao exercicio" data-i="' + i + '"><div class="t">' + ex.titulo + '</div>' +
    '<div class="e">' + ex.expressao + '</div><div class="c">' + ex.classificacao +
    " · " + ex.verdadeiras + "/" + ex.total + " linhas V</div></button>").join("");
  document.querySelectorAll(".exercicio").forEach(b =>
    b.addEventListener("click", () => { carregarExercicio(+b.dataset.i); location.hash = "montar"; }));
  await carregarExercicio(2); // começa na "Promessa" (p → q)
})();
</script>
</body>
</html>
`
