// logica.go — núcleo do ARA 100 Lógica Básica.
//
// Parser e avaliador de expressões proposicionais para iniciantes:
// variáveis (p, q, r...), constantes 1/0, negação (¬ ~ !),
// conjunção (∧ &), disjunção (∨ |), implicação (→ ->) e
// bi-implicação (↔ <->), com parênteses. Gera a tabela-verdade
// completa, classifica a expressão (tautologia, contradição ou
// contingência) e confere equivalência entre duas expressões.
// Só biblioteca padrão, tudo local e determinístico.
package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// No é um nó da árvore da expressão.
type No struct {
	Tipo  string // "var", "const", "nao", "e", "ou", "implica", "biimplica"
	Valor string // nome da variável ou "1"/"0"
	Esq   *No
	Dir   *No
}

type token struct {
	tipo  string
	valor string
}

func tokenizar(expr string) ([]token, error) {
	runas := []rune(expr)
	var toks []token
	for i := 0; i < len(runas); i++ {
		c := runas[i]
		switch {
		case unicode.IsSpace(c):
		case c == '(' || c == ')':
			toks = append(toks, token{string(c), string(c)})
		case c == '¬' || c == '~' || c == '!':
			toks = append(toks, token{"nao", "¬"})
		case c == '∧' || c == '&':
			toks = append(toks, token{"e", "∧"})
		case c == '∨' || c == '|':
			toks = append(toks, token{"ou", "∨"})
		case c == '→':
			toks = append(toks, token{"implica", "→"})
		case c == '↔':
			toks = append(toks, token{"biimplica", "↔"})
		case c == '-' && i+1 < len(runas) && runas[i+1] == '>':
			toks = append(toks, token{"implica", "→"})
			i++
		case c == '<' && i+2 < len(runas) && runas[i+1] == '-' && runas[i+2] == '>':
			toks = append(toks, token{"biimplica", "↔"})
			i += 2
		case c == '1' || c == '0':
			toks = append(toks, token{"const", string(c)})
		case unicode.IsLetter(c):
			j := i
			for j < len(runas) && (unicode.IsLetter(runas[j]) || unicode.IsDigit(runas[j]) || runas[j] == '_') {
				j++
			}
			toks = append(toks, token{"var", string(runas[i:j])})
			i = j - 1
		default:
			return nil, fmt.Errorf("símbolo não reconhecido: %q (use ¬ ∧ ∨ → ↔, parênteses e variáveis como p, q, r)", string(c))
		}
	}
	if len(toks) == 0 {
		return nil, fmt.Errorf("expressão vazia: escreva algo como (p ∧ q) → r")
	}
	return toks, nil
}

type parser struct {
	toks []token
	pos  int
}

func (p *parser) atual() (token, bool) {
	if p.pos >= len(p.toks) {
		return token{}, false
	}
	return p.toks[p.pos], true
}

func (p *parser) aceita(tipo string) bool {
	if t, ok := p.atual(); ok && t.tipo == tipo {
		p.pos++
		return true
	}
	return false
}

// Gramática (da menor para a maior precedência):
//
//	biimplica := implica (↔ implica)*
//	implica   := ou (→ implica)?        (associativa à direita)
//	ou        := e (∨ e)*
//	e         := unario (∧ unario)*
//	unario    := ¬ unario | atomo
//	atomo     := var | const | ( biimplica )
func (p *parser) biimplica() (*No, error) {
	esq, err := p.implica()
	if err != nil {
		return nil, err
	}
	for p.aceita("biimplica") {
		dir, err := p.implica()
		if err != nil {
			return nil, err
		}
		esq = &No{Tipo: "biimplica", Esq: esq, Dir: dir}
	}
	return esq, nil
}

func (p *parser) implica() (*No, error) {
	esq, err := p.ou()
	if err != nil {
		return nil, err
	}
	if p.aceita("implica") {
		dir, err := p.implica()
		if err != nil {
			return nil, err
		}
		return &No{Tipo: "implica", Esq: esq, Dir: dir}, nil
	}
	return esq, nil
}

func (p *parser) ou() (*No, error) {
	esq, err := p.e()
	if err != nil {
		return nil, err
	}
	for p.aceita("ou") {
		dir, err := p.e()
		if err != nil {
			return nil, err
		}
		esq = &No{Tipo: "ou", Esq: esq, Dir: dir}
	}
	return esq, nil
}

func (p *parser) e() (*No, error) {
	esq, err := p.unario()
	if err != nil {
		return nil, err
	}
	for p.aceita("e") {
		dir, err := p.unario()
		if err != nil {
			return nil, err
		}
		esq = &No{Tipo: "e", Esq: esq, Dir: dir}
	}
	return esq, nil
}

