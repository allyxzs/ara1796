package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

var cliText = map[string]map[string]string{
	"en": {"demo": "demo, reference", "weeks": "weeks", "balance": "balance",
		"peaks": "peaks", "breaks": "breaks", "next": "next key date",
		"in_days": "in %d days", "conflicts": "conflicts", "none": "none",
		"recs": "recommendations", "maxload": "max weekly load"},
	"pt": {"demo": "demo, referência", "weeks": "semanas", "balance": "equilíbrio",
		"peaks": "picos", "breaks": "pausas", "next": "próxima data-chave",
		"in_days": "em %d dias", "conflicts": "conflitos", "none": "nenhum",
		"recs": "recomendações", "maxload": "carga semanal máxima"},
	"es": {"demo": "demo, referencia", "weeks": "semanas", "balance": "equilibrio",
		"peaks": "picos", "breaks": "descansos", "next": "próxima fecha clave",
		"in_days": "en %d días", "conflicts": "conflictos", "none": "ninguno",
		"recs": "recomendaciones", "maxload": "carga semanal máxima"},
}

func printReport(r Report, lang string) {
	t := cliText[lang]
	fmt.Printf("ARA 1796 — Season Calendar Planner (%s %s)\n", t["demo"], r.Reference)
	fmt.Printf("%s · %s → %s · %d %s\n", r.Athlete, r.Start, r.End, r.Weeks, t["weeks"])
	for _, e := range r.Events {
		fmt.Printf("- %s  %-28s %-11s intensity %2d  week %2d  (%+d d)\n",
			e.Date, e.Name, e.Type, e.Intensity, e.Week, e.DaysFrom)
	}
	fmt.Printf("%s %d/100 · %s %d · %s %d · %s %.1f (week %d)\n",
		t["balance"], r.Stats.BalanceScore, t["peaks"], r.Stats.Peaks,
		t["breaks"], r.Stats.Breaks, t["maxload"], r.Stats.MaxWeekLoad, r.Stats.MaxWeek)
	if r.NextKey != nil {
		fmt.Printf("%s: %s (%s, "+t["in_days"]+")\n", t["next"], r.NextKey.Name, r.NextKey.Date, r.NextKey.DaysFrom)
	}
	if len(r.Conflicts) == 0 {
		fmt.Printf("%s: %s\n", t["conflicts"], t["none"])
	}
	for _, c := range r.Conflicts {
		fmt.Printf("%s: %s — %s × %s (%d d)\n", t["conflicts"], c.Code, c.A, c.B, c.Days)
	}
	fmt.Printf("%s: %v\n", t["recs"], r.Recommendations)
}

func usage() {
	fmt.Println("ARA 1796 — Season Calendar Planner " + version)
	fmt.Println("usage: ara1796 demo [--lang en|pt|es] | plan <file.json> [--lang ..] | grafico <out.svg> | serve | --version")
}

func main() {
	args := os.Args[1:]
	lang := "en"
	filtered := []string{}
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
			continue
		}
		filtered = append(filtered, args[i])
	}
	if _, ok := cliText[lang]; !ok {
		fmt.Fprintln(os.Stderr, "lang must be en|pt|es")
		os.Exit(2)
	}
	if len(filtered) == 0 {
		usage()
		return
	}
	switch filtered[0] {
	case "--version", "version":
		fmt.Println("ara1796 " + version)
	case "demo":
		rep, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(rep, lang)
	case "plan":
		if len(filtered) < 2 {
			fmt.Fprintln(os.Stderr, "plan needs a JSON file (see exemplo/temporada.json)")
			os.Exit(2)
		}
		raw, err := os.ReadFile(filtered[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(raw, &in); err != nil {
			fmt.Fprintln(os.Stderr, "invalid JSON:", err)
			os.Exit(1)
		}
		rep, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printReport(rep, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(filtered) > 1 {
			out = filtered[1]
		}
		rep, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(out, []byte(GraficoSVG(rep)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}
