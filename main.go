// main.go — CLI do ARA 100 Lógica Básica.
//
// Uso:
//
//	ara100 demo                          demonstração determinística
//	ara100 avaliar exemplo/expressao.json
//	ara100 avaliar --expr "(p ∧ q) → r" [--equivalente "¬(p ∧ q) ∨ r"]
//	ara100 grafico assets/grafico.svg
//	ara100 serve [--porta 1000]
//	ara100 --version
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func uso() {
	fmt.Fprintln(os.Stderr, `ARA 100 · Lógica Básica — raciocínio lógico passo a passo para iniciantes

Uso:
  ara100 demo
  ara100 avaliar <arquivo.json>            (campos: expressao, equivalente_a)
  ara100 avaliar --expr "(p ∧ q) → r" [--equivalente "¬(p ∧ q) ∨ r"]
  ara100 grafico [caminho.svg]
  ara100 serve [--porta 1000]
  ara100 --version`)
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

func executar(args []string) error {
	if len(args) == 0 {
		uso()
		return fmt.Errorf("informe um comando (demo, avaliar, grafico, serve)")
	}
	switch args[0] {
	case "--version", "-v", "version":
		fmt.Printf("ara100 %s\n", Versao)
		return nil
	case "demo":
		texto, err := DemoTexto()
		if err != nil {
			return err
		}
		fmt.Print(texto)
		return nil
	case "avaliar":
		return comandoAvaliar(args[1:])
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GerarGrafico()), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico escrito em", destino)
		return nil
	case "serve":
		porta := PortaPadrao
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				n, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = n
				i++
			}
		}
		return servir(porta)
	default:
		uso()
		return fmt.Errorf("comando desconhecido: %s", args[0])
	}
}

func comandoAvaliar(args []string) error {
	var expressao, outra string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--expr":
			if i+1 >= len(args) {
				return fmt.Errorf("--expr precisa da expressão entre aspas")
			}
			expressao = args[i+1]
			i++
		case "--equivalente":
			if i+1 >= len(args) {
				return fmt.Errorf("--equivalente precisa da segunda expressão")
			}
			outra = args[i+1]
			i++
		default:
			dados, err := os.ReadFile(args[i])
			if err != nil {
				return err
			}
			var arquivo struct {
				Expressao string `json:"expressao"`
				Outra     string `json:"equivalente_a"`
			}
			if err := json.Unmarshal(dados, &arquivo); err != nil {
				return fmt.Errorf("%s não é JSON válido: %w", args[i], err)
			}
			expressao, outra = arquivo.Expressao, arquivo.Outra
		}
	}
	if strings.TrimSpace(expressao) == "" {
		return fmt.Errorf("informe a expressão: ara100 avaliar --expr \"p → q\" ou um arquivo JSON")
	}
	a, err := Analisar(expressao, outra)
	if err != nil {
		return err
	}
	fmt.Printf("Expressão: %s\n\n", a.Expressao)
	fmt.Print(TabelaTexto(a))
	fmt.Printf("\nClassificação: %s — %s\n", a.Classificacao, a.Explicacao)
	if a.Equivalente != nil {
		if *a.Equivalente {
			fmt.Printf("Equivalente a %s? Sim.\n", a.Outra)
		} else {
			fmt.Printf("Equivalente a %s? Não — alguma linha discorda.\n", a.Outra)
		}
	}
	return nil
}
