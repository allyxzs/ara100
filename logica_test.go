package main

import (
	"strings"
	"testing"
)

func TestImplicacaoSoFalhaComVF(t *testing.T) {
	a, err := Analisar("p → q", "")
	if err != nil {
		t.Fatal(err)
	}
	if a.Total != 4 || a.Verdadeiras != 3 || a.Classificacao != "contingência" {
		t.Fatalf("p → q: %+v", a)
	}
	// linha p=V, q=F é a única falsa
	falsas := 0
	for _, l := range a.Linhas {
		if !l.Resultado {
			falsas++
			if !l.Valores["p"] || l.Valores["q"] {
				t.Fatalf("linha falsa inesperada: %+v", l.Valores)
			}
		}
	}
	if falsas != 1 {
		t.Fatalf("esperava 1 linha falsa, veio %d", falsas)
	}
}

func TestTautologiaEContradicao(t *testing.T) {
	taut, _ := Analisar("p ∨ ¬p", "")
	if taut.Classificacao != "tautologia" || taut.Verdadeiras != 2 {
		t.Fatalf("p ∨ ¬p deveria ser tautologia: %+v", taut)
	}
	contra, _ := Analisar("p ∧ ¬p", "")
	if contra.Classificacao != "contradição" || contra.Verdadeiras != 0 {
		t.Fatalf("p ∧ ¬p deveria ser contradição: %+v", contra)
	}
}

func TestPrecedenciaEAssociatividade(t *testing.T) {
	// ¬ liga mais forte que ∧, que liga mais forte que ∨:
	// ¬p ∧ q ∨ r  ==  ((¬p) ∧ q) ∨ r
	a, _ := Analisar("¬p ∧ q ∨ r", "((¬p) ∧ q) ∨ r")
	if a.Equivalente == nil || !*a.Equivalente {
		t.Fatal("precedência ¬ > ∧ > ∨ não respeitada")
	}
	// → é associativa à direita
	b, _ := Analisar("p → q → r", "p → (q → r)")
	if b.Equivalente == nil || !*b.Equivalente {
		t.Fatal("implicação deveria associar à direita")
	}
}

func TestEquivalenciasClassicas(t *testing.T) {
	pares := [][2]string{
		{"¬(p ∧ q)", "¬p ∨ ¬q"},              // De Morgan
		{"(p ∧ q) → r", "¬(p ∧ q) ∨ r"},      // definição da implicação
		{"p ↔ q", "(p → q) ∧ (q → p)"},       // bi-implicação
		{"p ∧ (q ∨ r)", "(p ∧ q) ∨ (p ∧ r)"}, // distributiva
	}
	for _, par := range pares {
		a, err := Analisar(par[0], par[1])
		if err != nil {
			t.Fatal(err)
		}
		if a.Equivalente == nil || !*a.Equivalente {
			t.Fatalf("%s deveria equivaler a %s", par[0], par[1])
		}
	}
	a, _ := Analisar("p → q", "q → p")
	if a.Equivalente == nil || *a.Equivalente {
		t.Fatal("p → q NÃO equivale a q → p (recíproca)")
	}
}

func TestSintaxesAlternativas(t *testing.T) {
	a, err := Analisar("(p & q) -> r", "")
	if err != nil {
		t.Fatal(err)
	}
	if a.Verdadeiras != 7 || a.Total != 8 {
		t.Fatalf("(p∧q)→r: %d/%d", a.Verdadeiras, a.Total)
	}
	b, err := Analisar("~p | q", "p -> q")
	if err != nil || b.Equivalente == nil || !*b.Equivalente {
		t.Fatalf("sintaxe ASCII: %v", err)
	}
}

func TestErrosAmigaveis(t *testing.T) {
	for _, expr := range []string{"", "p ∧", "(p ∨ q", "p q", "p $ q", "a∧b∧c∧d∧e∧f∧g∧h∧i"} {
		if _, err := Analisar(expr, ""); err == nil {
			t.Fatalf("expressão %q deveria dar erro", expr)
		}
	}
}

func TestDemoDeterministica(t *testing.T) {
	d1, err := ExecutarDemo()
	if err != nil {
		t.Fatal(err)
	}
	d2, _ := ExecutarDemo()
	if d1.Placar != d2.Placar || d1.Principal.Verdadeiras != 7 {
		t.Fatalf("demo instável: %+v", d1.Placar)
	}
	// trilha: 2+2+4+4+8+8 = 28 linhas; V: 2+0+3+3+3+8 = 19; tautologias: 2
	if d1.Placar.Exercicios != 6 || d1.Placar.Linhas != 28 ||
		d1.Placar.Verdadeiras != 19 || d1.Placar.Tautologias != 2 {
		t.Fatalf("placar inesperado: %+v", d1.Placar)
	}
	texto, err := DemoTexto()
	if err != nil || !strings.Contains(texto, "Classificação: contingência") {
		t.Fatalf("texto da demo: %v", err)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1, g2 := GerarGrafico(), GerarGrafico()
	if g1 != g2 {
		t.Fatal("gráfico não é determinístico")
	}
	for _, trecho := range []string{"<svg", "Silogismo", "8/8", "Lógica Básica"} {
		if !strings.Contains(g1, trecho) {
			t.Fatalf("gráfico sem %q", trecho)
		}
	}
}
