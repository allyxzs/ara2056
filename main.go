package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

// CLI + local server for ARA 2056: demo | plan <items.json> | grafico [out.svg] | serve | --version.
func main() {
	args := os.Args[1:]
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	lang := "en"
	asJSON := false
	var rest []string
	for i := 1; i < len(args); i++ {
		switch {
		case args[i] == "--lang" && i+1 < len(args):
			lang = args[i+1]
			i++
		case args[i] == "--json":
			asJSON = true
		default:
			rest = append(rest, args[i])
		}
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara2056 " + Versao)
	case "demo":
		printSummary(demo(), lang, asJSON)
	case "plan":
		if len(rest) == 0 {
			fmt.Fprintln(os.Stderr, "usage: ara2056 plan exemplo/items.json")
			os.Exit(2)
		}
		data, err := os.ReadFile(rest[0])
		if err != nil {
			fatal(err)
		}
		items, err := parseItems(data)
		if err != nil {
			fatal(err)
		}
		s, err := analyze(items)
		if err != nil {
			fatal(err)
		}
		printSummary(s, lang, asJSON)
	case "grafico":
		out := "assets/grafico.svg"
		if len(rest) > 0 {
			out = rest[0]
		}
		if err := os.WriteFile(out, []byte(chartSVG()), 0o644); err != nil {
			fatal(err)
		}
		fmt.Println("wrote", out)
	case "serve":
		serve()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\nusage: ara2056 demo|plan|grafico|serve|--version\n", cmd)
		os.Exit(2)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}

func printSummary(s Summary, lang string, asJSON bool) {
	if asJSON {
		data, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(data))
		return
	}
	fmt.Println(report(s, lang))
}

func parseItems(data []byte) ([]Item, error) {
	var wrapped struct {
		Items []Item `json:"items"`
	}
	if err := json.Unmarshal(data, &wrapped); err == nil && wrapped.Items != nil {
		return wrapped.Items, nil
	}
	var bare []Item
	if err := json.Unmarshal(data, &bare); err != nil {
		return nil, err
	}
	return bare, nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]string{"error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(pagina))
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": Agente, "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, demo())
	})
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "POST only"})
			return
		}
		var payload struct {
			Items []map[string]any `json:"items"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		items := make([]Item, 0, len(payload.Items))
		for _, m := range payload.Items {
			name, _ := m["name"].(string)
			a, aok := m[FieldA].(float64)
			b, bok := m[FieldB].(float64)
			c, cok := m[FieldC].(float64)
			if !aok || !bok || !cok || strings.TrimSpace(name) == "" {
				writeJSON(w, 400, map[string]string{"error": "each item needs name and the three numeric fields"})
				return
			}
			items = append(items, Item{Name: name, A: a, B: b, C: c})
		}
		s, err := analyze(items)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, s)
	})
	return mux
}

func serve() {
	addr := fmt.Sprintf("127.0.0.1:%d", Porta)
	fmt.Printf("ARA 2056 at http://%s (Ctrl+C to stop)\n", addr)
	if err := http.ListenAndServe(addr, handler()); err != nil {
		fatal(err)
	}
}
