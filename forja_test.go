package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDemoDeterministicaMesmaSeedMesmosDados(t *testing.T) {
	a, err := Gerar(SchemaDemo())
	if err != nil {
		t.Fatal(err)
	}
	b, err := Gerar(SchemaDemo())
	if err != nil {
		t.Fatal(err)
	}
	if a.SHA256 != b.SHA256 {
		t.Fatalf("hashes diferem: %s vs %s", a.SHA256, b.SHA256)
	}
	ja, _ := json.Marshal(a.Dados)
	jb, _ := json.Marshal(b.Dados)
	if string(ja) != string(jb) {
		t.Fatal("JSON dos dados difere entre duas forjadas da mesma seed")
	}
}

func TestAncoraHashDemo(t *testing.T) {
	res, err := Gerar(SchemaDemo())
	if err != nil {
		t.Fatal(err)
	}
	const esperado = "2402a3d04e43de44772c678fabbfa0003a111d022587dc1e858c03f8453f969f"
	if res.SHA256 != esperado {
		t.Fatalf("hash-âncora mudou: %s (esperado %s)", res.SHA256, esperado)
	}
	if res.Total != 19 || !res.Valido || len(res.Problemas) != 0 {
		t.Fatalf("demo deveria ter 19 peças válidas: %+v", res)
	}
}

func TestAncoraPrimeiraPeca(t *testing.T) {
	res, _ := Gerar(SchemaDemo())
	c := res.Dados["cliente"][0]
	if c["nome"] != "Wagner Moraes" || c["email"] != "ana.pacheco53@exemplo.test" ||
		c["idade"] != int64(70) || c["cidade"] != "Belém" || c["ativo"] != false {
		t.Fatalf("primeiro cliente fora da âncora: %v", c)
	}
	if res.Series["cliente"][0] != "FORJA-443-CLIENTE-001" {
		t.Fatalf("série fora da âncora: %s", res.Series["cliente"][0])
	}
	p := res.Dados["pedido"][0]
	if p["cliente_id"] != int64(5) || p["produto_id"] != int64(105) ||
		p["feito_em"] != "2026-09-05" || p["codigo"] != "7e0c4cfb-40cf-44a5-9d9e-1f30d8937b00" {
		t.Fatalf("primeiro pedido fora da âncora: %v", p)
	}
}

func TestSeedDiferenteLoteDiferente(t *testing.T) {
	s := SchemaDemo()
	s.Seed = 444
	outro, err := Gerar(s)
	if err != nil {
		t.Fatal(err)
	}
	base, _ := Gerar(SchemaDemo())
	if outro.SHA256 == base.SHA256 {
		t.Fatal("seed 444 gerou o mesmo lote da 443")
	}
}

