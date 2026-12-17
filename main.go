package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1100 — Healthy Sleep Companion (demo, 2026-12-17)",
		"pt": "ARA 1100 — Companheiro de Sono Saudável (demo, 2026-12-17)",
		"es": "ARA 1100 — Compañero de Sueño Saludable (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, n := range s.Nights {
		fmt.Printf("- %s  %s -> %s  %5.2f h  quality %.0f/5  awakenings %d  score %.1f\n",
			n.Date, n.Bedtime, n.Wake, n.DurationH, n.Quality, n.Awakenings, n.Score)
	}
	fmt.Printf("avg %.2f h · quality %.2f/5 · consistency %.1f/100 · bed %s wake %s · debt %.2f h vs %.0f h target · tips %v\n",
		s.AvgDurationH, s.AvgQuality, s.Consistency, s.MeanBedtime, s.MeanWake, s.SleepDebtH, s.TargetH, s.Tips)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) && (args[i+1] == "pt" || args[i+1] == "es") {
			return args[i+1]
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1100 1.0.0")
	case "demo":
		s, err := Analyze(DemoEntries(), 8)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "analyze", "analisar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1100 analyze exemplo/sono.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req analyzeRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Analyze(req.Entries, req.TargetH)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoEntries())), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | analyze <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
