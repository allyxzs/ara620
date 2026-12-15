package main

// Painel de caldeira: chapa de ferro rebitada, manômetros de latão com
// agulha, termômetros de tubo, volante de válvula e plaqueta estampada.
// HTML/CSS/JS inline, sem CDN nem fonte externa; dados vêm da API local.
const paginaCaldeira = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 620 · Ponte IoT — painel de caldeira</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; min-height: 100vh; padding: 28px 18px 40px;
    background:
      radial-gradient(ellipse at 50% -10%, #4a3a2c 0%, transparent 55%),
      linear-gradient(180deg, #2b2622, #17140f);
    font-family: Georgia, "Times New Roman", serif; color: #e6e1d3;
  }
  .chapa {
    max-width: 1020px; margin: 0 auto; position: relative;
    background:
      radial-gradient(circle at 18px 18px, #8a7a5c 5px, #3d362b 6px, transparent 7px),
      radial-gradient(circle at calc(100% - 18px) 18px, #8a7a5c 5px, #3d362b 6px, transparent 7px),
      radial-gradient(circle at 18px calc(100% - 18px), #8a7a5c 5px, #3d362b 6px, transparent 7px),
      radial-gradient(circle at calc(100% - 18px) calc(100% - 18px), #8a7a5c 5px, #3d362b 6px, transparent 7px),
      linear-gradient(160deg, #333a40, #22282d 55%, #1b2025);
    border: 3px solid #10131a; border-radius: 18px;
    box-shadow: inset 0 1px 0 #5a656f, inset 0 -14px 30px rgba(0,0,0,.55), 0 24px 50px rgba(0,0,0,.6);
    padding: 34px 38px 30px;
  }
  .plaqueta {
    display: inline-block; padding: 8px 22px 10px; border-radius: 6px;
    background: linear-gradient(180deg, #c9a45c, #9a7838);
    color: #2a1f0d; text-align: center;
    box-shadow: inset 0 1px 0 #eed9a4, 0 3px 8px rgba(0,0,0,.5);
  }
  .plaqueta h1 { margin: 0; font-size: 27px; letter-spacing: 3px; text-transform: uppercase; }
  .plaqueta p { margin: 2px 0 0; font-style: italic; font-size: 14px; letter-spacing: 1px; }
  .topo { display: flex; justify-content: space-between; align-items: center; gap: 18px; flex-wrap: wrap; }
  .volante { width: 92px; height: 92px; flex: none; animation: girar 26s linear infinite; }
  @keyframes girar { to { transform: rotate(360deg); } }
  .resumo { font-family: "Courier New", monospace; font-size: 14px; color: #b9c6cf; margin: 18px 2px 4px; }
  .grade { display: grid; grid-template-columns: repeat(auto-fit, minmax(210px, 1fr)); gap: 20px; margin-top: 16px; }
  .instrumento {
    background: linear-gradient(180deg, #272e34, #1d2329);
    border: 2px solid #0f1216; border-radius: 14px; padding: 14px 10px 12px;
    box-shadow: inset 0 1px 0 #4a545e, 0 6px 14px rgba(0,0,0,.45); text-align: center;
  }
  .instrumento .rotulo { font-size: 12px; letter-spacing: 2px; text-transform: uppercase; color: #c9a45c; }
  .instrumento .valor { font-family: "Courier New", monospace; font-size: 21px; margin-top: 2px; }
  .instrumento .detalhe { font-family: "Courier New", monospace; font-size: 11.5px; color: #93a5b1; margin-top: 3px; line-height: 1.5; }
  .estado-ok { color: #8fc97f; } .estado-alerta { color: #e8b36a; }
  .estado-critico { color: #ff7a6b; } .estado-sem-dados { color: #8a8a8a; }
  .lampadas { margin-top: 22px; background: #14181d; border: 2px solid #0c0f12; border-radius: 12px; padding: 14px 18px; }
  .lampadas h2 { margin: 0 0 8px; font-size: 14px; letter-spacing: 3px; text-transform: uppercase; color: #c9a45c; }
  .lampadas ul { margin: 0; padding-left: 20px; font-family: "Courier New", monospace; font-size: 13.5px; line-height: 1.7; }
  .oficina { margin-top: 22px; }
  .oficina h2 { font-size: 14px; letter-spacing: 3px; text-transform: uppercase; color: #c9a45c; margin: 0 0 8px; }
  textarea {
    width: 100%; min-height: 96px; resize: vertical; border-radius: 8px;
    background: #10141a; color: #cfe3d2; border: 2px solid #39424c;
    font-family: "Courier New", monospace; font-size: 12.5px; padding: 10px;
  }
  button {
    margin-top: 10px; cursor: pointer; border: 2px solid #6d5322; border-radius: 8px;
    background: linear-gradient(180deg, #c9a45c, #9a7838); color: #2a1f0d;
    font-family: Georgia, serif; font-weight: bold; letter-spacing: 1px;
    padding: 10px 20px; font-size: 15px;
  }
  button:hover { filter: brightness(1.08); }
  .rodape { margin-top: 20px; font-size: 12.5px; color: #8fa0ac; font-style: italic; }
</style>
</head>
<body>
<main class="chapa">
  <div class="topo">
    <div class="plaqueta">
      <h1>ARA 620 · Ponte IoT</h1>
      <p>sensores e dispositivos sob o seu teto</p>
    </div>
    <svg class="volante" viewBox="0 0 100 100" aria-hidden="true">
      <circle cx="50" cy="50" r="42" fill="none" stroke="#a33b2e" stroke-width="8"/>
      <g stroke="#a33b2e" stroke-width="7" stroke-linecap="round">
        <line x1="50" y1="50" x2="50" y2="10"/><line x1="50" y1="50" x2="85" y2="70"/>
        <line x1="50" y1="50" x2="15" y2="70"/>
      </g>
      <circle cx="50" cy="50" r="11" fill="#c9a45c" stroke="#6d5322" stroke-width="3"/>
    </svg>
  </div>
  <p class="resumo" id="resumo">acendendo a caldeira…</p>
  <section class="grade" id="grade" aria-label="manômetros e termômetros"></section>
  <section class="lampadas">
    <h2>Lâmpadas de alerta</h2>
    <ul id="alertas"><li>—</li></ul>
  </section>
  <section class="oficina">
    <h2>Oficina — cole leituras JSONL e gire a válvula</h2>
    <textarea id="leituras" spellcheck="false">{"dispositivo":"caldeira-01","sensor":"pressao","valor":241,"ts":"2026-12-15T11:00:00-03:00"}
{"dispositivo":"estufa-02","sensor":"umidade","valor":71,"ts":"2026-12-15T11:00:00-03:00"}</textarea>
    <br><button id="analisar" type="button">Analisar leituras</button>
  </section>
  <p class="rodape">Simulação local com dados de exemplo — nenhum dispositivo real é contatado.
  Coleta de verdade só pelo comando <code>coletar --url</code>, na URL que você indicar, com token mascarado.</p>
</main>
<script>
"use strict";
const CORES = { ok: "#7fb069", alerta: "#e0a458", critico: "#d64545", "sem-dados": "#777" };

function manometro(s) {
  const faixa = s.max - s.min, lo = s.min - 0.2 * faixa, hi = s.max + 0.2 * faixa;
  const frac = Math.max(0, Math.min(1, (s.ultimo - lo) / (hi - lo)));
  const ang = -120 + frac * 240; // agulha: -120° a +120°
  const arco = (de, ate, cor, largura) => {
    const p = a => [60 + 44 * Math.sin(a * Math.PI / 180), 62 - 44 * Math.cos(a * Math.PI / 180)];
    const [x1, y1] = p(de), [x2, y2] = p(ate);
    return '<path d="M ' + x1.toFixed(1) + ' ' + y1.toFixed(1) + ' A 44 44 0 ' +
      (ate - de > 180 ? 1 : 0) + ' 1 ' + x2.toFixed(1) + ' ' + y2.toFixed(1) +
      '" fill="none" stroke="' + cor + '" stroke-width="' + largura + '" stroke-linecap="round"/>';
  };
  const aMin = -120 + ((s.min - lo) / (hi - lo)) * 240;
  const aMax = -120 + ((s.max - lo) / (hi - lo)) * 240;
  return '<svg viewBox="0 0 120 104" width="150" height="130" role="img" aria-label="manômetro ' +
    s.sensor + '">' +
    '<circle cx="60" cy="62" r="54" fill="#f2ead2" stroke="#9a7838" stroke-width="6"/>' +
    arco(-120, 120, "#c9bfa4", 5) +
    arco(aMin, aMax, "#7fb069", 7) +
    '<g transform="rotate(' + ang.toFixed(1) + ' 60 62)">' +
    '<line x1="60" y1="66" x2="60" y2="24" stroke="#a33b2e" stroke-width="3.5" stroke-linecap="round"/></g>' +
    '<circle cx="60" cy="62" r="6" fill="#333a40" stroke="#9a7838" stroke-width="2"/>' +
    '<text x="60" y="94" text-anchor="middle" font-family="Courier New" font-size="10" fill="#5a4a2a">' +
    s.min + '–' + s.max + ' ' + s.unidade + '</text></svg>';
}

function desenhar(rel) {
  document.getElementById("resumo").textContent =
    "leituras " + rel.totalLeituras + " · aceitas " + rel.aceitas + " · rejeitadas " + rel.rejeitadas +
    " · dispositivos " + rel.dispositivos.map(d => d.id + " (" + (d.tokenMascarado || "sem token") + ")").join(" · ");
  document.getElementById("grade").innerHTML = rel.sensores.map(s =>
    '<article class="instrumento"><div class="rotulo">' + s.dispositivo + " · " + s.sensor + "</div>" +
    manometro(s) +
    '<div class="valor estado-' + s.estado + '">' +
    (s.n ? s.ultimo.toFixed(2) + " " + s.unidade : "sem dados") + " · " + s.estado + "</div>" +
    '<div class="detalhe">' + (s.n ?
      "média " + s.media.toFixed(2) + " · σ " + s.desvio.toFixed(2) +
      "<br>tendência " + (s.tendenciaPorHora >= 0 ? "+" : "") + s.tendenciaPorHora.toFixed(2) + "/h · n=" + s.n +
      (s.parado ? "<br>⚠ parado desde " + s.ultimoTs : "") : "aguardando leituras") +
    "</div></article>").join("");
  const itens = rel.alertas.concat(rel.erros.map(e => "✗ " + e));
  document.getElementById("alertas").innerHTML =
    itens.length ? itens.map(a => "<li>⚠ " + a + "</li>").join("") : "<li>tudo dentro da faixa ✓</li>";
}

fetch("/api/demo").then(r => r.json()).then(desenhar)
  .catch(() => { document.getElementById("resumo").textContent = "falha ao ler /api/demo"; });

document.getElementById("analisar").addEventListener("click", () => {
  fetch("/api/analisar", {
    method: "POST", headers: { "content-type": "application/json" },
    body: JSON.stringify({ leituras: document.getElementById("leituras").value })
  }).then(r => r.json()).then(desenhar);
});
</script>
</body>
</html>
`
