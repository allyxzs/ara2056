package main

import (
	"os"
	"strings"
	"testing"
)

func TestDemoDeterministic(t *testing.T) {
	if demo().Count != 6 || demo().Top != demo().Items[0].Name {
		t.Fatal("demo shape")
	}
	if report(demo(), "en") != report(demo(), "en") {
		t.Fatal("report not deterministic")
	}
}

func TestRankingSorted(t *testing.T) {
	items := demo().Items
	for i := 1; i < len(items); i++ {
		if items[i-1].Score < items[i].Score {
			t.Fatal("not sorted desc")
		}
	}
}

func TestBands(t *testing.T) {
	cases := map[float64]string{90: "high", 60: "moderate", 40: "watch", 10: "low"}
	for score, want := range cases {
		if band(score) != want {
			t.Fatalf("band(%v) != %s", score, want)
		}
	}
}

func TestScoreBounds(t *testing.T) {
	for _, it := range demoItems {
		if s := scoreItem(it); s < 0 || s > 100 {
			t.Fatalf("score out of bounds: %v", s)
		}
	}
}

func TestEmptyRejected(t *testing.T) {
	if _, err := analyze(nil); err == nil {
		t.Fatal("empty should fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	if chartSVG() != chartSVG() || !strings.Contains(chartSVG(), Accent) {
		t.Fatal("chart")
	}
}

func TestReportLanguages(t *testing.T) {
	for _, lang := range []string{"en", "pt", "es"} {
		if !strings.Contains(report(demo(), lang), "2026-12-18") {
			t.Fatal(lang)
		}
	}
}

func TestExampleFile(t *testing.T) {
	data, err := os.ReadFile("exemplo/items.json")
	if err != nil {
		t.Fatal(err)
	}
	items, err := parseItems(data)
	if err != nil || len(items) != 6 {
		t.Fatalf("example: %v %d", err, len(items))
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, key := range []string{"subtitle", "scoreLabel", "average", "topItem", "itemsLabel", "analyze", "inputLabel", "results", "bandHigh", "bandModerate", "bandWatch", "bandLow", "privacy", "limits", "demoNote", "fieldA", "fieldB", "fieldC", "errorMsg", "localOnly"} {
		if strings.Count(pagina, `"`+key+`":`) != 3 {
			t.Fatalf("key %s not in 3 dictionaries", key)
		}
	}
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", "ara2056-lang"} {
		if !strings.Contains(pagina, needle) {
			t.Fatal("missing " + needle)
		}
	}
}

func TestReadmesLink(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		if !strings.Contains(text, "README.pt-BR.md") || !strings.Contains(text, "README.es.md") || !strings.Contains(text, "assets/demo.gif") {
			t.Fatal(name + " links")
		}
	}
}
