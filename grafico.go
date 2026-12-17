package main

import (
	"fmt"
	"strings"
)

// ChartSVG draws sleep duration per demo night vs the 8h target line.
// Deterministic byte for byte.
func ChartSVG(entries []Entry) string {
	s, _ := Analyze(entries, 8)
	w := 980
	h := 120 + len(s.Nights)*52
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", w, h, w, h)
	b.WriteString("<defs><linearGradient id=\"g\" x1=\"0\" x2=\"1\"><stop offset=\"0\" stop-color=\"#6366f1\"/><stop offset=\"1\" stop-color=\"#818cf8\"/></linearGradient></defs>\n")
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" fill=\"#0b0e24\"/>\n", w, h)
	b.WriteString("<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"28\" font-weight=\"700\" fill=\"#e0e7ff\">ARA 1100 — sleep duration per night</text>\n")
	fmt.Fprintf(&b, "<text x=\"36\" y=\"76\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#a5b4fc\">avg %.2f h · consistency %.1f/100 · mean bedtime %s · wake %s</text>\n",
		s.AvgDurationH, s.Consistency, s.MeanBedtime, s.MeanWake)
	// target line at 8h (scale: 60 px per hour from x=210)
	tx := 210 + 8*60
	fmt.Fprintf(&b, "<line x1=\"%d\" y1=\"96\" x2=\"%d\" y2=\"%d\" stroke=\"#fbbf24\" stroke-width=\"2\" stroke-dasharray=\"6 5\"/>\n", tx, tx, h-24)
	fmt.Fprintf(&b, "<text x=\"%d\" y=\"92\" font-family=\"sans-serif\" font-size=\"13\" fill=\"#fbbf24\">target 8h</text>\n", tx-24)
	for i, n := range s.Nights {
		y := 112 + i*52
		bw := int(n.DurationH * 60)
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" fill=\"#c7d2fe\">%s</text>", y+20, n.Date[5:])
		fmt.Fprintf(&b, "<rect x=\"210\" y=\"%d\" width=\"%d\" height=\"26\" rx=\"13\" fill=\"url(#g)\"/>", y, bw)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"15\" font-weight=\"700\" fill=\"#e0e7ff\">%.2f h · ★%.0f</text>\n", 224+bw, y+20, n.DurationH, n.Quality)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
