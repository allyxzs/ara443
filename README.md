# ARA 443 · Forja

![Demonstração do ARA 443 Forja](assets/demo.gif)

<p align="center">
  <img src="assets/logo.svg" alt="Logo do ARA 443 Forja" width="140">
</p>

## Mesma seed, mesmo lote — peça por peça

A **Forja** é um gerador e validador de **dados de teste determinísticos**,
escrito em Go usando somente a biblioteca padrão. Você descreve o molde —
um schema JSON simples com entidades, campos, faixas, unicidade e
referências — e ela forja o lote de fixtures: mesma seed e mesmo schema
geram **exatamente os mesmos dados, byte a byte**, em qualquer máquina,
hoje ou daqui a um ano. Sem relógio, sem aleatoriedade do sistema, sem rede.

Faz parte da família **ARA 4xx** — ferramentas de desenvolvimento locais e
privadas, especialistas que rodam na sua máquina sem mandar código (nem
dados) para a nuvem.

![A forja e o lote da seed 443 esfriando](assets/print.png)

![Gráfico gerado pelo próprio código](assets/grafico.svg)

## A interface: uma forja com moldes quentes

A página local não é um painel genérico: é a **forja** — parede de pedra,
**bigorna** com peça incandescente e faíscas, **fole** de couro soprando a
seed, **brasas** subindo pela tela e o schema numa placa de ferro rebitada.
Cada fixture vira uma **peça forjada** com **número de série estampado a
martelo** (`FORJA-443-CLIENTE-001`), marcas de martelada na superfície e cor
de têmpera: as primeiras peças do lote saem do molde brancas de tão quentes
e esfriam — amarelo-palha, laranja, vermelho-cereja — até o ferro escuro,
conforme o lote avança na bancada. O resultado recebe o carimbo
`SEM TRINCAS` ou a lista de trincas encontradas. Tipografia serifada com
mono de oficina, só pilhas do sistema — nenhum CDN, fonte ou imagem externa.

## Privacidade, sem letra miúda

- **Sem rede.** O programa não faz nenhuma requisição externa e não tem
  telemetria; o servidor web escuta exclusivamente em `127.0.0.1:4430`.
- **Dados fictícios de nascença.** Nomes são combinações de listas embutidas
  e todo e-mail gerado termina em `@exemplo.test` — nenhum dado real entra
  ou sai.
- **Sem dependências próprias.** O `go.mod` não declara nenhum módulo
  externo; o PRNG (splitmix64) é código da casa, auditável em `forja.go`.

## O molde (schema)

```json
{
  "seed": 443,
  "entidades": [
    {"nome": "cliente", "qtd": 6, "campos": [
      {"nome": "id", "tipo": "seq", "min": 1, "unico": true},
      {"nome": "nome", "tipo": "nome"},
      {"nome": "email", "tipo": "email", "unico": true},
      {"nome": "idade", "tipo": "int", "min": 18, "max": 90},
      {"nome": "cidade", "tipo": "escolha", "opcoes": ["São Paulo", "Recife"]}
    ]},
    {"nome": "pedido", "qtd": 8, "campos": [
      {"nome": "id", "tipo": "seq", "min": 9001, "unico": true},
      {"nome": "cliente_id", "tipo": "ref", "ref": "cliente.id"}
    ]}
  ]
}
```

| Tipo | O que forja | Parâmetros |
|---|---|---|
| `seq` | sequência a partir de `min` (padrão 1) | `min` |
| `int` | inteiro na faixa | `min`, `max` (padrão 0..100) |
| `float` | número com casas decimais | `min`, `max`, `decimais` (padrão 2) |
| `bool` | verdadeiro/falso | — |
| `nome` | nome fictício pt-BR | — |
| `email` | `nome.sobrenomeNNN@exemplo.test` | — |
| `escolha` | um item das opções | `opcoes` |
| `data` | data `AAAA-MM-DD` na faixa | `min_data`, `max_data` |
| `uuid` | UUID determinístico (versão 4) | — |
| `palavra` | palavra do vocabulário da oficina | — |
| `ref` | valor existente de outra entidade | `ref: "entidade.campo"` |

