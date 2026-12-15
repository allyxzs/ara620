// iot.go — núcleo do ARA 620 Ponte IoT.
//
// Registro local de dispositivos/sensores (JSON) + leituras em JSONL.
// Aplica calibração (valor = bruto*escala + deslocamento), classifica a
// última leitura contra a faixa segura, calcula estatísticas e tendência
// (regressão linear por hora) e aponta sensor parado. Tudo offline:
// integração externa só no comando `coletar`, com URL indicada pelo
// usuário; tokens nunca aparecem inteiros (sempre mascarados).
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

type Calibracao struct {
	Deslocamento float64 `json:"deslocamento"`
	Escala       float64 `json:"escala"`
}

type SensorCfg struct {
	Nome       string     `json:"nome"`
	Tipo       string     `json:"tipo"`
	Unidade    string     `json:"unidade"`
	Min        float64    `json:"min"`
	Max        float64    `json:"max"`
	Calibracao Calibracao `json:"calibracao"`
}

type Dispositivo struct {
	ID       string      `json:"id"`
	Nome     string      `json:"nome"`
	Token    string      `json:"token,omitempty"`
	Sensores []SensorCfg `json:"sensores"`
}

type Registro struct {
	Dispositivos []Dispositivo `json:"dispositivos"`
}

type Leitura struct {
	Dispositivo string  `json:"dispositivo"`
	Sensor      string  `json:"sensor"`
	Valor       float64 `json:"valor"`
	Ts          string  `json:"ts"`
}

type ResumoDispositivo struct {
	ID             string `json:"id"`
	Nome           string `json:"nome"`
	TokenMascarado string `json:"tokenMascarado,omitempty"`
	Sensores       int    `json:"sensores"`
}

type ResumoSensor struct {
	Dispositivo string  `json:"dispositivo"`
	Sensor      string  `json:"sensor"`
	Tipo        string  `json:"tipo"`
	Unidade     string  `json:"unidade"`
	Min         float64 `json:"min"`
	Max         float64 `json:"max"`
	N           int     `json:"n"`
	Menor       float64 `json:"menor"`
	Maior       float64 `json:"maior"`
	Media       float64 `json:"media"`
	Desvio      float64 `json:"desvio"`
	Ultimo      float64 `json:"ultimo"`
	UltimoTs    string  `json:"ultimoTs"`
	Tendencia   float64 `json:"tendenciaPorHora"`
	Estado      string  `json:"estado"` // ok | alerta | critico | sem-dados
	Parado      bool    `json:"parado"`
}

type Relatorio struct {
	TotalLeituras int                 `json:"totalLeituras"`
	Aceitas       int                 `json:"aceitas"`
	Rejeitadas    int                 `json:"rejeitadas"`
	Erros         []string            `json:"erros"`
	Dispositivos  []ResumoDispositivo `json:"dispositivos"`
	Sensores      []ResumoSensor      `json:"sensores"`
	Alertas       []string            `json:"alertas"`
}

// Mascarar esconde um segredo mantendo só os 4 últimos caracteres.
func Mascarar(segredo string) string {
	r := []rune(segredo)
	if len(r) <= 4 {
		return "••••"
	}
	return "••••" + string(r[len(r)-4:])
}

// LerRegistro valida o JSON de dispositivos.
func LerRegistro(texto string) (Registro, error) {
	var reg Registro
	if err := json.Unmarshal([]byte(texto), &reg); err != nil {
		return reg, fmt.Errorf("registro JSON inválido: %w", err)
	}
	if len(reg.Dispositivos) == 0 {
		return reg, fmt.Errorf("registro sem dispositivos")
	}
	ids := map[string]bool{}
	for i := range reg.Dispositivos {
		d := &reg.Dispositivos[i]
		if d.ID == "" || d.Nome == "" {
			return reg, fmt.Errorf("dispositivo %d sem id/nome", i+1)
		}
		if ids[d.ID] {
			return reg, fmt.Errorf("dispositivo duplicado: %s", d.ID)
		}
		ids[d.ID] = true
		if len(d.Sensores) == 0 {
			return reg, fmt.Errorf("dispositivo %s sem sensores", d.ID)
		}
		nomes := map[string]bool{}
		for j := range d.Sensores {
			s := &d.Sensores[j]
			if s.Nome == "" || s.Tipo == "" || s.Unidade == "" {
				return reg, fmt.Errorf("sensor de %s sem nome/tipo/unidade", d.ID)
			}
			if nomes[s.Nome] {
				return reg, fmt.Errorf("sensor duplicado em %s: %s", d.ID, s.Nome)
			}
			nomes[s.Nome] = true
			if s.Min >= s.Max {
				return reg, fmt.Errorf("faixa inválida em %s/%s: min %.4g >= max %.4g", d.ID, s.Nome, s.Min, s.Max)
			}
			if s.Calibracao.Escala == 0 {
				s.Calibracao.Escala = 1
			}
		}
	}
	return reg, nil
}