func (p *parser) unario() (*No, error) {
	if p.aceita("nao") {
		sub, err := p.unario()
		if err != nil {
			return nil, err
		}
		return &No{Tipo: "nao", Esq: sub}, nil
	}
	return p.atomo()
}

func (p *parser) atomo() (*No, error) {
	t, ok := p.atual()
	if !ok {
		return nil, fmt.Errorf("expressão terminou no meio: falta uma variável depois do conectivo")
	}
	switch t.tipo {
	case "var", "const":
		p.pos++
		return &No{Tipo: t.tipo, Valor: t.valor}, nil
	case "(":
		p.pos++
		sub, err := p.biimplica()
		if err != nil {
			return nil, err
		}
		if !p.aceita(")") {
			return nil, fmt.Errorf("falta fechar um parêntese")
		}
		return sub, nil
	default:
		return nil, fmt.Errorf("esperava variável ou parêntese, achei %q", t.valor)
	}
}

// AnalisarExpressao faz o parse completo e devolve a árvore.
func AnalisarExpressao(expr string) (*No, error) {
	toks, err := tokenizar(expr)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks}
	raiz, err := p.biimplica()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.toks) {
		return nil, fmt.Errorf("sobrou %q depois da expressão: confira os conectivos", p.toks[p.pos].valor)
	}
	if n := len(Variaveis(raiz)); n > 8 {
		return nil, fmt.Errorf("expressão com %d variáveis gera %d linhas: o limite aqui é 8 variáveis (256 linhas)", n, 1<<n)
	}
	return raiz, nil
}

// Variaveis lista as variáveis na ordem em que aparecem.
func Variaveis(raiz *No) []string {
	vistas := map[string]bool{}
	var ordem []string
	var andar func(*No)
	andar = func(n *No) {
		if n == nil {
			return
		}
		if n.Tipo == "var" && !vistas[n.Valor] {
			vistas[n.Valor] = true
			ordem = append(ordem, n.Valor)
		}
		andar(n.Esq)
		andar(n.Dir)
	}
	andar(raiz)
	return ordem
}

// Avaliar calcula o valor da expressão para uma atribuição.
func Avaliar(n *No, valores map[string]bool) bool {
	switch n.Tipo {
	case "const":
		return n.Valor == "1"
	case "var":
		return valores[n.Valor]
	case "nao":
		return !Avaliar(n.Esq, valores)
	case "e":
		return Avaliar(n.Esq, valores) && Avaliar(n.Dir, valores)
	case "ou":
		return Avaliar(n.Esq, valores) || Avaliar(n.Dir, valores)
	case "implica":
		return !Avaliar(n.Esq, valores) || Avaliar(n.Dir, valores)
	case "biimplica":
		return Avaliar(n.Esq, valores) == Avaliar(n.Dir, valores)
	}
	return false
}

// Linha é uma linha da tabela-verdade.
type Linha struct {
	Valores   map[string]bool `json:"valores"`
	Resultado bool            `json:"resultado"`
}

// Analise é o resultado completo de uma expressão.
type Analise struct {
	Expressao     string   `json:"expressao"`
	Variaveis     []string `json:"variaveis"`
	Linhas        []Linha  `json:"linhas"`
	Verdadeiras   int      `json:"verdadeiras"`
	Total         int      `json:"total"`
	Classificacao string   `json:"classificacao"` // tautologia | contradição | contingência
	Explicacao    string   `json:"explicacao"`
	Equivalente   *bool    `json:"equivalente,omitempty"`
	Outra         string   `json:"outra,omitempty"`
}

// TabelaVerdade gera todas as linhas (V primeiro, como nos livros).
func TabelaVerdade(raiz *No, variaveis []string) []Linha {
	total := 1 << len(variaveis)
	linhas := make([]Linha, 0, total)
	for i := 0; i < total; i++ {
		valores := map[string]bool{}
		for j, v := range variaveis {
			valores[v] = (i>>(len(variaveis)-1-j))&1 == 0
		}
		linhas = append(linhas, Linha{Valores: valores, Resultado: Avaliar(raiz, valores)})
	}
	return linhas
}

func classificar(verdadeiras, total int) (string, string) {
	switch {
	case verdadeiras == total:
		return "tautologia", "Verdadeira em todas as linhas: vale sempre, aconteça o que acontecer com as variáveis."
	case verdadeiras == 0:
		return "contradição", "Falsa em todas as linhas: nunca pode ser verdadeira."
	default:
		return "contingência", fmt.Sprintf("Verdadeira em %d de %d linhas: depende dos valores das variáveis.", verdadeiras, total)
	}
}

