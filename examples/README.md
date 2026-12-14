# Exemplo: a lojinha da demo

`loja.json` é exatamente o schema da demo embutida (seed 443): 6 clientes,
5 produtos e 8 pedidos com referências íntegras.

```sh
./bin/ara443 scan examples/loja.json        # mesmo lote da demo
./bin/ara443 scan examples/loja.json 7      # outra seed, outro lote
./bin/ara443 scan validar examples/loja.json dados.json
```