func (r Registro) sensor(disp, nome string) (SensorCfg, bool) {
	for _, d := range r.Dispositivos {
		if d.ID != disp {
			continue
		}
		for _, s := range d.Sensores {
			if s.Nome == nome {
				return s, true
			}
		}
	}
	return SensorCfg{}, false
}

// Calibrar aplica escala e deslocamento ao valor bruto.
func Calibrar(cfg SensorCfg, bruto float64) float64 {
	return bruto*cfg.Calibracao.Escala + cfg.Calibracao.Deslocamento
}

// Classificar: dentro da faixa = ok; fora até 10% da largura = alerta;
// além disso = critico.
func Classificar(cfg SensorCfg, valor float64) string {
	if valor >= cfg.Min && valor <= cfg.Max {
		return "ok"
	}
	margem := 0.10 * (cfg.Max - cfg.Min)
	if valor >= cfg.Min-margem && valor <= cfg.Max+margem {
		return "alerta"
	}
	return "critico"
}

type ponto struct {
	t     time.Time
	valor float64
}

// Analisar processa leituras JSONL contra o registro. Linhas ruins e
// sensores desconhecidos são rejeitados com erro numerado, sem abortar.
func Analisar(reg Registro, leiturasJSONL string) Relatorio {
	rel := Relatorio{Erros: []string{}, Alertas: []string{}}
	for _, d := range reg.Dispositivos {
		rd := ResumoDispositivo{ID: d.ID, Nome: d.Nome, Sensores: len(d.Sensores)}
		if d.Token != "" {
			rd.TokenMascarado = Mascarar(d.Token)
		}
		rel.Dispositivos = append(rel.Dispositivos, rd)
	}
	series := map[string][]ponto{}
	var maiorTs time.Time
	for i, linha := range strings.Split(leiturasJSONL, "\n") {
		linha = strings.TrimSpace(linha)
		if linha == "" {
			continue
		}
		rel.TotalLeituras++
		var l Leitura
		if err := json.Unmarshal([]byte(linha), &l); err != nil {
			rel.Rejeitadas++
			rel.Erros = append(rel.Erros, fmt.Sprintf("linha %d: JSON inválido", i+1))
			continue
		}
		cfg, ok := reg.sensor(l.Dispositivo, l.Sensor)
		if !ok {
			rel.Rejeitadas++
			rel.Erros = append(rel.Erros, fmt.Sprintf("linha %d: sensor desconhecido %s/%s", i+1, l.Dispositivo, l.Sensor))
			continue
		}
		ts, err := time.Parse(time.RFC3339, l.Ts)
		if err != nil {
			rel.Rejeitadas++
			rel.Erros = append(rel.Erros, fmt.Sprintf("linha %d: ts fora do RFC3339: %q", i+1, l.Ts))
			continue
		}
		if math.IsNaN(l.Valor) || math.IsInf(l.Valor, 0) {
			rel.Rejeitadas++
			rel.Erros = append(rel.Erros, fmt.Sprintf("linha %d: valor não finito", i+1))
			continue
		}
		rel.Aceitas++
		chave := l.Dispositivo + "/" + l.Sensor
		series[chave] = append(series[chave], ponto{t: ts, valor: Calibrar(cfg, l.Valor)})
		if ts.After(maiorTs) {
			maiorTs = ts
		}
	}
	for _, d := range reg.Dispositivos {
		for _, cfg := range d.Sensores {
			rs := ResumoSensor{
				Dispositivo: d.ID, Sensor: cfg.Nome, Tipo: cfg.Tipo,
				Unidade: cfg.Unidade, Min: cfg.Min, Max: cfg.Max,
				Estado: "sem-dados",
			}
			pts := series[d.ID+"/"+cfg.Nome]
			sort.Slice(pts, func(a, b int) bool { return pts[a].t.Before(pts[b].t) })
			rs.N = len(pts)
			if len(pts) > 0 {
				rs.Menor, rs.Maior = pts[0].valor, pts[0].valor
				soma := 0.0
				for _, p := range pts {
					soma += p.valor
					rs.Menor = math.Min(rs.Menor, p.valor)
					rs.Maior = math.Max(rs.Maior, p.valor)
				}
				rs.Media = soma / float64(len(pts))
				var quad float64
				for _, p := range pts {
					quad += (p.valor - rs.Media) * (p.valor - rs.Media)
				}
				rs.Desvio = math.Sqrt(quad / float64(len(pts)))
				ultimo := pts[len(pts)-1]
				rs.Ultimo = ultimo.valor
				rs.UltimoTs = ultimo.t.Format(time.RFC3339)
				rs.Estado = Classificar(cfg, ultimo.valor)
				rs.Tendencia = tendenciaPorHora(pts)
				rs.Parado = maiorTs.Sub(ultimo.t) > 90*time.Minute
				if rs.Estado != "ok" {
					rel.Alertas = append(rel.Alertas, fmt.Sprintf(
						"%s/%s %s: %.2f %s fora da faixa %.4g–%.4g",
						d.ID, cfg.Nome, rs.Estado, rs.Ultimo, cfg.Unidade, cfg.Min, cfg.Max))
				}
				if rs.Parado {
					rel.Alertas = append(rel.Alertas, fmt.Sprintf(
						"%s/%s parado: última leitura %s", d.ID, cfg.Nome, rs.UltimoTs))
				}
			}
			rel.Sensores = append(rel.Sensores, rs)
		}
	}
	return rel
}