`"unico": true` garante unicidade dentro da entidade (com retentativas
determinísticas; se o molde for apertado demais para a quantidade pedida, a
Forja avisa em vez de entregar peça repetida). Referências só apontam para
entidades declaradas **antes** no schema — a peça de origem precisa existir
antes de ser citada. Tetos de segurança: 10.000 peças por entidade e 50.000
no lote.

Detalhe de estabilidade: o PRNG de cada entidade é semeado com
`seed + nome da entidade`. Acrescentar uma entidade nova ao fim do schema
**não embaralha** as peças das anteriores — seus testes antigos continuam
vendo os mesmos clientes.

## A conferência de trincas (validação)

Gerar já valida; mas você também pode validar dados de qualquer origem
contra o molde. A conferência aponta, peça a peça:

1. **Unicidade** — valor repetido em campo `unico`, com a peça original.
2. **Faixas** — `int`/`float`/`data` fora de `min`/`max`.
3. **Opções** — `escolha` fora da lista do molde.
4. **Referências quebradas** — `ref` apontando para valor inexistente.
5. **Forma** — campo ausente, campo que não consta no schema, entidade
   ausente ou extra, quantidade de peças diferente da pedida, e-mail
   malformado, tipo trocado.

## Como rodar

Requer Go 1.22 ou mais novo. Nada para instalar além disso.

```sh
# Forja o lote de exemplo embutido (seed 443, determinístico)
./bin/ara443 demo

# Gera fixtures a partir do seu schema (seed opcional sobrescreve a do arquivo)
./bin/ara443 scan examples/loja.json
./bin/ara443 scan examples/loja.json 7
./bin/ara443 scan gerar meu-schema.json

# Valida um arquivo de dados contra o molde
./bin/ara443 scan validar examples/loja.json dados.json

# Interface web local (a forja, com bigorna, fole e brasas)
./bin/ara443 serve                        # http://127.0.0.1:4430

# Regenera assets/grafico.svg a partir da demo
./bin/ara443 grafico

./bin/ara443 help
```

Também há um `Makefile` com os alvos `test`, `demo`, `grafico` e `serve`.

## API JSON local

| Rota | Método | O que faz |
|---|---|---|
| `/` | GET | a forja (interface) |
| `/api/demo` | GET | schema da demo + lote gerado |
| `/api/gerar` | POST | corpo = schema; devolve schema + resultado (dados, séries, hash, trincas) |
| `/api/validar` | POST | corpo = `{"schema": ..., "dados": ...}`; devolve `valido` e `problemas` |
| `/api/saude` | GET | `{"ok": true, ...}` |

Erros seguem o figurino: **400** para schema/dados ilegíveis ou inválidos,
**404** para caminho desconhecido, **405** para método trocado — sempre com
`{"erro": "..."}` em português.

## Exemplo real: a demo

Saída real e completa de `./bin/ara443 demo` (30 linhas). Repare no hash:
ele é o valor-âncora pinado nos testes — se um dia a geração mudar, o teste
quebra antes do seu fixture quebrar.

