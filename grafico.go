package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoDemo desenha, de forma determinística, o lote da demo como peças
// esfriando na bancada: uma fileira por molde, cor do branco quente ao
// ferro frio conforme a posição no lote. Byte a byte reproduzível.
func GraficoDemo() (string, error) {
	schema := SchemaDemo()
	res, err := Gerar(schema)
	if err != nil {
		return "", err
	}
	// Escala de têmpera: branco quente -> amarelo -> laranja -> vermelho -> ferro.
	temperas := []string{"#fff3c4", "#ffd23f", "#ff8c2e", "#e8481f", "#8c2b12", "#4a3a33"}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#1c1410"/>` + "\n")
	b.WriteString(`<text x="36" y="52" font-family="Georgia,serif" font-size="27" fill="#f3e2c7">ARA 443 · Forja — o lote da seed 443 esfriando</text>` + "\n")
	b.WriteString(fmt.Sprintf(`<text x="36" y="80" font-family="monospace" font-size="14" fill="#c9a87c">%d peças em %d moldes · sha256 %s…</text>`+"\n",
		res.Total, len(schema.Entidades), res.SHA256[:16]))
	y := 118
	for _, e := range schema.Entidades {
		b.WriteString(fmt.Sprintf(`<text x="36" y="%d" font-family="monospace" font-size="15" fill="#f3e2c7">molde %s (%d)</text>`+"\n",
			y+22, html.EscapeString(e.Nome), e.Qtd))
		for i := 0; i < e.Qtd; i++ {
			cor := temperas[i*len(temperas)/maxInt(e.Qtd, 1)]
			x := 36 + i*92
			b.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="80" height="34" rx="5" fill="%s" stroke="#0d0906" stroke-width="2"/>`+"\n", x, y+34, cor))
			b.WriteString(fmt.Sprintf(`<circle cx="%d" cy="%d" r="3" fill="#0d0906" opacity="0.45"/><circle cx="%d" cy="%d" r="2.4" fill="#0d0906" opacity="0.35"/>`+"\n",
				x+16, y+47, x+58, y+58))
			b.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-family="monospace" font-size="10.5" fill="#e8d5b5">%s</text>`+"\n",
				x, y+84, html.EscapeString(res.Series[e.Nome][i])))
		}
		y += 104
	}
	b.WriteString(`<text x="36" y="438" font-family="Georgia,serif" font-style="italic" font-size="15" fill="#c9a87c">mesma seed + mesmo schema = mesmo lote, byte a byte · gerado por ./bin/ara443 grafico</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String(), nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
