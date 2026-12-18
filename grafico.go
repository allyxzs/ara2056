package main

import (
	"fmt"
	"strings"
)

// chartSVG renders the deterministic demo chart (byte-for-byte stable).
func chartSVG() string {
	s := demo()
	height := 90 + len(s.Items)*44
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="900" height="%d" viewBox="0 0 900 %d">`+"\n", height, height)
	b.WriteString(`<rect width="900" height="100%" fill="#070b14"/>` + "\n")
	fmt.Fprintf(&b, `<text x="36" y="44" font-family="sans-serif" font-size="26" font-weight="bold" fill="#f1f5f9">ARA 2056 — Future of Work Scenarios</text>`+"\n")
	fmt.Fprintf(&b, `<text x="36" y="70" font-family="sans-serif" font-size="15" fill="#94a3b8">Transition resilience (0-100) · demo 2026-12-18</text>`+"\n")
	for i, r := range s.Items {
		y := 96 + i*44
		w := r.Score * 4.6
		fmt.Fprintf(&b, `<text x="36" y="%d" font-family="sans-serif" font-size="16" fill="#e2e8f0">%s</text>`+"\n", y+20, r.Name)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="460" height="24" rx="12" fill="#1e293b"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="300" y="%d" width="%.1f" height="24" rx="12" fill="%s"/>`+"\n", y, w, Accent)
		fmt.Fprintf(&b, `<text x="776" y="%d" font-family="sans-serif" font-size="17" font-weight="bold" fill="%s">%.1f</text>`+"\n", y+20, Accent, r.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