// tendenciaPorHora: inclinação da regressão linear valor ~ horas.
func tendenciaPorHora(pts []ponto) float64 {
	if len(pts) < 2 {
		return 0
	}
	n := float64(len(pts))
	var sx, sy, sxx, sxy float64
	for _, p := range pts {
		x := p.t.Sub(pts[0].t).Hours()
		sx += x
		sy += p.valor
		sxx += x * x
		sxy += x * p.valor
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return 0
	}
	return (n*sxy - sx*sy) / den
}

// Converter entre unidades conhecidas de sensores domésticos/industriais.
func Converter(valor float64, de, para string) (float64, error) {
	de = normalizarUnidade(de)
	para = normalizarUnidade(para)
	if de == para {
		return valor, nil
	}
	// Temperatura via Celsius.
	if ehTemp(de) && ehTemp(para) {
		var c float64
		switch de {
		case "C":
			c = valor
		case "F":
			c = (valor - 32) * 5 / 9
		case "K":
			c = valor - 273.15
		}
		switch para {
		case "C":
			return c, nil
		case "F":
			return c*9/5 + 32, nil
		case "K":
			return c + 273.15, nil
		}
	}
	// Pressão via Pascal.
	pa := map[string]float64{"Pa": 1, "hPa": 100, "kPa": 1000, "bar": 100000, "psi": 6894.757}
	if fDe, ok := pa[de]; ok {
		if fPara, ok := pa[para]; ok {
			return valor * fDe / fPara, nil
		}
	}
	return 0, fmt.Errorf("conversão não suportada: %s → %s (use C/F/K ou Pa/hPa/kPa/bar/psi)", de, para)
}

func normalizarUnidade(u string) string {
	u = strings.TrimSpace(strings.TrimPrefix(u, "°"))
	switch strings.ToLower(u) {
	case "c", "celsius":
		return "C"
	case "f", "fahrenheit":
		return "F"
	case "k", "kelvin":
		return "K"
	case "pa":
		return "Pa"
	case "hpa":
		return "hPa"
	case "kpa":
		return "kPa"
	case "bar":
		return "bar"
	case "psi":
		return "psi"
	}
	return u
}

func ehTemp(u string) bool { return u == "C" || u == "F" || u == "K" }

// FormatarRelatorio: texto pt-BR determinístico para CLI/demo.
func FormatarRelatorio(rel Relatorio) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Leituras: %d no total, %d aceitas, %d rejeitadas\n",
		rel.TotalLeituras, rel.Aceitas, rel.Rejeitadas)
	for _, d := range rel.Dispositivos {
		tok := ""
		if d.TokenMascarado != "" {
			tok = " · token " + d.TokenMascarado
		}
		fmt.Fprintf(&b, "\n%s (%s) — %d sensores%s\n", d.Nome, d.ID, d.Sensores, tok)
		for _, s := range rel.Sensores {
			if s.Dispositivo != d.ID {
				continue
			}
			if s.N == 0 {
				fmt.Fprintf(&b, "  %-14s sem dados (faixa %.4g–%.4g %s)\n", s.Sensor, s.Min, s.Max, s.Unidade)
				continue
			}
			parado := ""
			if s.Parado {
				parado = " · PARADO"
			}
			fmt.Fprintf(&b, "  %-14s %8.2f %-4s [%s] média %.2f · mín %.2f · máx %.2f · σ %.2f · tendência %+.2f/h · n=%d%s\n",
				s.Sensor, s.Ultimo, s.Unidade, s.Estado, s.Media, s.Menor, s.Maior,
				s.Desvio, s.Tendencia, s.N, parado)
		}
	}
	if len(rel.Alertas) > 0 {
		b.WriteString("\nAlertas:\n")
		for _, a := range rel.Alertas {
			fmt.Fprintf(&b, "  ⚠ %s\n", a)
		}
	}
	if len(rel.Erros) > 0 {
		b.WriteString("\nErros de leitura:\n")
		for _, e := range rel.Erros {
			fmt.Fprintf(&b, "  ✗ %s\n", e)
		}
	}
	return b.String()
}
