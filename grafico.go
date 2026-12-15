package main

import (
	"fmt"
	"math"
	"strings"
)

// GerarGrafico desenha, em SVG determinístico, a última leitura de cada
// sensor da demo dentro da sua faixa segura (trilho com marcador).
func GerarGrafico() string {
	rel := relatorioDemo()
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#1d2126"/>` + "\n")
	b.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#e8c877">ARA 620 · Ponte IoT — última leitura na faixa segura</text>` + "\n")
	b.WriteString(`<text x="40" y="74" font-family="monospace" font-size="13" fill="#9fb0bd">demo offline · 4 dispositivos · 8 sensores · verde ok · âmbar alerta · vermelho crítico</text>` + "\n")
	cores := map[string]string{"ok": "#7fb069", "alerta": "#e0a458", "critico": "#d64545", "sem-dados": "#666"}
	y := 118.0
	for _, s := range rel.Sensores {
		rotulo := s.Dispositivo + "/" + s.Sensor
		fmt.Fprintf(&b, `<text x="40" y="%.1f" font-family="monospace" font-size="13" fill="#e6e1d3">%s</text>`+"\n", y+4, rotulo)
		// trilho: escala de min-20%faixa até max+20%faixa; faixa segura destacada
		faixa := s.Max - s.Min
		lo, hi := s.Min-0.2*faixa, s.Max+0.2*faixa
		x0, largura := 270.0, 360.0
		pos := func(v float64) float64 { return x0 + (v-lo)/(hi-lo)*largura }
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="10" rx="5" fill="#39424c"/>`+"\n", x0, y-5, largura)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="10" rx="5" fill="#4c6b57"/>`+"\n", pos(s.Min), y-5, pos(s.Max)-pos(s.Min))
		mx := math.Max(x0, math.Min(x0+largura, pos(s.Ultimo)))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="8" fill="%s" stroke="#14181d" stroke-width="2"/>`+"\n", mx, y, cores[s.Estado])
		fmt.Fprintf(&b, `<text x="648" y="%.1f" font-family="monospace" font-size="13" fill="#e6e1d3">%.2f %s [%s]</text>`+"\n", y+4, s.Ultimo, s.Unidade, s.Estado)
		y += 40
	}
	b.WriteString(`<text x="40" y="438" font-family="monospace" font-size="12" fill="#9fb0bd">gerado pelo próprio ARA 620 · comando grafico · sem rede</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
