package main

// Núcleo da Forja: geração determinística de fixtures a partir de um schema
// simples e validação de conjuntos de dados contra esse schema.
// Tudo local, só biblioteca padrão, nenhum acesso à rede.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
)

// ---------- Schema ----------

type Campo struct {
	Nome     string   `json:"nome"`
	Tipo     string   `json:"tipo"` // int, float, bool, nome, email, escolha, data, uuid, palavra, seq, ref
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	MinData  string   `json:"min_data,omitempty"`
	MaxData  string   `json:"max_data,omitempty"`
	Decimais *int     `json:"decimais,omitempty"`
	Opcoes   []string `json:"opcoes,omitempty"`
	Ref      string   `json:"ref,omitempty"` // "entidade.campo"
	Unico    bool     `json:"unico,omitempty"`
}

type Entidade struct {
	Nome   string  `json:"nome"`
	Qtd    int     `json:"qtd"`
	Campos []Campo `json:"campos"`
}

type Schema struct {
	Seed      int64      `json:"seed"`
	Entidades []Entidade `json:"entidades"`
}

type Problema struct {
	Entidade string `json:"entidade"`
	Indice   int    `json:"indice"` // -1 = problema da entidade/conjunto
	Campo    string `json:"campo,omitempty"`
	Detalhe  string `json:"detalhe"`
}

type Resultado struct {
	Seed      int64                       `json:"seed"`
	Series    map[string][]string         `json:"series"`
	Dados     map[string][]map[string]any `json:"dados"`
	Total     int                         `json:"total"`
	SHA256    string                      `json:"sha256"`
	Problemas []Problema                  `json:"problemas"`
	Valido    bool                        `json:"valido"`
}

var tiposValidos = map[string]bool{
	"int": true, "float": true, "bool": true, "nome": true, "email": true,
	"escolha": true, "data": true, "uuid": true, "palavra": true,
	"seq": true, "ref": true,
}

const (
	maxPorEntidade = 10000
	maxTotal       = 50000
	maxTentativas  = 1000
)

// ValidarSchema confere a estrutura do schema antes de forjar qualquer peça.
func ValidarSchema(s Schema) error {
	if len(s.Entidades) == 0 {
		return fmt.Errorf("schema sem entidades")
	}
	vistas := map[string]bool{}
	total := 0
	for _, e := range s.Entidades {
		if strings.TrimSpace(e.Nome) == "" {
			return fmt.Errorf("entidade sem nome")
		}
		if vistas[e.Nome] {
			return fmt.Errorf("entidade duplicada: %s", e.Nome)
		}
		if e.Qtd < 1 || e.Qtd > maxPorEntidade {
			return fmt.Errorf("entidade %s: qtd %d fora de 1..%d", e.Nome, e.Qtd, maxPorEntidade)
		}
		total += e.Qtd
		if total > maxTotal {
			return fmt.Errorf("total de peças acima do teto de %d", maxTotal)
		}
		if len(e.Campos) == 0 {
			return fmt.Errorf("entidade %s sem campos", e.Nome)
		}
		campos := map[string]bool{}
		for _, c := range e.Campos {
			if strings.TrimSpace(c.Nome) == "" {
				return fmt.Errorf("entidade %s: campo sem nome", e.Nome)
			}
			if campos[c.Nome] {
				return fmt.Errorf("entidade %s: campo duplicado %s", e.Nome, c.Nome)
			}
			campos[c.Nome] = true
			if !tiposValidos[c.Tipo] {
				return fmt.Errorf("entidade %s campo %s: tipo desconhecido %q", e.Nome, c.Nome, c.Tipo)
			}
			switch c.Tipo {
			case "int", "float", "seq":
				if c.Min != nil && c.Max != nil && *c.Min > *c.Max {
					return fmt.Errorf("entidade %s campo %s: min maior que max", e.Nome, c.Nome)
				}
				if c.Unico && c.Tipo == "int" && c.Min != nil && c.Max != nil {
					if int64(*c.Max)-int64(*c.Min)+1 < int64(e.Qtd) {
						return fmt.Errorf("entidade %s campo %s: faixa de %d valores não comporta %d peças únicas",
							e.Nome, c.Nome, int64(*c.Max)-int64(*c.Min)+1, e.Qtd)
					}
				}
			case "escolha":
				if len(c.Opcoes) == 0 {
					return fmt.Errorf("entidade %s campo %s: escolha sem opções", e.Nome, c.Nome)
				}
				if c.Unico && len(c.Opcoes) < e.Qtd {
					return fmt.Errorf("entidade %s campo %s: %d opções não comportam %d peças únicas",
						e.Nome, c.Nome, len(c.Opcoes), e.Qtd)
				}
			case "data":
				ini, fim, err := faixaData(c)
				if err != nil {
					return fmt.Errorf("entidade %s campo %s: %v", e.Nome, c.Nome, err)
				}
				if fim.Before(ini) {
					return fmt.Errorf("entidade %s campo %s: max_data antes de min_data", e.Nome, c.Nome)
				}
			case "ref":
				partes := strings.Split(c.Ref, ".")
				if len(partes) != 2 || partes[0] == "" || partes[1] == "" {
					return fmt.Errorf("entidade %s campo %s: ref deve ser \"entidade.campo\", veio %q", e.Nome, c.Nome, c.Ref)
				}
				if !vistas[partes[0]] {
					return fmt.Errorf("entidade %s campo %s: ref para %q, que ainda não foi forjada (declare-a antes)", e.Nome, c.Nome, partes[0])
				}
			}
			if c.Decimais != nil && (*c.Decimais < 0 || *c.Decimais > 10) {
				return fmt.Errorf("entidade %s campo %s: decimais fora de 0..10", e.Nome, c.Nome)
			}
		}
		vistas[e.Nome] = true
	}
	return nil
}

