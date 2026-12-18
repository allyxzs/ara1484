package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func demo(lang string) {
	res := RunFilter(Filter{})
	title := map[string]string{
		"en": "ARA 1484 — Ground Observatories Atlas (demo, 2026-12-18)",
		"pt": "ARA 1484 — Atlas de Observatórios Terrestres (demo, 2026-12-18)",
		"es": "ARA 1484 — Atlas de Observatorios Terrestres (demo, 2026-12-18)",
	}[lang]
	if title == "" {
		title = "ARA 1484 — Ground Observatories Atlas (demo, 2026-12-18)"
	}
	fmt.Println(title)
	for _, o := range res.Observatories[:6] {
		fmt.Printf("- %-24s %5d m  %-16s seeing %.1f\"  %d clear nights  score %.1f\n",
			o.Name, o.AltitudeM, o.Country, o.SeeingArcsec, o.ClearNights, o.Score)
	}
	fmt.Printf("%d observatories · %d north / %d south · highest %s (%d m) · top score %s\n",
		res.Stats.Total, res.Stats.North, res.Stats.South, res.Stats.HighestName, res.Stats.HighestM, res.Stats.TopScoreName)
}

func main() {
	args := os.Args[1:]
	lang := "en"
	var rest []string
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) {
			lang = args[i+1]
			i++
		} else {
			rest = append(rest, args[i])
		}
	}
	cmd := "demo"
	if len(rest) > 0 {
		cmd = rest[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1484 1.0.0")
	case "serve":
		fmt.Printf("ARA 1484 Ground Observatories Atlas at http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "grafico":
		out := "assets/grafico.svg"
		if len(rest) > 1 {
			out = rest[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "filter":
		if len(rest) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1484 filter <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(rest[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var f Filter
		if err := json.Unmarshal(data, &f); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(RunFilter(f))
	default:
		demo(lang)
	}
}