func TestAcrescentarEntidadeNaoEmbaralhaAnteriores(t *testing.T) {
	base, _ := Gerar(SchemaDemo())
	s := SchemaDemo()
	s.Entidades = append(s.Entidades, Entidade{Nome: "extra", Qtd: 2, Campos: []Campo{
		{Nome: "id", Tipo: "seq", Min: f64(1)},
	}})
	comExtra, err := Gerar(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, nome := range []string{"cliente", "produto", "pedido"} {
		a, _ := json.Marshal(base.Dados[nome])
		b, _ := json.Marshal(comExtra.Dados[nome])
		if string(a) != string(b) {
			t.Fatalf("entidade %s mudou ao acrescentar outra ao fim", nome)
		}
	}
}

func TestUnicidadeEFaixasNaDemo(t *testing.T) {
	res, _ := Gerar(SchemaDemo())
	emails := map[string]bool{}
	for _, c := range res.Dados["cliente"] {
		e := c["email"].(string)
		if emails[e] {
			t.Fatalf("e-mail duplicado: %s", e)
		}
		emails[e] = true
		if idade := c["idade"].(int64); idade < 18 || idade > 90 {
			t.Fatalf("idade fora da faixa: %d", idade)
		}
	}
	ids := map[int64]bool{}
	for _, c := range res.Dados["cliente"] {
		ids[c["id"].(int64)] = true
	}
	for _, p := range res.Dados["pedido"] {
		if !ids[p["cliente_id"].(int64)] {
			t.Fatalf("pedido referencia cliente inexistente: %v", p)
		}
	}
}

func TestUnicoIntCobreFaixaInteira(t *testing.T) {
	s := Schema{Seed: 7, Entidades: []Entidade{{Nome: "dado", Qtd: 6, Campos: []Campo{
		{Nome: "face", Tipo: "int", Min: f64(1), Max: f64(6), Unico: true},
	}}}}
	res, err := Gerar(s)
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[int64]bool{}
	for _, r := range res.Dados["dado"] {
		vistos[r["face"].(int64)] = true
	}
	if len(vistos) != 6 {
		t.Fatalf("esperava as 6 faces, veio %v", vistos)
	}
}

func TestSchemaInvalido(t *testing.T) {
	casos := map[string]Schema{
		"sem entidades":  {Seed: 1},
		"tipo estranho":  {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "x", Tipo: "magia"}}}}},
		"qtd zero":       {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 0, Campos: []Campo{{Nome: "x", Tipo: "int"}}}}},
		"min maior max":  {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "x", Tipo: "int", Min: f64(9), Max: f64(2)}}}}},
		"escolha vazia":  {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "x", Tipo: "escolha"}}}}},
		"ref futura":     {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "x", Tipo: "ref", Ref: "b.id"}}}}},
		"ref malformada": {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "x", Tipo: "ref", Ref: "bid"}}}}},
		"unico apertado": {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 5, Campos: []Campo{{Nome: "x", Tipo: "int", Min: f64(1), Max: f64(3), Unico: true}}}}},
		"data invertida": {Seed: 1, Entidades: []Entidade{{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "x", Tipo: "data", MinData: "2026-12-31", MaxData: "2026-01-01"}}}}},
		"entidade dup": {Seed: 1, Entidades: []Entidade{
			{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "x", Tipo: "int"}}},
			{Nome: "a", Qtd: 1, Campos: []Campo{{Nome: "y", Tipo: "int"}}},
		}},
	}
	for nome, s := range casos {
		if err := ValidarSchema(s); err == nil {
			t.Errorf("%s: schema inválido aceito", nome)
		}
		if _, err := Gerar(s); err == nil {
			t.Errorf("%s: Gerar aceitou schema inválido", nome)
		}
	}
}

func clonarDados(t *testing.T, res Resultado) map[string][]map[string]any {
	t.Helper()
	b, _ := json.Marshal(res.Dados)
	var dados map[string][]map[string]any
	if err := json.Unmarshal(b, &dados); err != nil {
		t.Fatal(err)
	}
	return dados
}

func TestValidadorPegaTrincas(t *testing.T) {
	schema := SchemaDemo()
	res, _ := Gerar(schema)

	// Duplicidade + faixa + referência quebrada + campo ausente.
	dados := clonarDados(t, res)
	dados["cliente"][1]["email"] = dados["cliente"][0]["email"]
	dados["cliente"][2]["idade"] = float64(200)
	dados["pedido"][0]["cliente_id"] = float64(999)
	delete(dados["produto"][0], "preco")
	problemas := ValidarDados(schema, dados)
	if len(problemas) < 4 {
		t.Fatalf("esperava ao menos 4 trincas, vieram %v", problemas)
	}
	juntos := ""
	for _, p := range problemas {
		juntos += p.Detalhe + ";"
	}
	for _, trecho := range []string{"duplicado", "acima do máximo", "referência quebrada", "campo ausente"} {
		if !strings.Contains(juntos, trecho) {
			t.Errorf("faltou trinca %q em %s", trecho, juntos)
		}
	}
}

