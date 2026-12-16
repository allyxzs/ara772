package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG desenha os achados da demo por regra (determinístico).
func GraficoSVG() string {
	rel := RelatorioDemo()
	porRegra := map[string]int{}
	sevRegra := map[string]string{}
	for _, a := range rel.Achados {
		porRegra[a.Regra]++
		sevRegra[a.Regra] = a.Severidade
	}
	regras := make([]string, 0, len(porRegra))
	for r := range porRegra {
		regras = append(regras, r)
	}
	sort.Strings(regras)
	cores := map[string]string{"critica": "#ff3b30", "alta": "#ff7a1a", "media": "#ffc400", "baixa": "#37d67a"}
	var b strings.Builder
	altura := 84 + len(regras)*34
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="760" height="%d" viewBox="0 0 760 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="760" height="100%" fill="#071521"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="36" font-family="monospace" font-size="19" fill="#bfe9ff">ARA 772 — contatos no radar por regra (demo)</text>`+"\n")
	fmt.Fprintf(&b, `<text x="24" y="60" font-family="monospace" font-size="13" fill="#7fb6c9">nota %d/100 · %s · %d achados · custo fictício R$ %.2f/mês</text>`+"\n",
		rel.Nota, rel.Veredito, len(rel.Achados), rel.CustoMes)
	for i, r := range regras {
		y := 78 + i*34
		largura := porRegra[r] * 150
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="13" fill="#d9f4ff">%s</text>`+"\n", y+15, r)
		fmt.Fprintf(&b, `<rect x="280" y="%d" width="%d" height="20" fill="%s"/>`+"\n", y, largura, cores[sevRegra[r]])
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#d9f4ff">%d (%s)</text>`+"\n", 288+largura, y+15, porRegra[r], sevRegra[r])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
