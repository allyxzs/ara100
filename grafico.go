// grafico.go — SVG gerado pelo próprio código (determinístico):
// barras de linhas verdadeiras por exercício da trilha.
package main

import (
	"fmt"
	"html"
	"strings"
)

func GerarGrafico() string {
	resumos := Resumos()
	const largura, altura = 920, 460
	const margemE, margemT, margemB = 70, 84, 96
	areaH := altura - margemT - margemB
	maxTotal := 0
	for _, r := range resumos {
		if r.Total > maxTotal {
			maxTotal = r.Total
		}
	}
	slot := (largura - margemE - 40) / len(resumos)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" font-family="Segoe UI, Arial, sans-serif">`+"\n", largura, altura, largura, altura)
	b.WriteString(`<defs><linearGradient id="fundo" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#071633"/><stop offset="1" stop-color="#0b2a5e"/></linearGradient>` +
		`<linearGradient id="barra" x1="0" y1="1" x2="0" y2="0"><stop offset="0" stop-color="#2563eb"/><stop offset="1" stop-color="#38bdf8"/></linearGradient></defs>` + "\n")
	fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="24" fill="url(#fundo)"/>`+"\n", largura, altura)
	b.WriteString(`<text x="70" y="44" font-size="26" font-weight="700" fill="#eaf4ff">Linhas verdadeiras por exercício</text>` + "\n")
	b.WriteString(`<text x="70" y="68" font-size="14" fill="#9db9dd">ARA 100 · Lógica Básica — barra cheia = tautologia, barra vazia = contradição</text>` + "\n")
	// grade
	for i := 0; i <= 4; i++ {
		y := margemT + areaH - areaH*i/4
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#ffffff" stroke-opacity="0.12"/>`+"\n", margemE, y, largura-40, y)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="12" fill="#9db9dd" text-anchor="end">%d</text>`+"\n", margemE-10, y+4, maxTotal*i/4)
	}
	for i, r := range resumos {
		x := margemE + i*slot + 14
		largBarra := slot - 28
		altTotal := areaH * r.Total / maxTotal
		altV := areaH * r.Verdadeiras / maxTotal
		yBase := margemT + areaH
		// trilho (total de linhas)
		fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="10" fill="#ffffff" fill-opacity="0.10"/>`+"\n", x, yBase-altTotal, largBarra, altTotal)
		if altV > 0 {
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="10" fill="url(#barra)"/>`+"\n", x, yBase-altV, largBarra, altV)
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="17" font-weight="700" fill="#7dd3fc" text-anchor="middle">%d/%d</text>`+"\n", x+largBarra/2, yBase-altTotal-12, r.Verdadeiras, r.Total)
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="13" fill="#eaf4ff" text-anchor="middle">%s</text>`+"\n", x+largBarra/2, yBase+24, html.EscapeString(r.Titulo))
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-size="12" fill="#9db9dd" text-anchor="middle">%s</text>`+"\n", x+largBarra/2, yBase+44, html.EscapeString(r.Classificacao))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
