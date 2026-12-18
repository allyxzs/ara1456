package main

import (
	"fmt"
	"math"
	"strings"
)

// ChartSVG renders the landmarks on a log10 distance axis with zone
// bands. Deterministic byte-for-byte: fixed data, fixed formatting.
func ChartSVG() string {
	const (
		x0, x1 = 70.0, 830.0 // axis ends: 1 AU .. 268,000 AU
		yAxis  = 300.0
	)
	x := func(au float64) float64 {
		return x0 + LogFraction(au)*(x1-x0)
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 880 460" role="img" aria-label="Oort cloud scale, log axis in AU">` + "\n")
	b.WriteString(`<rect width="880" height="460" fill="#0a0d1f"/><text x="40" y="46" font-family="monospace" font-size="23" font-weight="700" fill="#eef0ff">ARA 1456 — From Earth to the Oort cloud (log scale, AU)</text>` + "\n")
	b.WriteString(`<text x="40" y="74" font-family="monospace" font-size="14" fill="#a5b4fc">each step ×10 · planets · Kuiper · scattered · Hills/inner Oort · outer Oort · Proxima</text>` + "\n")

	// Zone bands behind the axis.
	bands := []struct {
		from, to float64
		label    string
		color    string
	}{
		{1, 30, "planets", "#38bdf8"},
		{30, 55, "Kuiper", "#34d399"},
		{55, 2000, "scattered", "#facc15"},
		{2000, 20000, "Hills / inner Oort", "#c084fc"},
		{20000, 100000, "outer Oort", "#a5b4fc"},
		{100000, 268000, "beyond", "#f472b6"},
	}
	for _, band := range bands {
		bx, bw := x(band.from), x(band.to)-x(band.from)
		b.WriteString(fmt.Sprintf(`<rect x="%.1f" y="120" width="%.1f" height="180" fill="%s" opacity="0.16"/>`+"\n", bx, bw, band.color))
		if bw > 46 {
			b.WriteString(fmt.Sprintf(`<text x="%.1f" y="142" font-family="monospace" font-size="12" fill="%s">%s</text>`+"\n", bx+6, band.color, band.label))
		}
	}

	// Decade gridlines.
	for decade := 0; decade <= 5; decade++ {
		au := math.Pow(10, float64(decade))
		gx := x(au)
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="120" x2="%.1f" y2="300" stroke="#a5b4fc" stroke-dasharray="4 5" opacity="0.45"/>`, gx, gx))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="322" font-family="monospace" font-size="13" fill="#c7d2fe">%s</text>`+"\n", gx-14, decadeLabel(decade)))
	}
	b.WriteString(fmt.Sprintf(`<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#e0e7ff" stroke-width="3"/>`+"\n", x0, yAxis, x1, yAxis))

	// Landmarks, alternating label heights to avoid collisions.
	for i, lm := range Landmarks() {
		lx := x(lm.AU)
		above := i%2 == 0
		ly := 210.0
		if above {
			ly = 168
		}
		b.WriteString(fmt.Sprintf(`<line x1="%.1f" y1="%.0f" x2="%.1f" y2="%.0f" stroke="#a5b4fc" opacity="0.7"/>`, lx, ly+8, lx, yAxis))
		b.WriteString(fmt.Sprintf(`<circle cx="%.1f" cy="%.0f" r="8" fill="#a5b4fc" stroke="#ffffff" stroke-width="2"/>`, lx, yAxis))
		anchor := "middle"
		tx := lx
		if lx < 130 {
			anchor, tx = "start", lx-6
		}
		if lx > 770 {
			anchor, tx = "end", lx+6
		}
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.0f" text-anchor="%s" font-family="monospace" font-size="14" font-weight="700" fill="#eef0ff">%s</text>`, tx, ly, anchor, lm.Name))
		b.WriteString(fmt.Sprintf(`<text x="%.1f" y="%.0f" text-anchor="%s" font-family="monospace" font-size="12" fill="#a5b4fc">%s AU</text>`+"\n", tx, ly+18, anchor, commaAU(lm.AU)))
	}

	b.WriteString(`<text x="40" y="392" font-family="monospace" font-size="14" fill="#c7d2fe">Voyager at ~17 km/s needs ~28,000 years to cross 100,000 AU; light needs ~1.58 years.</text>` + "\n")
	b.WriteString(`<text x="40" y="418" font-family="monospace" font-size="13" fill="#818cf8">approximate textbook boundaries · local-first · ara1456</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}

func decadeLabel(d int) string {
	return []string{"1", "10", "100", "1,000", "10,000", "100,000"}[d]
}

func commaAU(au float64) string {
	if au != math.Trunc(au) {
		return fmt.Sprintf("%.4g", au)
	}
	s := fmt.Sprintf("%.0f", au)
	if len(s) <= 3 {
		return s
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	return s + "," + strings.Join(parts, ",")
}
