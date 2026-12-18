package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

var zoneNames = map[string]map[string]string{
	"en": {"planets": "planets", "kuiper": "Kuiper belt", "scattered": "scattered disc", "hills": "Hills / inner Oort", "outer_oort": "outer Oort", "beyond": "beyond Oort"},
	"pt": {"planets": "planetas", "kuiper": "cinturão de Kuiper", "scattered": "disco espalhado", "hills": "Hills / Oort interna", "outer_oort": "Oort externa", "beyond": "além da Oort"},
	"es": {"planets": "planetas", "kuiper": "cinturón de Kuiper", "scattered": "disco disperso", "hills": "Hills / Oort interna", "outer_oort": "Oort externa", "beyond": "más allá de Oort"},
}

func printExplore(ex Explore, lang string) {
	fmt.Printf("%12s AU  %-20s %14.4g km  %10.6f ly  light %10.2f s  Voyager %10.2f yr  Parker %9.2f yr  log %.3f\n",
		commaAU(ex.AU), zoneNames[lang][ex.Zone], ex.Km, ex.LightYears, ex.LightTimeSeconds,
		ex.VoyagerYears, ex.ParkerYears, ex.LogFraction)
}

func printDemo(lang string) {
	titles := map[string]string{
		"en": "ARA 1456 — Oort Cloud Explorer (demo, 2026-12-18)",
		"pt": "ARA 1456 — Explorador da Nuvem de Oort (demo, 2026-12-18)",
		"es": "ARA 1456 — Explorador de la Nube de Oort (demo, 2026-12-18)",
	}
	fmt.Println(titles[lang])
	d := DemoData()
	for _, lm := range d.Landmarks {
		fmt.Printf("%-20s ", lm.Name)
		printExplore(lm.Explore, lang)
	}
	labels := map[string]string{"en": "example 50,000 AU:", "pt": "exemplo 50.000 AU:", "es": "ejemplo 50.000 AU:"}
	fmt.Print(labels[lang], " ")
	printExplore(d.Example, lang)
}

type exploreFile struct {
	AU          *float64  `json:"au"`
	DistancesAU []float64 `json:"distances_au"`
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
		fmt.Println("ara1456 1.0.0")
	case "demo":
		printDemo(lang)
	case "explore", "explorar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1456 explore exemplo/escalas.json | ara1456 explore <au>")
			os.Exit(2)
		}
		var aus []float64
		if strings.HasSuffix(args[1], ".json") {
			raw, err := os.ReadFile(args[1])
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			var f exploreFile
			if err := json.Unmarshal(raw, &f); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			aus = f.DistancesAU
			if f.AU != nil {
				aus = append(aus, *f.AU)
			}
		} else {
			v, err := strconv.ParseFloat(args[1], 64)
			if err != nil {
				fmt.Fprintln(os.Stderr, "invalid AU value:", args[1])
				os.Exit(2)
			}
			aus = []float64{v}
		}
		results, err := ExploreMany(aus)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, ex := range results {
			printExplore(ex, lang)
		}
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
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
		fmt.Fprintln(os.Stderr, "commands: demo | explore <file.json|au> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