func TestValidadorAceitaDadosViaJSON(t *testing.T) {
	schema := SchemaDemo()
	res, _ := Gerar(schema)
	dados := clonarDados(t, res) // números viram float64, como num arquivo
	if problemas := ValidarDados(schema, dados); len(problemas) != 0 {
		t.Fatalf("dados íntegros via JSON acusados: %v", problemas)
	}
}

func TestValidadorQuantidadeEEntidadeExtra(t *testing.T) {
	schema := SchemaDemo()
	res, _ := Gerar(schema)
	dados := clonarDados(t, res)
	dados["cliente"] = dados["cliente"][:3]
	dados["fantasma"] = []map[string]any{{"id": float64(1)}}
	problemas := ValidarDados(schema, dados)
	achouQtd, achouExtra := false, false
	for _, p := range problemas {
		if strings.Contains(p.Detalhe, "esperava 6 peças") {
			achouQtd = true
		}
		if strings.Contains(p.Detalhe, "não consta no schema") {
			achouExtra = true
		}
	}
	if !achouQtd || !achouExtra {
		t.Fatalf("problemas inesperados: %v", problemas)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, err := GraficoDemo()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := GraficoDemo()
	if a != b {
		t.Fatal("gráfico não é byte a byte determinístico")
	}
	for _, trecho := range []string{"FORJA-443-CLIENTE-001", "seed 443", "2402a3d04e43de44"} {
		if !strings.Contains(a, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
}

func TestAPI(t *testing.T) {
	h := novoHandler()
	casos := []struct {
		metodo, caminho, corpo string
		status                 int
	}{
		{"GET", "/", "", 200},
		{"GET", "/api/demo", "", 200},
		{"GET", "/api/saude", "", 200},
		{"GET", "/api/gerar", "", 405},
		{"POST", "/api/demo", "{}", 405},
		{"DELETE", "/", "", 405},
		{"GET", "/nada", "", 404},
		{"POST", "/api/gerar", "{quebrado", 400},
		{"POST", "/api/gerar", `{"seed":1,"entidades":[]}`, 400},
		{"POST", "/api/validar", "{quebrado", 400},
	}
	for _, c := range casos {
		req := httptest.NewRequest(c.metodo, c.caminho, strings.NewReader(c.corpo))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.status {
			t.Errorf("%s %s: status %d, esperado %d", c.metodo, c.caminho, rec.Code, c.status)
		}
	}
}

func TestAPIGerarEValidar(t *testing.T) {
	h := novoHandler()
	corpo, _ := json.Marshal(SchemaDemo())
	req := httptest.NewRequest("POST", "/api/gerar", strings.NewReader(string(corpo)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("gerar: %d %s", rec.Code, rec.Body)
	}
	var resposta struct {
		Resultado Resultado `json:"resultado"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resposta); err != nil {
		t.Fatal(err)
	}
	if resposta.Resultado.SHA256 != "2402a3d04e43de44772c678fabbfa0003a111d022587dc1e858c03f8453f969f" {
		t.Fatalf("API gerou lote diferente da demo: %s", resposta.Resultado.SHA256)
	}
	pedido, _ := json.Marshal(map[string]any{"schema": SchemaDemo(), "dados": resposta.Resultado.Dados})
	req = httptest.NewRequest("POST", "/api/validar", strings.NewReader(string(pedido)))
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"valido":true`) {
		t.Fatalf("validar: %d %s", rec.Code, rec.Body)
	}
}

func TestPaginaSemCDN(t *testing.T) {
	for _, proibido := range []string{"http://", "https://", "cdn", "@import"} {
		if strings.Contains(strings.ToLower(paginaForja), proibido) {
			t.Errorf("página contém referência externa %q", proibido)
		}
	}
	for _, esperado := range []string{"bigorna", "fole", "brasa", "FORJA", "127.0.0.1:4430"} {
		if !strings.Contains(strings.ToLower(paginaForja), strings.ToLower(esperado)) {
			t.Errorf("página sem %q", esperado)
		}
	}
}
