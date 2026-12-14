package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const ajuda = `ARA 443 · Forja — dados de teste determinísticos, forjados na sua máquina

Uso:
  ./bin/ara443 demo                     forja o lote de exemplo (seed 443) e valida
  ./bin/ara443 scan <schema.json> [seed]  gera fixtures a partir do schema
  ./bin/ara443 scan gerar <schema.json> [seed]
  ./bin/ara443 scan validar <schema.json> <dados.json>
  ./bin/ara443 serve                    interface web em http://127.0.0.1:4430
  ./bin/ara443 grafico [saida.svg]      regenera assets/grafico.svg da demo
  ./bin/ara443 help                     esta ajuda

Schema (JSON): {"seed":443,"entidades":[{"nome":"cliente","qtd":6,"campos":[
  {"nome":"id","tipo":"seq","min":1,"unico":true},
  {"nome":"email","tipo":"email","unico":true},
  {"nome":"idade","tipo":"int","min":18,"max":90}]}]}
Tipos: int float bool nome email escolha data uuid palavra seq ref
Mesma seed + mesmo schema = mesmas peças, byte a byte. Nada sai da máquina.
`

func main() {
	if err := rodar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ara443:", err)
		os.Exit(1)
	}
}

func rodar(args []string) error {
	if len(args) == 0 {
		fmt.Print(ajuda)
		return nil
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Print(ajuda)
		return nil
	case "demo":
		res, err := Gerar(SchemaDemo())
		if err != nil {
			return err
		}
		imprimir(SchemaDemo(), res)
		return nil
	case "scan":
		return comandoScan(args[1:])
	case "serve":
		return servir()
	case "grafico":
		saida := filepath.Join(raiz(), "assets", "grafico.svg")
		if len(args) > 1 {
			saida = args[1]
		}
		svg, err := GraficoDemo()
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(saida), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(saida, []byte(svg), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", saida)
		return nil
	default:
		return fmt.Errorf("comando desconhecido %q (tente: demo, scan, serve, grafico, help)", args[0])
	}
}

func raiz() string {
	if r := os.Getenv("ARA443_ROOT"); r != "" {
		return r
	}
	wd, _ := os.Getwd()
	return wd
}

func lerSchema(caminho string) (Schema, error) {
	b, err := os.ReadFile(caminho)
	if err != nil {
		return Schema{}, err
	}
	var s Schema
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Schema{}, fmt.Errorf("schema %s: %w", caminho, err)
	}
	return s, nil
}

func comandoScan(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("scan precisa de um schema: ./bin/ara443 scan <schema.json> [seed]")
	}
	modo := "gerar"
	if args[0] == "gerar" || args[0] == "validar" {
		modo = args[0]
		args = args[1:]
	}
	if len(args) == 0 {
		return fmt.Errorf("scan %s precisa do arquivo do schema", modo)
	}
	schema, err := lerSchema(args[0])
	if err != nil {
		return err
	}
	if modo == "validar" {
		if len(args) < 2 {
			return fmt.Errorf("scan validar precisa também do arquivo de dados")
		}
		b, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var dados map[string][]map[string]any
		if err := json.Unmarshal(b, &dados); err != nil {
			// Aceita também a saída completa do gerar (objeto com "dados").
			var embrulho struct {
				Dados map[string][]map[string]any `json:"dados"`
			}
			if err2 := json.Unmarshal(b, &embrulho); err2 != nil || embrulho.Dados == nil {
				return fmt.Errorf("dados %s: %w", args[1], err)
			}
			dados = embrulho.Dados
		}
		if err := ValidarSchema(schema); err != nil {
			return err
		}
		problemas := ValidarDados(schema, dados)
		if len(problemas) == 0 {
			fmt.Printf("válido: nenhuma trinca encontrada (seed do schema: %d)\n", schema.Seed)
			return nil
		}
		for _, p := range problemas {
			onde := "conjunto"
			if p.Indice >= 0 {
				onde = fmt.Sprintf("peça %d", p.Indice+1)
			}
			fmt.Printf("trinca: %s %s campo %s — %s\n", p.Entidade, onde, p.Campo, p.Detalhe)
		}
		return fmt.Errorf("%d problema(s) de validação", len(problemas))
	}
	if len(args) > 1 {
		seed, err := strconv.ParseInt(args[1], 10, 64)
		if err != nil {
			return fmt.Errorf("seed inválida %q", args[1])
		}
		schema.Seed = seed
	}
	res, err := Gerar(schema)
	if err != nil {
		return err
	}
	imprimir(schema, res)
	if !res.Valido {
		return fmt.Errorf("lote gerado com %d problema(s)", len(res.Problemas))
	}
	return nil
}

func imprimir(schema Schema, res Resultado) {
	fmt.Printf("ARA 443 · Forja — lote da seed %d: %d peças em %d moldes\n",
		res.Seed, res.Total, len(schema.Entidades))
	for _, e := range schema.Entidades {
		fmt.Printf("\n== molde %s (%d peças) ==\n", e.Nome, e.Qtd)
		for i, reg := range res.Dados[e.Nome] {
			partes := make([]string, 0, len(e.Campos))
			for _, c := range e.Campos {
				partes = append(partes, fmt.Sprintf("%s=%v", c.Nome, reg[c.Nome]))
			}
			fmt.Printf("%s  %s\n", res.Series[e.Nome][i], strings.Join(partes, "  "))
		}
	}
	fmt.Printf("\nsha256 dos dados: %s\n", res.SHA256)
	if res.Valido {
		fmt.Println("validação: nenhuma trinca — unicidade, faixas e referências conferem")
	} else {
		nomes := []string{}
		for _, p := range res.Problemas {
			nomes = append(nomes, fmt.Sprintf("%s/%s: %s", p.Entidade, p.Campo, p.Detalhe))
		}
		sort.Strings(nomes)
		fmt.Println("validação: TRINCAS —", strings.Join(nomes, "; "))
	}
	fmt.Println("mesma seed + mesmo schema = mesmo lote, byte a byte")
}
