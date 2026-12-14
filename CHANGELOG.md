# Changelog

## 1.0.0 — 2026-12-14

- Primeira forjada: gerador determinístico de fixtures a partir de schemas
  JSON simples (splitmix64 semeado por seed + nome da entidade), com tipos
  `seq`, `int`, `float`, `bool`, `nome`, `email`, `escolha`, `data`,
  `uuid`, `palavra` e `ref`.
- Validador de trincas: unicidade, faixas, opções, datas, referências
  quebradas, campos ausentes/extras e quantidade de peças.
- CLI `demo`/`scan` (gerar e validar)/`serve`/`grafico`/`help` e API JSON
  local em `127.0.0.1:4430` com 200/400/404/405.
- Interface-objeto: a forja — bigorna, fole, brasas e peças esfriando por
  lote, cada fixture com número de série estampado.
- Demo determinística (seed 443, 19 peças) com hash-âncora nos testes e
  `assets/grafico.svg` regenerável byte a byte.