func faixaData(c Campo) (time.Time, time.Time, error) {
	iniS, fimS := c.MinData, c.MaxData
	if iniS == "" {
		iniS = "2020-01-01"
	}
	if fimS == "" {
		fimS = "2029-12-31"
	}
	ini, err := time.Parse("2006-01-02", iniS)
	if err != nil {
		return ini, ini, fmt.Errorf("min_data inválida %q (use AAAA-MM-DD)", iniS)
	}
	fim, err := time.Parse("2006-01-02", fimS)
	if err != nil {
		return ini, fim, fmt.Errorf("max_data inválida %q (use AAAA-MM-DD)", fimS)
	}
	return ini, fim, nil
}

// ---------- PRNG determinístico (splitmix64) ----------

type rng struct{ estado uint64 }

func novoRNG(seed int64, sal string) *rng {
	// Mistura seed + nome da entidade: acrescentar uma entidade ao fim do
	// schema não embaralha as peças das entidades anteriores.
	h := sha256.Sum256([]byte(fmt.Sprintf("ara443:%d:%s", seed, sal)))
	var e uint64
	for i := 0; i < 8; i++ {
		e = e<<8 | uint64(h[i])
	}
	return &rng{estado: e}
}

func (r *rng) next() uint64 {
	r.estado += 0x9E3779B97F4A7C15
	z := r.estado
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// intn devolve [0,n) sem viés de módulo (rejeição).
func (r *rng) intn(n int64) int64 {
	if n <= 0 {
		return 0
	}
	limite := uint64(math.MaxUint64) - uint64(math.MaxUint64)%uint64(n)
	for {
		v := r.next()
		if v < limite {
			return int64(v % uint64(n))
		}
	}
}

func (r *rng) float64() float64 {
	return float64(r.next()>>11) / (1 << 53)
}

func (r *rng) escolha(lista []string) string {
	return lista[r.intn(int64(len(lista)))]
}

// ---------- Vocabulário (fictício, pt-BR) ----------

var prenomes = []string{"Ana", "Bruno", "Carla", "Diego", "Elisa", "Fabio", "Gabi", "Heitor",
	"Igor", "Julia", "Kaique", "Lara", "Mario", "Nina", "Otavio", "Paula", "Rafael", "Sofia",
	"Tiago", "Vera", "Wagner", "Yasmin", "Andre", "Beatriz", "Caio", "Dora"}
var sobrenomes = []string{"Almeida", "Barros", "Cardoso", "Duarte", "Esteves", "Farias",
	"Gomes", "Harada", "Ibrahim", "Junqueira", "Klein", "Lacerda", "Moraes", "Nogueira",
	"Oliveira", "Pacheco", "Queiroz", "Ribeiro", "Sales", "Teixeira", "Uchoa", "Vasques"}
var palavras = []string{"bigorna", "brasa", "molde", "martelo", "fole", "tenaz", "lima",
	"têmpera", "lingote", "escória", "fornalha", "cinzel", "rebites", "lâmina", "engrenagem",
	"parafuso", "mola", "eixo", "polia", "corrente", "solda", "fundição", "torno", "prensa"}

func semAcento(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		switch r {
		case 'á', 'à', 'â', 'ã':
			b.WriteRune('a')
		case 'é', 'ê':
			b.WriteRune('e')
		case 'í':
			b.WriteRune('i')
		case 'ó', 'ô', 'õ':
			b.WriteRune('o')
		case 'ú':
			b.WriteRune('u')
		case 'ç':
			b.WriteRune('c')
		default:
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
	}
	return b.String()
}

// ---------- Geração ----------

func numeroSerie(seed int64, entidade string, indice int) string {
	return fmt.Sprintf("FORJA-%d-%s-%03d", seed, strings.ToUpper(semAcento(entidade)), indice+1)
}

func gerarValor(r *rng, c Campo, indice int, dados map[string][]map[string]any) (any, error) {
	switch c.Tipo {
	case "seq":
		base := int64(1)
		if c.Min != nil {
			base = int64(*c.Min)
		}
		return base + int64(indice), nil
	case "int":
		lo, hi := int64(0), int64(100)
		if c.Min != nil {
			lo = int64(*c.Min)
		}
		if c.Max != nil {
			hi = int64(*c.Max)
		}
		return lo + r.intn(hi-lo+1), nil
	case "float":
		lo, hi := 0.0, 100.0
		if c.Min != nil {
			lo = *c.Min
		}
		if c.Max != nil {
			hi = *c.Max
		}
		dec := 2
		if c.Decimais != nil {
			dec = *c.Decimais
		}
		v := lo + r.float64()*(hi-lo)
		p := math.Pow(10, float64(dec))
		return math.Round(v*p) / p, nil
	case "bool":
		return r.intn(2) == 1, nil
	case "nome":
		return r.escolha(prenomes) + " " + r.escolha(sobrenomes), nil
	case "email":
		return fmt.Sprintf("%s.%s%d@exemplo.test",
			semAcento(r.escolha(prenomes)), semAcento(r.escolha(sobrenomes)), r.intn(1000)), nil
	case "escolha":
		return r.escolha(c.Opcoes), nil
	case "palavra":
		return r.escolha(palavras), nil
	case "data":
		ini, fim, err := faixaData(c)
		if err != nil {
			return nil, err
		}
		dias := int64(fim.Sub(ini).Hours()/24) + 1
		return ini.AddDate(0, 0, int(r.intn(dias))).Format("2006-01-02"), nil
	case "uuid":
		var b [16]byte
		for i := 0; i < 16; i += 8 {
			v := r.next()
			for j := 0; j < 8; j++ {
				b[i+j] = byte(v >> (8 * j))
			}
		}
		b[6] = (b[6] & 0x0f) | 0x40
		b[8] = (b[8] & 0x3f) | 0x80
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
	case "ref":
		partes := strings.Split(c.Ref, ".")
		origem := dados[partes[0]]
		if len(origem) == 0 {
			return nil, fmt.Errorf("ref %s: entidade de origem vazia", c.Ref)
		}
		v, ok := origem[r.intn(int64(len(origem)))][partes[1]]
		if !ok {
			return nil, fmt.Errorf("ref %s: campo inexistente na origem", c.Ref)
		}
		return v, nil
	}
	return nil, fmt.Errorf("tipo desconhecido %q", c.Tipo)
}

// Gerar forja o lote inteiro e já valida o resultado contra o schema.
func Gerar(s Schema) (Resultado, error) {
	if err := ValidarSchema(s); err != nil {
		return Resultado{}, err
	}
	dados := map[string][]map[string]any{}
	series := map[string][]string{}
	total := 0
	for _, e := range s.Entidades {
		r := novoRNG(s.Seed, e.Nome)
		usados := map[string]map[string]bool{}
		for _, c := range e.Campos {
			if c.Unico {
				usados[c.Nome] = map[string]bool{}
			}
		}
		registros := make([]map[string]any, 0, e.Qtd)
		for i := 0; i < e.Qtd; i++ {
			reg := map[string]any{}
			for _, c := range e.Campos {
				var v any
				for tent := 0; ; tent++ {
					var err error
					v, err = gerarValor(r, c, i, dados)
					if err != nil {
						return Resultado{}, fmt.Errorf("entidade %s campo %s: %w", e.Nome, c.Nome, err)
					}
					if !c.Unico {
						break
					}
					chave := fmt.Sprintf("%#v", v)
					if !usados[c.Nome][chave] {
						usados[c.Nome][chave] = true
						break
					}
					if tent >= maxTentativas {
						return Resultado{}, fmt.Errorf("entidade %s campo %s: não consegui valor único após %d tentativas (molde apertado demais)", e.Nome, c.Nome, maxTentativas)
					}
				}
				reg[c.Nome] = v
			}
			registros = append(registros, reg)
			series[e.Nome] = append(series[e.Nome], numeroSerie(s.Seed, e.Nome, i))
		}
		dados[e.Nome] = registros
		total += e.Qtd
	}
	problemas := ValidarDados(s, dados)
	res := Resultado{
		Seed: s.Seed, Series: series, Dados: dados, Total: total,
		Problemas: problemas, Valido: len(problemas) == 0,
	}
	res.SHA256 = HashDados(dados)
	return res, nil
}

// HashDados é o SHA-256 do JSON canônico (chaves ordenadas pelo encoding/json).
func HashDados(dados map[string][]map[string]any) string {
	b, _ := json.Marshal(dados)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// ---------- Validação de dados contra o schema ----------

func comoNumero(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int64:
		return float64(n), true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	}
	return 0, false
}

func ValidarDados(s Schema, dados map[string][]map[string]any) []Problema {
	problemas := []Problema{}
	add := func(ent string, idx int, campo, detalhe string) {
		problemas = append(problemas, Problema{Entidade: ent, Indice: idx, Campo: campo, Detalhe: detalhe})
	}
	porNome := map[string]Entidade{}
	for _, e := range s.Entidades {
		porNome[e.Nome] = e
	}
	for nome := range dados {
		if _, ok := porNome[nome]; !ok {
			add(nome, -1, "", "entidade não consta no schema")
		}
	}
	// Conjuntos de valores referenciáveis, montados na ordem do schema.
	referenciaveis := map[string]map[string]bool{}
	for _, e := range s.Entidades {
		registros, ok := dados[e.Nome]
		if !ok {
			add(e.Nome, -1, "", "entidade ausente nos dados")
			continue
		}
		if len(registros) != e.Qtd {
			add(e.Nome, -1, "", fmt.Sprintf("esperava %d peças, vieram %d", e.Qtd, len(registros)))
		}
		unicos := map[string]map[string]int{}
		for _, c := range e.Campos {
			if c.Unico {
				unicos[c.Nome] = map[string]int{}
			}
		}
		for i, reg := range registros {
			for chave := range reg {
				achou := false
				for _, c := range e.Campos {
					if c.Nome == chave {
						achou = true
					}
				}
				if !achou {
					add(e.Nome, i, chave, "campo não consta no schema")
				}
			}
			for _, c := range e.Campos {
				v, presente := reg[c.Nome]
				if !presente {
					add(e.Nome, i, c.Nome, "campo ausente")
					continue
				}
				validarValor(add, e.Nome, i, c, v, referenciaveis)
				if c.Unico {
					chave := fmt.Sprintf("%#v", v)
					if anterior, dup := unicos[c.Nome][chave]; dup {
						add(e.Nome, i, c.Nome, fmt.Sprintf("valor duplicado (já apareceu na peça %d)", anterior+1))
					} else {
						unicos[c.Nome][chave] = i
					}
				}
			}
		}
		for _, c := range e.Campos {
			conjunto := map[string]bool{}
			for _, reg := range registros {
				if v, ok := reg[c.Nome]; ok {
					conjunto[fmt.Sprintf("%#v", v)] = true
				}
			}
			referenciaveis[e.Nome+"."+c.Nome] = conjunto
		}
	}
	sort.SliceStable(problemas, func(a, b int) bool {
		if problemas[a].Entidade != problemas[b].Entidade {
			return problemas[a].Entidade < problemas[b].Entidade
		}
		if problemas[a].Indice != problemas[b].Indice {
			return problemas[a].Indice < problemas[b].Indice
		}
		return problemas[a].Campo < problemas[b].Campo
	})
	return problemas
}

func validarValor(add func(string, int, string, string), ent string, i int, c Campo, v any, refs map[string]map[string]bool) {
	switch c.Tipo {
	case "int", "seq":
		n, ok := comoNumero(v)
		if !ok || n != math.Trunc(n) {
			add(ent, i, c.Nome, fmt.Sprintf("esperava inteiro, veio %v", v))
			return
		}
		if c.Min != nil && n < *c.Min {
			add(ent, i, c.Nome, fmt.Sprintf("%v abaixo do mínimo %v", n, *c.Min))
		}
		if c.Max != nil && n > *c.Max {
			add(ent, i, c.Nome, fmt.Sprintf("%v acima do máximo %v", n, *c.Max))
		}
	case "float":
		n, ok := comoNumero(v)
		if !ok {
			add(ent, i, c.Nome, fmt.Sprintf("esperava número, veio %v", v))
			return
		}
		if c.Min != nil && n < *c.Min {
			add(ent, i, c.Nome, fmt.Sprintf("%v abaixo do mínimo %v", n, *c.Min))
		}
		if c.Max != nil && n > *c.Max {
			add(ent, i, c.Nome, fmt.Sprintf("%v acima do máximo %v", n, *c.Max))
		}
	case "bool":
		if _, ok := v.(bool); !ok {
			add(ent, i, c.Nome, fmt.Sprintf("esperava booleano, veio %v", v))
		}
	case "nome", "palavra", "uuid":
		txt, ok := v.(string)
		if !ok || strings.TrimSpace(txt) == "" {
			add(ent, i, c.Nome, "esperava texto não vazio")
		}
	case "email":
		txt, ok := v.(string)
		if !ok || !strings.Contains(txt, "@") || strings.HasPrefix(txt, "@") || strings.HasSuffix(txt, "@") {
			add(ent, i, c.Nome, fmt.Sprintf("e-mail malformado: %v", v))
		}
	case "escolha":
		txt, ok := v.(string)
		if !ok {
			add(ent, i, c.Nome, fmt.Sprintf("esperava texto, veio %v", v))
			return
		}
		achou := false
		for _, op := range c.Opcoes {
			if op == txt {
				achou = true
			}
		}
		if !achou {
			add(ent, i, c.Nome, fmt.Sprintf("%q fora das opções do molde", txt))
		}
	case "data":
		txt, ok := v.(string)
		if !ok {
			add(ent, i, c.Nome, fmt.Sprintf("esperava data AAAA-MM-DD, veio %v", v))
			return
		}
		d, err := time.Parse("2006-01-02", txt)
		if err != nil {
			add(ent, i, c.Nome, fmt.Sprintf("data inválida %q", txt))
			return
		}
		ini, fim, _ := faixaData(c)
		if d.Before(ini) || d.After(fim) {
			add(ent, i, c.Nome, fmt.Sprintf("data %s fora da faixa %s..%s", txt, ini.Format("2006-01-02"), fim.Format("2006-01-02")))
		}
	case "ref":
		conjunto, ok := refs[c.Ref]
		if !ok || !conjunto[fmt.Sprintf("%#v", v)] {
			add(ent, i, c.Nome, fmt.Sprintf("referência quebrada: %v não existe em %s", v, c.Ref))
		}
	}
}

// ---------- Demo determinística ----------

func f64(v float64) *float64 { return &v }
func iptr(v int) *int        { return &v }

func SchemaDemo() Schema {
	return Schema{
		Seed: 443,
		Entidades: []Entidade{
			{Nome: "cliente", Qtd: 6, Campos: []Campo{
				{Nome: "id", Tipo: "seq", Min: f64(1), Unico: true},
				{Nome: "nome", Tipo: "nome"},
				{Nome: "email", Tipo: "email", Unico: true},
				{Nome: "idade", Tipo: "int", Min: f64(18), Max: f64(90)},
				{Nome: "cidade", Tipo: "escolha", Opcoes: []string{"São Paulo", "Recife", "Curitiba", "Belém", "Goiânia"}},
				{Nome: "ativo", Tipo: "bool"},
			}},
			{Nome: "produto", Qtd: 5, Campos: []Campo{
				{Nome: "id", Tipo: "seq", Min: f64(101), Unico: true},
				{Nome: "nome", Tipo: "palavra", Unico: true},
				{Nome: "preco", Tipo: "float", Min: f64(5), Max: f64(500), Decimais: iptr(2)},
				{Nome: "estoque", Tipo: "int", Min: f64(0), Max: f64(200)},
			}},
			{Nome: "pedido", Qtd: 8, Campos: []Campo{
				{Nome: "id", Tipo: "seq", Min: f64(9001), Unico: true},
				{Nome: "cliente_id", Tipo: "ref", Ref: "cliente.id"},
				{Nome: "produto_id", Tipo: "ref", Ref: "produto.id"},
				{Nome: "quantidade", Tipo: "int", Min: f64(1), Max: f64(5)},
				{Nome: "feito_em", Tipo: "data", MinData: "2026-01-01", MaxData: "2026-12-31"},
				{Nome: "codigo", Tipo: "uuid", Unico: true},
			}},
		},
	}
}
