package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func quase(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestMascarar(t *testing.T) {
	if got := Mascarar("iot-demo-caldeira-7f3a"); got != "••••7f3a" {
		t.Fatalf("Mascarar = %q", got)
	}
	if got := Mascarar("abc"); got != "••••" {
		t.Fatalf("Mascarar curto = %q", got)
	}
}

func TestLerRegistroValida(t *testing.T) {
	if _, err := LerRegistro(registroDemo); err != nil {
		t.Fatal(err)
	}
	ruins := []string{
		`{"dispositivos":[]}`,
		`{"dispositivos":[{"id":"a","nome":"A","sensores":[]}]}`,
		`{"dispositivos":[{"id":"a","nome":"A","sensores":[{"nome":"t","tipo":"temperatura","unidade":"°C","min":10,"max":10}]}]}`,
		`{"dispositivos":[{"id":"a","nome":"A","sensores":[{"nome":"t","tipo":"x","unidade":"u","min":0,"max":1}]},{"id":"a","nome":"B","sensores":[{"nome":"t","tipo":"x","unidade":"u","min":0,"max":1}]}]}`,
		`não json`,
	}
	for _, r := range ruins {
		if _, err := LerRegistro(r); err == nil {
			t.Fatalf("esperava erro para %s", r)
		}
	}
}

func TestCalibrarEClassificar(t *testing.T) {
	cfg := SensorCfg{Min: 60, Max: 90, Calibracao: Calibracao{Deslocamento: 0.6, Escala: 1}}
	if !quase(Calibrar(cfg, 81.8), 82.4) {
		t.Fatal("calibração errada")
	}
	casos := map[float64]string{75: "ok", 60: "ok", 90: "ok", 92: "alerta", 57.5: "alerta", 95: "critico", 50: "critico"}
	for v, esperado := range casos {
		if got := Classificar(cfg, v); got != esperado {
			t.Fatalf("Classificar(%v) = %s, esperado %s", v, got, esperado)
		}
	}
}

func TestDemoValores(t *testing.T) {
	rel := relatorioDemo()
	if rel.TotalLeituras != 39 || rel.Aceitas != 37 || rel.Rejeitadas != 2 {
		t.Fatalf("totais = %d/%d/%d", rel.TotalLeituras, rel.Aceitas, rel.Rejeitadas)
	}
	if len(rel.Dispositivos) != 4 || len(rel.Sensores) != 8 {
		t.Fatalf("dispositivos/sensores = %d/%d", len(rel.Dispositivos), len(rel.Sensores))
	}
	porChave := map[string]ResumoSensor{}
	for _, s := range rel.Sensores {
		porChave[s.Dispositivo+"/"+s.Sensor] = s
	}
	pressao := porChave["caldeira-01/pressao"]
	if pressao.Estado != "critico" || !quase(pressao.Ultimo, 268) || !quase(pressao.Media, 219.6) {
		t.Fatalf("pressão = %+v", pressao)
	}
	if got := porChave["estufa-02/umidade"].Estado; got != "alerta" {
		t.Fatalf("umidade estado = %s", got)
	}
	ph := porChave["aquario-03/ph"]
	if !ph.Parado || ph.N != 2 {
		t.Fatalf("ph deveria estar parado: %+v", ph)
	}
	temp := porChave["caldeira-01/temperatura"]
	if !quase(temp.Ultimo, 82.4) || temp.Tendencia <= 2.5 || temp.Tendencia >= 2.8 {
		t.Fatalf("temperatura caldeira = %+v", temp)
	}
	if len(rel.Alertas) != 3 {
		t.Fatalf("alertas = %v", rel.Alertas)
	}
	// Token nunca inteiro no relatório formatado.
	texto := FormatarRelatorio(rel)
	if strings.Contains(texto, "iot-demo") || !strings.Contains(texto, "••••7f3a") {
		t.Fatal("token vazou ou máscara ausente")
	}
}

func TestExemploIgualDemo(t *testing.T) {
	reg, err := os.ReadFile("exemplo/dispositivos.json")
	if err != nil {
		t.Fatal(err)
	}
	leit, err := os.ReadFile("exemplo/leituras.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	if string(reg) != registroDemo || string(leit) != leiturasDemo {
		t.Fatal("exemplo/ divergiu da demo embutida")
	}
}

func TestAnalisarRejeitaSemAbortar(t *testing.T) {
	reg, _ := LerRegistro(registroDemo)
	rel := Analisar(reg, "{\"dispositivo\":\"caldeira-01\",\"sensor\":\"pressao\",\"valor\":200,\"ts\":\"ontem\"}\n\n{\"dispositivo\":\"caldeira-01\",\"sensor\":\"pressao\",\"valor\":200,\"ts\":\"2026-12-15T10:00:00-03:00\"}\n")
	if rel.Aceitas != 1 || rel.Rejeitadas != 1 || len(rel.Erros) != 1 {
		t.Fatalf("rel = %+v", rel)
	}
}

func TestConverter(t *testing.T) {
	casos := []struct {
		v       float64
		de, par string
		espera  float64
	}{
		{100, "C", "F", 212}, {32, "F", "C", 0}, {0, "C", "K", 273.15},
		{1, "bar", "kPa", 100}, {1013.25, "hPa", "Pa", 101325}, {82.4, "°C", "F", 180.32},
	}
	for _, c := range casos {
		got, err := Converter(c.v, c.de, c.par)
		if err != nil || math.Abs(got-c.espera) > 1e-6 {
			t.Fatalf("Converter(%v,%s,%s) = %v, %v", c.v, c.de, c.par, got, err)
		}
	}
	if _, err := Converter(1, "C", "kPa"); err == nil {
		t.Fatal("conversão cruzada deveria falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GerarGrafico(), GerarGrafico()
	if a != b || !strings.Contains(a, "268.00 kPa [critico]") || !strings.HasPrefix(a, "<svg") {
		t.Fatal("grafico não determinístico ou sem valor da demo")
	}
}
