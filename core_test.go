package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	if len(catalog) != 16 {
		t.Fatalf("catalog = %d, want 16", len(catalog))
	}
	for _, o := range catalog {
		if o.Highlight.EN == "" || o.Highlight.PT == "" || o.Highlight.ES == "" {
			t.Fatalf("%s missing trilingual highlight", o.Name)
		}
	}
}

func TestFilterHemisphere(t *testing.T) {
	south := FilterObservatories(Filter{Hemisphere: "S"})
	if len(south) != 7 {
		t.Fatalf("south = %d, want 7", len(south))
	}
	for _, o := range south {
		if o.Hemisphere != "S" {
			t.Fatalf("%s not southern", o.Name)
		}
	}
	chile := FilterObservatories(Filter{Query: "chile"})
	if len(chile) != 5 {
		t.Fatalf("chile = %d, want 5", len(chile))
	}
	high := FilterObservatories(Filter{MinAltitude: 4000})
	if len(high) != 2 { // Hanle, Mauna Kea
		t.Fatalf("high = %d, want 2", len(high))
	}
}

func TestStatsAndScore(t *testing.T) {
	res := RunFilter(Filter{})
	if res.Stats.Total != 16 || res.Stats.North+res.Stats.South != 16 {
		t.Fatalf("stats %+v", res.Stats)
	}
	if res.Stats.HighestName != "Hanle" || res.Stats.HighestM != 4500 {
		t.Fatalf("highest %+v", res.Stats)
	}
	if res.Stats.BestSeeing != 0.5 {
		t.Fatalf("best seeing %v", res.Stats.BestSeeing)
	}
	for i := 1; i < len(res.Observatories); i++ {
		if res.Observatories[i-1].Score < res.Observatories[i].Score {
			t.Fatal("not sorted by score")
		}
	}
	if res.Stats.TopScoreName != res.Observatories[0].Name {
		t.Fatal("top score mismatch")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() {
		t.Fatal("chart not deterministic")
	}
	if !strings.Contains(ChartSVG(), "Mauna Kea") {
		t.Fatal("chart missing Mauna Kea")
	}
}

func dictKeys(t *testing.T, lang, next string) map[string]bool {
	t.Helper()
	start := strings.Index(pageHTML, "\""+lang+"\": {")
	if start < 0 {
		t.Fatalf("dict %s not found", lang)
	}
	seg := pageHTML[start:]
	if next != "" {
		end := strings.Index(seg, "\""+next+"\":")
		seg = seg[:end]
	} else if end := strings.Index(seg, "};"); end > 0 {
		seg = seg[:end]
	}
	keys := map[string]bool{}
	for _, m := range regexp.MustCompile(`"([a-z_]+)":`).FindAllStringSubmatch(seg, -1) {
		keys[m[1]] = true
	}
	delete(keys, lang)
	return keys
}

func TestTrilingualPage(t *testing.T) {
	en, pt, es := dictKeys(t, "en", "pt"), dictKeys(t, "pt", "es"), dictKeys(t, "es", "")
	if len(en) < 15 {
		t.Fatalf("en keys %v", en)
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(pt) != len(en) || len(es) != len(en) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for _, token := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara-lang"} {
		if !strings.Contains(pageHTML, token) {
			t.Fatalf("page missing %s", token)
		}
	}
	// I18N JSON must parse.
	i := strings.Index(pageHTML, "const I18N=")
	j := strings.Index(pageHTML[i:], ";\n")
	var parsed map[string]map[string]string
	if err := json.Unmarshal([]byte(pageHTML[i+len("const I18N="):i+j]), &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 3 {
		t.Fatalf("langs %d", len(parsed))
	}
}

func TestReadmesLinked(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	pt, err := os.ReadFile("README.pt-BR.md")
	if err != nil {
		t.Fatal(err)
	}
	es, err := os.ReadFile("README.es.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README.md missing links")
	}
	for _, d := range []string{string(en), string(pt), string(es)} {
		if !strings.Contains(d, "assets/demo.gif") || !strings.Contains(d, "127.0.0.1:14840") {
			t.Fatal("readme missing demo/port")
		}
	}
}
