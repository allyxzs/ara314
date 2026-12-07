package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"
)

type Estimate struct {
	Method       string  `json:"method"`
	Integral     float64 `json:"integral"`
	ErrorEstimate float64 `json:"error_estimate"`
	Intervals   int     `json:"intervals"`
}

type Report struct {
	Expression string     `json:"expression"`
	From       float64    `json:"from"`
	To         float64    `json:"to"`
	Absolute   bool       `json:"absolute_area"`
	Results    []Estimate `json:"results"`
}

func main() {
	if len(os.Args) < 2 || os.Args[1] != "integrate" {
		usage()
		return
	}
	fs := flag.NewFlagSet("integrate", flag.ExitOnError)
	expr := fs.String("expr", "sin(x)", "função de x")
	a := fs.Float64("a", 0, "limite inicial")
	b := fs.Float64("b", math.Pi, "limite final")
	n := fs.Int("n", 1000, "número de subintervalos")
	method := fs.String("method", "compare", "simpson, trapezoid ou compare")
	absArea := fs.Bool("abs-area", false, "calcular área geométrica, ignorando sinal")
	jsonOut := fs.Bool("json", false, "imprimir o relatório em JSON")
	_ = fs.Parse(os.Args[2:])
	if *n < 2 || *n > 1_000_000 { fatal("--n deve estar entre 2 e 1.000.000") }
	if *a == *b { fatal("os limites precisam ser diferentes") }
	if strings.Contains(strings.ToLower(*method), "simpson") || strings.EqualFold(*method, "compare") {
		if *n%2 != 0 { fatal("o método de Simpson exige um número par de subintervalos") }
	}
	f, err := compile(*expr)
	if err != nil { fatal("expressão inválida: " + err.Error()) }
	if *absArea {
		original := f
		f = func(x float64) float64 { return math.Abs(original(x)) }
	}
	var methods []string
	switch strings.ToLower(*method) {
	case "simpson": methods = []string{"simpson"}
	case "trapezoid", "trapezoidal": methods = []string{"trapezoid"}
	case "compare": methods = []string{"simpson", "trapezoid"}
	default: fatal("método desconhecido: use simpson, trapezoid ou compare")
	}
	report := Report{Expression:*expr, From:*a, To:*b, Absolute:*absArea}
	for _, name := range methods {
		coarse, err := integrate(f, *a, *b, *n, name)
		if err != nil { fatal(err.Error()) }
		fine, err := integrate(f, *a, *b, *n*2, name)
		if err != nil { fatal(err.Error()) }
		factor := 3.0
		if name == "simpson" { factor = 15 }
		report.Results = append(report.Results, Estimate{
			Method:name, Integral:fine, ErrorEstimate:math.Abs(fine-coarse)/factor, Intervals:*n*2,
		})
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout); enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil { fatal(err.Error()) }
		return
	}
	printReport(report)
}

func usage() {
	fmt.Println("ARA 314 · agente de integração numérica")
	fmt.Println("Uso: go run . integrate [opções]")
	fmt.Println(`Exemplo: go run . integrate --expr "sin(x)" --a 0 --b 3.14159 --method compare`)
	fmt.Println("Opções: --expr, --a, --b, --n, --method, --abs-area, --json")
}

func fatal(message string) { fmt.Fprintln(os.Stderr, "Erro:", message); os.Exit(2) }

func integrate(f func(float64) float64, a,b float64, n int, method string) (float64,error) {
	h := (b-a)/float64(n)
	sum := f(a)+f(b)
	if !finite(sum) { return 0, errors.New("a função não está definida em um dos limites") }
	for i:=1; i<n; i++ {
		y:=f(a+float64(i)*h)
		if !finite(y) { return 0, fmt.Errorf("a função não está definida no ponto x = %.8g",a+float64(i)*h) }
		if method=="simpson" {
			weight:=2.0; if i%2==1 { weight=4 }; sum+=weight*y
		} else { sum+=2*y }
	}
	if method=="simpson" { return sum*h/3,nil }
	return sum*h/2,nil
}

func printReport(r Report) {
	kind:="integral assinada"; if r.Absolute { kind="área geométrica" }
	fmt.Println("╭────────────────────────────────────────────────╮")
	fmt.Println("│  ARA 314  ·  LABORATÓRIO DE ÁREAS E INTEGRAIS  │")
	fmt.Println("╰────────────────────────────────────────────────╯")
	fmt.Printf(" Função     f(x) = %s\n Intervalo  [%.8g, %.8g]\n Medida     %s\n\n",r.Expression,r.From,r.To,kind)
	fmt.Println(" MÉTODOS NUMÉRICOS")
	fmt.Println(" ────────────┬──────────────────┬──────────────────┬──────────────")
	fmt.Printf(" %-10s │ %-16s │ %-16s │ %-12s\n","método","integral","erro estimado","subintervalos")
	fmt.Println(" ────────────┼──────────────────┼──────────────────┼──────────────")
	for _,v:=range r.Results { fmt.Printf(" %-10s │ % .10e │ %.3e       │ %d\n",v.Method,v.Integral,v.ErrorEstimate,v.Intervals) }
	fmt.Println("\n Estimativa refinada com o dobro de subintervalos.")
}

func finite(x float64) bool { return !math.IsNaN(x)&&!math.IsInf(x,0) }
