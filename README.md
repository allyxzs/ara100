<p align="center">
  <img src="assets/demo.gif" width="820" alt="ARA 100 Lógica Básica: as células da tabela-verdade de p → q são clicadas uma a uma e o placar-herói sobe até 4">
</p>

<p align="center">
  <img src="assets/logo.svg" width="96" alt="Símbolo da conjunção ∧ em neon azul-céu sobre cartão azul profundo">
</p>

<h1 align="center">ARA 100 — Lógica Básica</h1>

<p align="center"><em>Raciocínio lógico passo a passo para iniciantes: monte a tabela-verdade clicando nas células.</em></p>

<p align="center">
  <img src="assets/print.png" width="820" alt="Dashboard azul profundo com vidro fosco: placar de exercícios como número-herói à esquerda e a tabela-verdade de p → q clicável à direita">
</p>

O **Lógica Básica** ensina lógica proposicional do zero, **na sua
máquina**: você escreve expressões com `¬ ∧ ∨ → ↔`, ele monta a
**tabela-verdade completa**, classifica a expressão (**tautologia**,
**contradição** ou **contingência**), confere **equivalência** entre
duas expressões linha a linha e traz uma **trilha de 6 exercícios**
para praticar clicando nas células da tabela até o placar fechar.

É o agente **100**, o primeiro da família ARA **1xx de Fundamentos &
Aprendizado**: Go só com a biblioteca padrão, sem nuvem, sem conta,
sem telemetria. O servidor escuta só em `127.0.0.1:1000`.

## A demonstração

`./bin/ara100 demo` roda dados fictícios fixos e imprime sempre os
mesmos valores, em qualquer máquina ou clone:

```
Expressão principal: (p ∧ q) → r

p │ q │ r │ (p ∧ q) → r
──┼───┼───┼────────────
V │ V │ V │ V
V │ V │ F │ F
V │ F │ V │ V
...
Classificação: contingência — Verdadeira em 7 de 8 linhas
Equivalente a ¬(p ∧ q) ∨ r? Sim — mesma coluna de resultados, linha a linha.
```

| Medida da trilha | Valor |
|---|---|
| Exercícios | **6** (do clássico `p ∨ ¬p` ao silogismo) |
| Linhas de tabela somadas | **28** |
| Linhas verdadeiras | **19** |
| Tautologias | **2** (`p ∨ ¬p` e o silogismo) |

<p align="center">
  <img src="assets/grafico.svg" width="820" alt="Gráfico de barras gerado pelo próprio ARA 100: linhas verdadeiras por exercício da trilha">
</p>

## O que ele entende

- **Conectivos:** `¬` (não), `∧` (e), `∨` (ou), `→` (se… então),
  `↔` (se e somente se) — também aceita a sintaxe de teclado
  `~ ! & | -> <->`.
- **Precedência** como nos livros: `¬` > `∧` > `∨` > `→` > `↔`,
  com `→` associativa à direita e parênteses para mandar no resto.
- **Variáveis** com nome livre (`p`, `chove`, `estudou`) e constantes
  `1`/`0`. Limite de 8 variáveis (256 linhas) para a tabela caber
  na tela e no papel.
- **Erros que ensinam:** expressão incompleta, parêntese aberto ou
  símbolo estranho voltam com explicação em português, não com
  código de erro.

## Como rodar

Pré-requisito: Go 1.22+ (o lançador compila na primeira chamada).

```sh
./bin/ara100 demo                                   # demonstração determinística
./bin/ara100 avaliar exemplo/expressao.json         # tabela + equivalência do exemplo
./bin/ara100 avaliar --expr "¬(p ∧ q)" --equivalente "¬p ∨ ¬q"   # De Morgan
./bin/ara100 grafico assets/grafico.svg             # regenera o gráfico
./bin/ara100 serve                                  # UI em http://127.0.0.1:1000
make check                                          # testes + gráfico byte a byte
```

## API local (127.0.0.1:1000)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara100","porta":1000}` |
| `GET /api/demo` | análise principal, trilha e placar da demo |
| `POST /api/avaliar` | `{"expressao":"p → q","equivalente_a":"¬p ∨ q"}` → tabela completa, classificação e equivalência |

## Testes

`go test ./...` cobre o parser (precedência, associatividade,
sintaxes alternativas), tautologia/contradição, equivalências
clássicas (De Morgan, distributiva, definição da implicação),
erros amigáveis, demo e gráfico determinísticos e o servidor
(health, demo, POST e página).

## Privacidade

Tudo roda local: nenhum dado sai da máquina, não há conta nem
telemetria, e o servidor só aceita conexões de `127.0.0.1`.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
