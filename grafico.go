package main

import (
	"fmt"
	"sort"
	"strings"
)

// Deterministic SVG chart: altitude by observatory.
func ChartSVG() string {
	list := FilterObservatories(Filter{})
	sort.Slice(list, func(i, j int) bool { return list[i].AltitudeM > list[j].AltitudeM })
	const w, pad, row = 960.0, 210.0, 34.0
	h := 70 + row*float64(len(list))
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %.0f %.0f\">", w, h)
	fmt.Fprintf(&b, "<rect width=\"%.0f\" height=\"%.0f\" rx=\"18\" fill=\"#0b0d14\"/>", w, h)
	b.WriteString("<text x=\"24\" y=\"36\" fill=\"#eef1f8\" font-size=\"19\" font-weight=\"bold\">Altitude by ground observatory (m) — ARA 1484</text>")
	for i, o := range list {
		y := 56 + row*float64(i)
		bw := (w - pad - 90) * float64(o.AltitudeM) / 4500
		col := "#a3e635"
		if o.Hemisphere == "S" {
			col = "#22d3ee"
		}
		fmt.Fprintf(&b, "<text x=\"%.0f\" y=\"%.0f\" text-anchor=\"end\" fill=\"#c6cce0\" font-size=\"14\">%s</text>", pad-12, y+16, o.Name)
		fmt.Fprintf(&b, "<rect x=\"%.0f\" y=\"%.0f\" width=\"%.1f\" height=\"18\" rx=\"9\" fill=\"%s\"/>", pad, y, bw, col)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.0f\" fill=\"#eef1f8\" font-size=\"13\">%d</text>", pad+bw+8, y+15, o.AltitudeM)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
