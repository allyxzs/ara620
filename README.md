# ARA 620 · Ponte IoT

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo do ARA 620 — manômetro de latão">

**Sensores e dispositivos sob o seu teto.**

A Ponte IoT é o painel de caldeira da sua casa: você registra os
dispositivos (caldeira, estufa, aquário, rack…), cada um com sensores,
faixa segura e calibração, e alimenta leituras em JSONL. Ela calibra,
classifica cada sensor em **ok / alerta / crítico**, calcula média,
desvio, tendência por hora (regressão linear) e aponta sensor parado —
tudo local, em Go só com biblioteca padrão, sem nuvem e sem conta.

![print do painel de caldeira](assets/print.png)

## A demo (offline e determinística)

```bash
./bin/ara620 demo
```

Quatro dispositivos fictícios numa manhã de leituras (06h–10h):

- **39 leituras: 37 aceitas, 2 rejeitadas** (um sensor desconhecido
  `garagem-99` e uma linha que não é JSON — rejeitadas com número da
  linha, sem abortar o resto);
- caldeira: temperatura **82,40 °C** já calibrada (+0,6 °C de
  deslocamento), tendência **+2,60 °C/h**;
- **pressão da caldeira crítica: 268 kPa** (faixa 100–250, média
  219,60 kPa, tendência +21,40 kPa/h);
- umidade da estufa em **alerta: 84 %** (faixa 40–80);
- **pH do aquário parado** — última leitura às 07h, três horas antes
  das demais;
- CO₂ do rack em 910 ppm, subindo +68 ppm/h;
- tokens dos dispositivos só aparecem mascarados: `••••7f3a`.

![gráfico da demo](assets/grafico.svg)

## Como rodar

Requer Go 1.22+. Sem dependências externas.

```bash
./bin/ara620 demo                                  # demonstração offline
./bin/ara620 demo --json                           # a mesma demo em JSON
./bin/ara620 analisar exemplo/dispositivos.json exemplo/leituras.jsonl
./bin/ara620 converter 82.4 C F                     # 82.4 C = 180.3200 F
./bin/ara620 grafico assets/grafico.svg            # SVG determinístico
./bin/ara620 serve                                 # http://127.0.0.1:6200/
./bin/ara620 --version
```

### Formatos

Registro (`exemplo/dispositivos.json`): dispositivos com `id`, `nome`,
`token` opcional e `sensores` (`nome`, `tipo`, `unidade`, `min`, `max`
e `calibracao` opcional com `escala`/`deslocamento`:
`valor = bruto × escala + deslocamento`).

Leituras (`exemplo/leituras.jsonl`): uma por linha —

```json
{"dispositivo":"caldeira-01","sensor":"pressao","valor":268,"ts":"2026-12-15T10:00:00-03:00"}
```

Classificação: dentro da faixa = `ok`; fora até 10% da largura da
faixa = `alerta`; além disso = `critico`. Sensor sem leitura há mais
de 90 minutos (em relação à leitura mais recente do lote) = parado.

Conversões: temperatura `C/F/K` e pressão `Pa/hPa/kPa/bar/psi`.

### Integração externa (só quando você pedir)

```bash
ARA620_TOKEN='seu-token' ./bin/ara620 coletar \
  --url https://seu-dispositivo.local/leituras.jsonl \
  --registro exemplo/dispositivos.json
```

Este é o **único** caminho de rede do agente: busca JSONL na URL que
você indicar, com token opcional vindo do ambiente e sempre mascarado
na saída (`••••1234`). Demo, testes e CI nunca acessam a rede, e nada
finge conexão viva — a interface web é simulação local rotulada.

## Interface web — painel de caldeira

`./bin/ara620 serve` sobe em **http://127.0.0.1:6200/** (só localhost):
chapa de ferro rebitada, plaqueta de latão, manômetros analógicos com
agulha e arco da faixa segura, volante de válvula girando, lâmpadas de
alerta e uma oficina para colar leituras JSONL e reanalisar na hora.

### API JSON

| Rota | Método | O que faz |
| --- | --- | --- |
| `/` | GET | painel de caldeira |
| `/api/health` | GET | `{"ok":true,"agente":"ara620",...}` |
| `/api/demo` | GET | relatório completo da demo |
| `/api/analisar` | POST | `{"leituras":"<JSONL>"}` → relatório contra o registro da demo |

Erros em JSON com 400/404/405, corpo limitado e `Cache-Control: no-store`.

## Testes

```bash
make test    # go vet + go test
make check   # testes + grafico byte a byte + demo
```

10 testes cobrindo máscara de segredo, validação do registro,
calibração/classificação, valores exatos da demo, sincronia
`exemplo/` × demo embutida, rejeição sem abortar, conversões, gráfico
determinístico, rotas do servidor e CLI.

## Privacidade

Local e privado por desenho: nenhum dado sai da máquina fora do
`coletar` explícito; tokens nunca são impressos inteiros nem gravados;
sem telemetria, sem CDN, sem fonte externa.

## Licença

MIT — Copyright (c) 2026 allyxzs. Família ARA, lote 6xx
(Automação & Integrações).