// Analisar monta a análise completa; se outra != "", confere equivalência.
func Analisar(expr, outra string) (*Analise, error) {
	raiz, err := AnalisarExpressao(expr)
	if err != nil {
		return nil, err
	}
	vars := Variaveis(raiz)
	linhas := TabelaVerdade(raiz, vars)
	verdadeiras := 0
	for _, l := range linhas {
		if l.Resultado {
			verdadeiras++
		}
	}
	classe, explicacao := classificar(verdadeiras, len(linhas))
	a := &Analise{
		Expressao: expr, Variaveis: vars, Linhas: linhas,
		Verdadeiras: verdadeiras, Total: len(linhas),
		Classificacao: classe, Explicacao: explicacao,
	}
	if strings.TrimSpace(outra) != "" {
		raiz2, err := AnalisarExpressao(outra)
		if err != nil {
			return nil, fmt.Errorf("na segunda expressão: %w", err)
		}
		uniao := append([]string{}, vars...)
		for _, v := range Variaveis(raiz2) {
			achou := false
			for _, u := range uniao {
				if u == v {
					achou = true
				}
			}
			if !achou {
				uniao = append(uniao, v)
			}
		}
		eq := true
		for _, l := range TabelaVerdade(raiz, uniao) {
			if l.Resultado != Avaliar(raiz2, l.Valores) {
				eq = false
				break
			}
		}
		a.Equivalente = &eq
		a.Outra = outra
	}
	return a, nil
}

// Exercicio é um exercício fixo da trilha de iniciantes.
type Exercicio struct {
	Titulo    string `json:"titulo"`
	Expressao string `json:"expressao"`
	Dica      string `json:"dica"`
}

// Exercicios é a trilha fixa (determinística) do agente.
func Exercicios() []Exercicio {
	return []Exercicio{
		{"O clássico", "p ∨ ¬p", "Uma coisa ou o contrário dela: sempre um dos lados é V."},
		{"Contradição pura", "p ∧ ¬p", "Ninguém pode ser e não ser ao mesmo tempo."},
		{"Promessa", "p → q", "A promessa só quebra quando p é V e q é F."},
		{"De Morgan", "¬(p ∧ q)", "Negar o 'e' vira 'ou' dos negados: compare com ¬p ∨ ¬q."},
		{"Distributiva", "p ∧ (q ∨ r)", "O 'e' se distribui sobre o 'ou'."},
		{"Silogismo", "((p → q) ∧ (q → r)) → (p → r)", "Se p leva a q e q leva a r, p leva a r. Sempre."},
	}
}

// ResumoExercicio junta exercício + classificação para demo/gráfico.
type ResumoExercicio struct {
	Exercicio
	Verdadeiras   int    `json:"verdadeiras"`
	Total         int    `json:"total"`
	Classificacao string `json:"classificacao"`
}

func Resumos() []ResumoExercicio {
	var out []ResumoExercicio
	for _, ex := range Exercicios() {
		a, err := Analisar(ex.Expressao, "")
		if err != nil {
			continue
		}
		out = append(out, ResumoExercicio{ex, a.Verdadeiras, a.Total, a.Classificacao})
	}
	return out
}

// VF formata bool como V/F.
func VF(b bool) string {
	if b {
		return "V"
	}
	return "F"
}

// TabelaTexto desenha a tabela-verdade em texto alinhado.
func TabelaTexto(a *Analise) string {
	var b strings.Builder
	cab := append(append([]string{}, a.Variaveis...), a.Expressao)
	larg := make([]int, len(cab))
	for i, c := range cab {
		larg[i] = len([]rune(c))
	}
	linha := func(celulas []string) {
		partes := make([]string, len(celulas))
		for i, c := range celulas {
			partes[i] = c + strings.Repeat(" ", larg[i]-len([]rune(c)))
		}
		b.WriteString(strings.Join(partes, " │ ") + "\n")
	}
	linha(cab)
	sep := make([]string, len(cab))
	for i := range sep {
		sep[i] = strings.Repeat("─", larg[i])
	}
	b.WriteString(strings.Join(sep, "─┼─") + "\n")
	for _, l := range a.Linhas {
		celulas := make([]string, 0, len(cab))
		for _, v := range a.Variaveis {
			celulas = append(celulas, VF(l.Valores[v]))
		}
		celulas = append(celulas, VF(l.Resultado))
		linha(celulas)
	}
	return b.String()
}

// OrdenarNomes é utilidade para saídas estáveis.
func OrdenarNomes(nomes []string) {
	sort.Strings(nomes)
}
