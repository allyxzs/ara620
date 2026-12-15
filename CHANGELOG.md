# Changelog

## 1.0.0 — 2026-12-15

- Lançamento do ARA 620 — Ponte IoT (Go, só biblioteca padrão).
- Registro local de dispositivos/sensores com faixa segura e calibração
  (escala + deslocamento); leituras JSONL com rejeição numerada sem abortar.
- Classificação ok/alerta/crítico, média/desvio/mín/máx, tendência por
  hora via regressão linear e detecção de sensor parado (>90 min).
- Conversor de unidades (C/F/K, Pa/hPa/kPa/bar/psi).
- Coleta externa só explícita: `coletar --url` na URL do usuário, token
  de `ARA620_TOKEN` sempre mascarado; demo/testes/CI 100% offline.
- Painel de caldeira em `127.0.0.1:6200`: chapa rebitada, manômetros de
  latão com agulha, volante de válvula, lâmpadas de alerta e oficina
  JSONL; API JSON com health/demo/analisar (400/404/405, no-store).
- CLI `demo` (determinística), `analisar`, `converter`, `coletar`,
  `serve`, `grafico`, `--version`/`--help`; gráfico SVG do próprio código.