```text
ARA 443 · Forja — lote da seed 443: 19 peças em 3 moldes

== molde cliente (6 peças) ==
FORJA-443-CLIENTE-001  id=1  nome=Wagner Moraes  email=ana.pacheco53@exemplo.test  idade=70  cidade=Belém  ativo=false
FORJA-443-CLIENTE-002  id=2  nome=Fabio Duarte  email=sofia.lacerda2@exemplo.test  idade=86  cidade=São Paulo  ativo=false
FORJA-443-CLIENTE-003  id=3  nome=Yasmin Farias  email=dora.duarte35@exemplo.test  idade=19  cidade=Belém  ativo=false
FORJA-443-CLIENTE-004  id=4  nome=Ana Oliveira  email=nina.queiroz729@exemplo.test  idade=61  cidade=São Paulo  ativo=true
FORJA-443-CLIENTE-005  id=5  nome=Julia Cardoso  email=bruno.vasques46@exemplo.test  idade=21  cidade=São Paulo  ativo=false
FORJA-443-CLIENTE-006  id=6  nome=Tiago Klein  email=igor.oliveira323@exemplo.test  idade=79  cidade=Recife  ativo=true

== molde produto (5 peças) ==
FORJA-443-PRODUTO-001  id=101  nome=rebites  preco=165.3  estoque=121
FORJA-443-PRODUTO-002  id=102  nome=lingote  preco=82.14  estoque=124
FORJA-443-PRODUTO-003  id=103  nome=mola  preco=267.99  estoque=96
FORJA-443-PRODUTO-004  id=104  nome=escória  preco=94.46  estoque=29
FORJA-443-PRODUTO-005  id=105  nome=fole  preco=215.21  estoque=37

== molde pedido (8 peças) ==
FORJA-443-PEDIDO-001  id=9001  cliente_id=5  produto_id=105  quantidade=1  feito_em=2026-09-05  codigo=7e0c4cfb-40cf-44a5-9d9e-1f30d8937b00
FORJA-443-PEDIDO-002  id=9002  cliente_id=5  produto_id=104  quantidade=1  feito_em=2026-09-24  codigo=1ff381f8-cb65-4226-89ca-9641aac5351b
FORJA-443-PEDIDO-003  id=9003  cliente_id=4  produto_id=102  quantidade=2  feito_em=2026-08-23  codigo=cbab8433-2b72-4cdd-9594-82d49e428c16
FORJA-443-PEDIDO-004  id=9004  cliente_id=3  produto_id=103  quantidade=1  feito_em=2026-05-23  codigo=f942e0fc-c2b8-431f-ac27-64ad23ebc8d5
FORJA-443-PEDIDO-005  id=9005  cliente_id=2  produto_id=104  quantidade=1  feito_em=2026-08-20  codigo=1c64c7ec-0f65-4073-b24b-78d72293d428
FORJA-443-PEDIDO-006  id=9006  cliente_id=1  produto_id=105  quantidade=1  feito_em=2026-03-31  codigo=8240195d-d782-4d00-a86e-1e1cf309ec20
FORJA-443-PEDIDO-007  id=9007  cliente_id=3  produto_id=104  quantidade=4  feito_em=2026-11-23  codigo=7931e8ce-1672-4e0b-aa0e-012018b02721
FORJA-443-PEDIDO-008  id=9008  cliente_id=2  produto_id=101  quantidade=1  feito_em=2026-02-18  codigo=dca0bf5d-2303-4143-b916-a11aa21130ff

sha256 dos dados: 2402a3d04e43de44772c678fabbfa0003a111d022587dc1e858c03f8453f969f
validação: nenhuma trinca — unicidade, faixas e referências conferem
mesma seed + mesmo schema = mesmo lote, byte a byte
```

## Testes

```sh
go test ./...   # ou: make test
```

A suíte prova o contrato central — **mesma seed = mesmos dados** (JSON e
hash idênticos entre forjadas, hash-âncora da demo, primeira peça conferida
campo a campo) — e cobre seed diferente gerando lote diferente, entidade
nova sem embaralhar as anteriores, unicidade cobrindo a faixa inteira,
schemas inválidos recusados, o validador pegando duplicidade/faixa/
referência quebrada/campo ausente, dados íntegros via JSON (números como
`float64`) aceitos, gráfico byte a byte determinístico, a API com
200/400/404/405 e a página sem nenhuma referência externa.

## Limitações honestas

- É um molde **simples**, de propósito: sem expressões, sem campos derivados
  de outros campos da mesma peça, sem distribuições estatísticas além do
  uniforme. Para fixtures de teste, previsibilidade vale mais que realismo.
- Nomes, cidades e palavras vêm de listas pequenas embutidas — servem para
  encher tabela, não para simular uma população.
- A unicidade é garantida por retentativa determinística com teto de 1.000
  tentativas por peça; molde apertado demais vira erro explícito, nunca
  dado silenciosamente repetido.
- O servidor é para uso local e de uma pessoa só: sem autenticação, sem
  TLS, preso ao `127.0.0.1` — não exponha a porta.

## Estrutura

```
ara443/
├── bin/ara443          lançador (compila e roda do código-fonte local)
├── main.go             CLI demo/scan/serve/grafico/help
├── forja.go            schema, PRNG, geração e validação de trincas
├── server.go           API JSON em 127.0.0.1:4430
├── ui.go               a forja (HTML/CSS/JS embutidos, sem CDN)
├── grafico.go          assets/grafico.svg determinístico
├── forja_test.go       testes com valores-âncora
├── examples/loja.json  o schema da demo, para copiar e adaptar
├── tools/make_assets.py  gera print.png e demo.gif (PIL, 820×460)
└── assets/             demo.gif, print.png, logo.svg, grafico.svg
```

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
