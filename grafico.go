package main

import (
	"fmt"
	"strings"
)

var phaseColor = map[string]string{
	"base": "#38bdf8", "build": "#fb923c", "taper": "#facc15",
	"peak": "#f87171", "recovery": "#a78bfa", "break": "#4ade80",
}

// GraficoSVG renders weekly planned load, coloured by phase. Deterministic.
func GraficoSVG(r Report) string {
	const w, h, pad, base = 960, 420, 56, 340
	max := r.Stats.MaxWeekLoad
	if max < 10 {
		max = 10
	}
	bw := float64(w-2*pad) / float64(r.Weeks)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#140d06"/>`+"\n", w, h)
	b.WriteString(`<text x="56" y="40" fill="#f5ede4" font-family="sans-serif" font-size="22" font-weight="bold">ARA 1796 — Season Calendar Planner</text>` + "\n")
	fmt.Fprintf(&b, `<text x="56" y="66" fill="#c9b8a6" font-family="sans-serif" font-size="14">Weekly planned load by phase · %s · %d weeks from %s</text>`+"\n", r.Athlete, r.Weeks, r.Start)
	for _, wk := range r.WeekPlan {
		x := float64(pad) + float64(wk.Index-1)*bw
		bh := wk.Load / max * 230
		if bh < 3 {
			bh = 3
		}
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="%s"><title>week %d · %s · load %.1f</title></rect>`+"\n",
			x+1, float64(base)-bh, bw-2, bh, phaseColor[wk.Phase], wk.Index, wk.Phase, wk.Load)
	}
	fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#5b4632" stroke-width="2"/>`+"\n", pad, base, w-pad, base)
	lx := pad
	for _, p := range []string{"base", "build", "taper", "peak", "recovery", "break"} {
		fmt.Fprintf(&b, `<rect x="%d" y="362" width="14" height="14" rx="3" fill="%s"/><text x="%d" y="374" fill="#e8dccb" font-family="sans-serif" font-size="13">%s</text>`+"\n",
			lx, phaseColor[p], lx+20, p)
		lx += 128
	}
	fmt.Fprintf(&b, `<text x="56" y="404" fill="#c9b8a6" font-family="sans-serif" font-size="13">balance %d/100 · peaks %d · breaks %d · longest stretch without a break %d days</text>`+"\n",
		r.Stats.BalanceScore, r.Stats.Peaks, r.Stats.Breaks, r.Stats.LongestGap)
	b.WriteString("</svg>\n")
	return b.String()
}
