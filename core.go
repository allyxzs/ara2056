package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 2056 — Future of Work Scenarios. Standard library only.
const (
	Agente = "ara2056"
	Porta  = 20560
	Versao = "1.0.0"
	Accent = "#f87171"
	FieldA = "human_skill_share"
	FieldB = "automation_exposure"
	FieldC = "retraining_access"
)

type Item struct {
	Name string  `json:"name"`
	A    float64 `json:"human_skill_share"`
	B    float64 `json:"automation_exposure"`
	C    float64 `json:"retraining_access"`
}

type Scored struct {
	Name  string  `json:"name"`
	A     float64 `json:"human_skill_share"`
	B     float64 `json:"automation_exposure"`
	C     float64 `json:"retraining_access"`
	Score float64 `json:"score"`
	Band  string  `json:"band"`
}

type Summary struct {
	Agente  string   `json:"agente"`
	Porta   int      `json:"porta"`
	Items   []Scored `json:"items"`
	Average float64  `json:"average"`
	Top     string   `json:"top"`
	Count   int      `json:"count"`
}

var demoItems = []Item{
	{Name: "Care worker", A: 92, B: 18, C: 55},
	{Name: "Truck driver", A: 48, B: 74, C: 40},
	{Name: "Teacher", A: 88, B: 25, C: 70},
	{Name: "Data entry clerk", A: 22, B: 91, C: 35},
	{Name: "Electrician", A: 76, B: 32, C: 65},
	{Name: "Graphic designer", A: 81, B: 58, C: 60},
}

func band(score float64) string {
	switch {
	case score >= 75:
		return "high"
	case score >= 55:
		return "moderate"
	case score >= 35:
		return "watch"
	default:
		return "low"
	}
}

func norm(v, cap float64, invert bool) float64 {
	x := v / cap
	if x < 0 {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	if invert {
		return 1 - x
	}
	return x
}

func scoreItem(it Item) float64 {
	total := 0.45*norm(it.A, 100, false) +
		0.35*norm(it.B, 100, true) +
		0.2*norm(it.C, 100, false)
	return math.Round((total*100+1e-9)*10) / 10
}

func analyze(items []Item) (Summary, error) {
	if len(items) == 0 {
		return Summary{}, fmt.Errorf("items must be a non-empty list")
	}
	out := make([]Scored, 0, len(items))
	sum := 0.0
	for _, it := range items {
		if strings.TrimSpace(it.Name) == "" {
			return Summary{}, fmt.Errorf("each item needs a name")
		}
		s := scoreItem(it)
		sum += s
		out = append(out, Scored{Name: it.Name, A: it.A, B: it.B, C: it.C, Score: s, Band: band(s)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score > out[j].Score
		}
		return out[i].Name < out[j].Name
	})
	avg := math.Round((sum/float64(len(out))+1e-9)*10) / 10
	return Summary{Agente: Agente, Porta: Porta, Items: out, Average: avg, Top: out[0].Name, Count: len(out)}, nil
}

func demo() Summary {
	s, _ := analyze(demoItems)
	return s
}

var titles = map[string]string{
	"en": "ARA 2056 — Future of Work Scenarios",
	"pt": "ARA 2056 — Cenários do Futuro do Trabalho",
	"es": "ARA 2056 — Escenarios del Futuro del Trabajo",
}

func report(s Summary, lang string) string {
	title, ok := titles[lang]
	if !ok {
		title = titles["en"]
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s (demo, 2026-12-18)\n", title)
	for _, r := range s.Items {
		fmt.Fprintf(&b, "- %-22s %5.1f  %s\n", r.Name, r.Score, r.Band)
	}
	fmt.Fprintf(&b, "average %.1f · top %s · %d items", s.Average, s.Top, s.Count)
	return b.String()
}
