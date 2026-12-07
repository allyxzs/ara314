<div align="center">
  <img src="assets/logo-ara314.svg" alt="ARA 314 — Integralux, laboratório numérico" width="560" />

  <h1>ARA 314 · Integralux</h1>
  <p><strong>Enxergue a área. Compare os métodos. Entenda a aproximação.</strong></p>

  <img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.22 ou superior" />
  <img src="https://img.shields.io/badge/integração-Simpson%20%2B%20Trapézio-8068F8?style=for-the-badge" alt="Simpson e trapézio" />
  <img src="https://img.shields.io/badge/dependências-zero-20B889?style=for-the-badge" alt="Sem dependências externas" />
</div>

> Uma função contínua pode esconder uma área difícil de calcular à mão. O **ARA 314** transforma esse problema em um relatório: informa a integral definida, compara duas regras numéricas e estima o erro ao refinar a malha.

## Veja o Integralux trabalhando

![Captura do ARA 314 comparando a integral de seno pelos métodos de Simpson e dos trapézios](assets/screenshot-integral.svg)

### A área aparece intervalo por intervalo

![Animação da aproximação da área sob a curva seno](assets/integral-demo.gif)

## O que o agente calcula

O ARA 314 aproxima a integral definida de `f(x)` entre `a` e `b`:

\[
\int_a^b f(x)\,dx
\]

- **Simpson composto:** aproxima a curva com parábolas sobre pares de subintervalos.
- **Regra dos trapézios:** aproxima a curva com segmentos retos.
- **Comparação:** executa os dois métodos e mostra como cada aproximação se comporta.
- **Estimativa de erro:** repete o cálculo com o dobro de subintervalos e compara os resultados refinados.
- **Área geométrica opcional:** `--abs-area` integra `|f(x)|`, somando regiões abaixo do eixo como área positiva.
- **Expressões sem dependências:** aceita operações aritméticas, `x`, `pi`, `e` e `sin`, `cos`, `tan`, `sqrt`, `log`, `log10`, `exp` e `abs`.
- **Saída JSON:** inclui os limites, a função e os resultados dos métodos para uso em scripts.

## Instalação e primeiro cálculo

### Requisito

- Go 1.22 ou superior.

### Rodar direto pelo código

```bash
git clone https://github.com/allyxzs/ara314.git
cd ara314
go run . integrate --expr "sin(x)" --a 0 --b pi --method compare
```

O exemplo calcula `∫₀ᵖⁱ sin(x) dx`, cujo valor é aproximadamente `2`.

### Criar um executável

```bash
go build -o ara314 .
./ara314 integrate --expr "x^2" --a 0 --b 3 --method simpson
```

No PowerShell, execute `./ara314.exe integrate ...` após compilar.

## Exemplos de uso

### Compare as regras para uma curva trigonométrica

```bash
go run . integrate --expr "sin(x)" --a 0 --b pi --n 1000 --method compare
```

Saída ilustrativa:

```text
ARA 314 · LABORATÓRIO DE ÁREAS E INTEGRAIS
Função     f(x) = sin(x)
Intervalo  [0, 3.1415927]
Medida     integral assinada

MÉTODOS NUMÉRICOS
método     │ integral         │ erro estimado    │ subintervalos
simpson    │  2.0000000000e+00 │ 1.8e-13          │ 2000
trapezoid  │  1.9999995888e+00 │ 4.1e-07          │ 2000
```

Os valores dependem do número de subintervalos e da precisão de ponto flutuante.

### Calcule a área geométrica de uma função que cruza o eixo

```bash
go run . integrate --expr "x" --a -2 --b 3 --method compare --abs-area
```

Sem `--abs-area`, áreas acima e abaixo do eixo se cancelam na integral assinada. Com a opção, as duas regiões são somadas como áreas positivas.

### Use uma função composta

```bash
go run . integrate --expr "exp(-x^2)" --a -2 --b 2 --n 2000 --method simpson
```

Use `*` explícito para multiplicar, como em `2*x`. As funções trigonométricas usam radianos.

### Envie o resultado para outro programa

```bash
go run . integrate --expr "sqrt(x)" --a 0 --b 9 --method compare --json
```

O objeto JSON contém `expression`, `from`, `to`, `absolute_area` e uma lista `results`. Cada resultado traz `method`, `integral`, `error_estimate` e `intervals`.

## Opções da linha de comando

| Opção | Padrão | Descrição |
| --- | --- | --- |
| `--expr` | `sin(x)` | Função matemática em `x` |
| `--a` | `0` | Limite inicial da integral |
| `--b` | `pi` | Limite final da integral |
| `--n` | `1000` | Subintervalos antes do refinamento; entre 2 e 1.000.000 |
| `--method` | `compare` | `simpson`, `trapezoid` ou `compare` |
| `--abs-area` | `false` | Integra o valor absoluto de `f(x)` |
| `--json` | `false` | Imprime o relatório como JSON |

Simpson precisa de uma quantidade **par** de subintervalos. O programa avisa se `--n` for ímpar quando esse método estiver selecionado.

## Como interpretar o erro estimado

O programa calcula cada método com `n` subintervalos e novamente com `2n`. O relatório exibe a aproximação refinada e estima o erro pela diferença entre as duas:

- Simpson: `|S(2n) − S(n)| / 15`
- Trapézios: `|T(2n) − T(n)| / 3`

Essas estimativas funcionam como indicadores práticos para funções suficientemente suaves. Uma descontinuidade ou singularidade dentro do intervalo pode invalidar a estimativa; verifique o domínio da função antes de interpretar o resultado.

## Por dentro do projeto

```text
.
├── main.go          # interface de linha de comando e integração composta
├── expression.go    # parser e avaliador de funções matemáticas
├── go.mod
└── assets/
    ├── logo-ara314.svg
    ├── screenshot-integral.svg
    └── integral-demo.gif
```

O projeto usa apenas a biblioteca padrão do Go. O parser é próprio e não avalia código externo.

## Licença

Licença [MIT](LICENSE).

<div align="center"><sub>ARA 314 · Integralux · Matemática numérica feita para explorar</sub></div>
