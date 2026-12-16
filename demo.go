// demo.go — demonstração determinística e offline do ARA 100.
package main

import (
	"fmt"
	"strings"
)

// DadosDemo é o que a API /api/demo devolve e a página consome.
type DadosDemo struct {
	Agente     string            `json:"agente"`
	Referencia string            `json:"referencia"`
	Principal  *Analise          `json:"principal"`
	Exercicios []ResumoExercicio `json:"exercicios"`
	Placar     Placar            `json:"placar"`
}

// Placar resume a trilha de exercícios.
type Placar struct {
	Exercicios  int `json:"exercicios"`
	Linhas      int `json:"linhas"`
	Verdadeiras int `json:"verdadeiras"`
	Tautologias int `json:"tautologias"`
}

// ExecutarDemo roda sempre os mesmos dados fictícios fixos.
func ExecutarDemo() (*DadosDemo, error) {
	principal, err := Analisar("(p ∧ q) → r", "¬(p ∧ q) ∨ r")
	if err != nil {
		return nil, err
	}
	resumos := Resumos()
	placar := Placar{Exercicios: len(resumos)}
	for _, r := range resumos {
		placar.Linhas += r.Total
		placar.Verdadeiras += r.Verdadeiras
		if r.Classificacao == "tautologia" {
			placar.Tautologias++
		}
	}
	return &DadosDemo{
		Agente: "ara100", Referencia: "2026-12-16",
		Principal: principal, Exercicios: resumos, Placar: placar,
	}, nil
}

// DemoTexto formata a demo para o terminal.
func DemoTexto() (string, error) {
	d, err := ExecutarDemo()
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 100 · Lógica Básica — demo (dados fictícios, referência %s)\n\n", d.Referencia)
	fmt.Fprintf(&b, "Expressão principal: %s\n\n", d.Principal.Expressao)
	b.WriteString(TabelaTexto(d.Principal))
	fmt.Fprintf(&b, "\nClassificação: %s — %s\n", d.Principal.Classificacao, d.Principal.Explicacao)
	if d.Principal.Equivalente != nil && *d.Principal.Equivalente {
		fmt.Fprintf(&b, "Equivalente a %s? Sim — mesma coluna de resultados, linha a linha.\n", d.Principal.Outra)
	}
	fmt.Fprintf(&b, "\nTrilha de exercícios (%d):\n", d.Placar.Exercicios)
	for _, r := range d.Exercicios {
		fmt.Fprintf(&b, "  %-18s %-28s %s (%d/%d linhas V)\n",
			r.Titulo, r.Expressao, r.Classificacao, r.Verdadeiras, r.Total)
	}
	fmt.Fprintf(&b, "\nPlacar da trilha: %d linhas de tabela, %d verdadeiras, %d tautologias.\n",
		d.Placar.Linhas, d.Placar.Verdadeiras, d.Placar.Tautologias)
	return b.String(), nil
}
