// ARA 620 · Ponte IoT — sensores e dispositivos sob o seu teto.
// Local e privado: só biblioteca padrão do Go, sem nuvem. Integração
// externa apenas no comando `coletar`, com URL indicada pelo usuário.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const versao = "1.0.0"
const portaPadrao = 6200

const ajuda = `ARA 620 · Ponte IoT 1.0.0
Sensores e dispositivos sob o seu teto — painel de caldeira local.

Uso:
  ./bin/ara620 demo                 demonstração offline determinística
  ./bin/ara620 demo --json          a mesma demo em JSON
  ./bin/ara620 analisar registro.json leituras.jsonl
                                    calibra, classifica e resume sensores
  ./bin/ara620 converter 82.4 C F   converte unidades (C/F/K, Pa/hPa/kPa/bar/psi)
  ./bin/ara620 coletar --url URL --registro registro.json
                                    busca leituras JSONL na URL QUE VOCÊ indicar
                                    (token opcional em ARA620_TOKEN, sempre mascarado)
  ./bin/ara620 grafico [arquivo]    SVG determinístico da demo
  ./bin/ara620 serve [--porta 6200] painel em http://127.0.0.1:6200/
  ./bin/ara620 --version | --help

Nada sai da máquina fora do coletar explícito. Demo e testes: offline.
`

func main() {
	if err := executar(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string, saida io.Writer) error {
	if len(args) == 0 {
		fmt.Fprint(saida, ajuda)
		return nil
	}
	switch args[0] {
	case "--help", "-h", "help", "ajuda":
		fmt.Fprint(saida, ajuda)
	case "--version", "-v", "versao", "version":
		fmt.Fprintf(saida, "ara620 %s\n", versao)
	case "demo":
		rel := relatorioDemo()
		if len(args) > 1 && args[1] == "--json" {
			enc := json.NewEncoder(saida)
			enc.SetIndent("", "  ")
			return enc.Encode(rel)
		}
		fmt.Fprintln(saida, "ARA 620 · Ponte IoT — demo offline (caldeira, estufa, aquário, rack)")
		fmt.Fprint(saida, FormatarRelatorio(rel))
	case "analisar":
		if len(args) != 3 {
			return fmt.Errorf("uso: analisar registro.json leituras.jsonl")
		}
		reg, err := lerArquivoRegistro(args[1])
		if err != nil {
			return err
		}
		dados, err := os.ReadFile(args[2])
		if err != nil {
			return err
		}
		fmt.Fprint(saida, FormatarRelatorio(Analisar(reg, string(dados))))
	case "converter":
		if len(args) != 4 {
			return fmt.Errorf("uso: converter <valor> <de> <para>  (ex.: converter 82.4 C F)")
		}
		valor, err := strconv.ParseFloat(strings.Replace(args[1], ",", ".", 1), 64)
		if err != nil {
			return fmt.Errorf("valor inválido: %q", args[1])
		}
		res, err := Converter(valor, args[2], args[3])
		if err != nil {
			return err
		}
		fmt.Fprintf(saida, "%.4g %s = %.4f %s\n", valor, args[2], res, args[3])
	case "coletar":
		return coletar(args[1:], saida)
	case "grafico":
		svg := GerarGrafico()
		if len(args) > 1 {
			return os.WriteFile(args[1], []byte(svg), 0o644)
		}
		fmt.Fprint(saida, svg)
	case "serve":
		porta := portaPadrao
		for i := 1; i+1 < len(args); i++ {
			if args[i] == "--porta" {
				p, err := strconv.Atoi(args[i+1])
				if err != nil || p < 1 || p > 65535 {
					return fmt.Errorf("porta inválida: %q", args[i+1])
				}
				porta = p
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s (veja --help)", args[0])
	}
	return nil
}

func lerArquivoRegistro(caminho string) (Registro, error) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return Registro{}, err
	}
	return LerRegistro(string(dados))
}

// coletar é o ÚNICO caminho de rede: URL explícita do usuário, token
// opcional vindo do ambiente e sempre mascarado na saída.
func coletar(args []string, saida io.Writer) error {
	var endereco, registro string
	for i := 0; i+1 < len(args); i++ {
		switch args[i] {
		case "--url":
			endereco = args[i+1]
		case "--registro":
			registro = args[i+1]
		}
	}
	if endereco == "" || registro == "" {
		return fmt.Errorf("uso: coletar --url URL --registro registro.json")
	}
	u, err := url.Parse(endereco)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("URL inválida (esperado http(s)://...): %q", endereco)
	}
	reg, err := lerArquivoRegistro(registro)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodGet, endereco, nil)
	if err != nil {
		return err
	}
	token := os.Getenv("ARA620_TOKEN")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	cliente := &http.Client{Timeout: 15 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return fmt.Errorf("coleta falhou: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("coleta falhou: HTTP %d", resp.StatusCode)
	}
	corpo, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	mascara := "sem token"
	if token != "" {
		mascara = "token " + Mascarar(token)
	}
	fmt.Fprintf(saida, "Coletado de %s (%s) — análise local:\n", u.Host, mascara)
	fmt.Fprint(saida, FormatarRelatorio(Analisar(reg, string(corpo))))
	return nil
}
