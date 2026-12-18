package main

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// ARA 1796 — Season Calendar Planner.
// Turns a season skeleton (start date, length in weeks, key dates typed as
// peak / break / key / competition / training) into a week-by-week plan:
// phase per week (base, build, taper, peak, recovery, break), planned load,
// spacing conflicts between peaks and breaks, countdowns and recommendations.

const dateLayout = "2006-01-02"

var eventTypes = map[string]bool{
	"peak": true, "break": true, "key": true, "competition": true, "training": true,
}

// loadWeight scales an event's intensity into planned weekly load points.
var loadWeight = map[string]float64{
	"peak": 2.0, "competition": 1.5, "key": 1.2, "training": 1.0, "break": 0.0,
}

type Event struct {
	Name      string `json:"name"`
	Date      string `json:"date"`
	Type      string `json:"type"`
	Intensity int    `json:"intensity"`
}

type Input struct {
	Athlete   string  `json:"athlete"`
	Start     string  `json:"start"`
	Weeks     int     `json:"weeks"`
	Reference string  `json:"reference"`
	Events    []Event `json:"events"`
}

type EventOut struct {
	Name      string `json:"name"`
	Date      string `json:"date"`
	Type      string `json:"type"`
	Intensity int    `json:"intensity"`
	Week      int    `json:"week"` // 1-based; 0 when outside the season window
	DaysFrom  int    `json:"days_from_reference"`
}

type Week struct {
	Index  int      `json:"index"`
	Start  string   `json:"start"`
	Phase  string   `json:"phase"`
	Load   float64  `json:"load"`
	Events []string `json:"events"`
}

type PhaseCount struct {
	Phase string `json:"phase"`
	Weeks int    `json:"weeks"`
}

type Conflict struct {
	Code string `json:"code"`
	A    string `json:"a"`
	B    string `json:"b"`
	Days int    `json:"days"`
}

type Stats struct {
	Events       int     `json:"events"`
	Peaks        int     `json:"peaks"`
	Breaks       int     `json:"breaks"`
	KeyDates     int     `json:"key_dates"`
	TotalLoad    float64 `json:"total_load"`
	AvgWeekLoad  float64 `json:"avg_week_load"`
	MaxWeekLoad  float64 `json:"max_week_load"`
	MaxWeek      int     `json:"max_week"`
	LongestGap   int     `json:"longest_gap_days"` // longest stretch without a break
	BalanceScore int     `json:"balance_score"`    // 0-100, spacing of peaks/breaks/load
}

type Report struct {
	Athlete         string       `json:"athlete"`
	Start           string       `json:"start"`
	End             string       `json:"end"`
	Reference       string       `json:"reference"`
	Weeks           int          `json:"weeks"`
	Input           Input        `json:"input"`
	Events          []EventOut   `json:"events"`
	WeekPlan        []Week       `json:"week_plan"`
	Phases          []PhaseCount `json:"phases"`
	Conflicts       []Conflict   `json:"conflicts"`
	NextKey         *EventOut    `json:"next_key,omitempty"`
	DaysToNextPeak  int          `json:"days_to_next_peak"` // -1 when none ahead
	Stats           Stats        `json:"stats"`
	Recommendations []string     `json:"recommendations"`
}

func parseDate(s string) (time.Time, error) {
	t, err := time.Parse(dateLayout, s)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q (want YYYY-MM-DD)", s)
	}
	return t, nil
}

func Validate(in Input) error {
	if in.Athlete == "" {
		return fmt.Errorf("athlete is required")
	}
	if _, err := parseDate(in.Start); err != nil {
		return err
	}
	if in.Reference != "" {
		if _, err := parseDate(in.Reference); err != nil {
			return err
		}
	}
	if in.Weeks < 4 || in.Weeks > 60 {
		return fmt.Errorf("weeks must be between 4 and 60, got %d", in.Weeks)
	}
	if len(in.Events) == 0 {
		return fmt.Errorf("at least one event is required")
	}
	seen := map[string]bool{}
	for _, e := range in.Events {
		if e.Name == "" {
			return fmt.Errorf("every event needs a name")
		}
		if seen[e.Name] {
			return fmt.Errorf("duplicate event name %q", e.Name)
		}
		seen[e.Name] = true
		if !eventTypes[e.Type] {
			return fmt.Errorf("event %q: type must be peak|break|key|competition|training, got %q", e.Name, e.Type)
		}
		if _, err := parseDate(e.Date); err != nil {
			return fmt.Errorf("event %q: %w", e.Name, err)
		}
		if e.Intensity < 1 || e.Intensity > 10 {
			return fmt.Errorf("event %q: intensity must be 1-10, got %d", e.Name, e.Intensity)
		}
	}
	return nil
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

// phaseFor decides the training phase of week w (0-based) from the calendar.
func phaseFor(w, weeks int, peakWeeks, breakWeeks map[int]bool) string {
	if breakWeeks[w] {
		return "break"
	}
	if peakWeeks[w] {
		return "peak"
	}
	if peakWeeks[w+1] {
		return "taper"
	}
	if peakWeeks[w-1] {
		return "recovery"
	}
	if breakWeeks[w-1] {
		return "base" // rebuild gently after a break
	}
	if w < weeks/4 {
		return "base"
	}
	if peakWeeks[w+2] || peakWeeks[w+3] {
		return "build"
	}
	return "build"
}

func Analyze(in Input) (Report, error) {
	if err := Validate(in); err != nil {
		return Report{}, err
	}
	start, _ := parseDate(in.Start)
	ref := start
	if in.Reference != "" {
		ref, _ = parseDate(in.Reference)
	}
	end := start.AddDate(0, 0, in.Weeks*7-1)

	type dated struct {
		e    Event
		date time.Time
	}
	evs := make([]dated, 0, len(in.Events))
	for _, e := range in.Events {
		d, _ := parseDate(e.Date)
		evs = append(evs, dated{e, d})
	}
	sort.Slice(evs, func(i, j int) bool {
		if !evs[i].date.Equal(evs[j].date) {
			return evs[i].date.Before(evs[j].date)
		}
		return evs[i].e.Name < evs[j].e.Name
	})

	peakWeeks, breakWeeks := map[int]bool{}, map[int]bool{}
	weekOf := func(d time.Time) int {
		days := int(d.Sub(start).Hours() / 24)
		if days < 0 || days >= in.Weeks*7 {
			return 0
		}
		return days/7 + 1
	}
	out := make([]EventOut, 0, len(evs))
	for _, de := range evs {
		w := weekOf(de.date)
		if w > 0 && de.e.Type == "peak" {
			peakWeeks[w-1] = true
		}
		if w > 0 && de.e.Type == "break" {
			breakWeeks[w-1] = true
		}
		out = append(out, EventOut{
			Name: de.e.Name, Date: de.e.Date, Type: de.e.Type,
			Intensity: de.e.Intensity, Week: w,
			DaysFrom: int(de.date.Sub(ref).Hours() / 24),
		})
	}

	plan := make([]Week, in.Weeks)
	phaseWeeks := map[string]int{}
	for w := 0; w < in.Weeks; w++ {
		phase := phaseFor(w, in.Weeks, peakWeeks, breakWeeks)
		phaseWeeks[phase]++
		plan[w] = Week{Index: w + 1, Start: start.AddDate(0, 0, w*7).Format(dateLayout),
			Phase: phase, Events: []string{}}
	}
	stats := Stats{Events: len(evs)}
	for _, de := range evs {
		switch de.e.Type {
		case "peak":
			stats.Peaks++
		case "break":
			stats.Breaks++
		case "key":
			stats.KeyDates++
		}
		if w := weekOf(de.date); w > 0 {
			load := float64(de.e.Intensity) * loadWeight[de.e.Type]
			plan[w-1].Load = round1(plan[w-1].Load + load)
			plan[w-1].Events = append(plan[w-1].Events, de.e.Name)
			stats.TotalLoad = round1(stats.TotalLoad + load)
		}
	}
	for _, wk := range plan {
		if wk.Load > stats.MaxWeekLoad {
			stats.MaxWeekLoad, stats.MaxWeek = wk.Load, wk.Index
		}
	}
	stats.AvgWeekLoad = round1(stats.TotalLoad / float64(in.Weeks))

	// Conflicts: same-day pile-ups, peaks too close, peak right after a break.
	conflicts := []Conflict{}
	for i := 0; i < len(evs); i++ {
		for j := i + 1; j < len(evs); j++ {
			days := int(evs[j].date.Sub(evs[i].date).Hours() / 24)
			a, b := evs[i].e, evs[j].e
			switch {
			case days == 0 && a.Type != "break" && b.Type != "break":
				conflicts = append(conflicts, Conflict{"same_day", a.Name, b.Name, 0})
			case a.Type == "peak" && b.Type == "peak" && days < 21:
				conflicts = append(conflicts, Conflict{"peaks_too_close", a.Name, b.Name, days})
			case a.Type == "break" && b.Type == "peak" && days < 14:
				conflicts = append(conflicts, Conflict{"peak_after_break", a.Name, b.Name, days})
			}
		}
	}
	// Longest stretch without a break (season edges count as boundaries).
	bounds := []time.Time{start}
	for _, de := range evs {
		if de.e.Type == "break" {
			bounds = append(bounds, de.date)
		}
	}
	bounds = append(bounds, end)
	for i := 1; i < len(bounds); i++ {
		gap := int(bounds[i].Sub(bounds[i-1]).Hours() / 24)
		if gap > stats.LongestGap {
			stats.LongestGap = gap
		}
	}

	var nextKey *EventOut
	daysToPeak := -1
	for i, e := range out {
		if e.DaysFrom >= 0 && (e.Type == "key" || e.Type == "peak" || e.Type == "competition") && nextKey == nil {
			nextKey = &out[i]
		}
		if e.DaysFrom >= 0 && e.Type == "peak" && daysToPeak < 0 {
			daysToPeak = e.DaysFrom
		}
	}

	score := 100 - 12*len(conflicts)
	if stats.LongestGap > 126 {
		score -= 15
	}
	if stats.Breaks == 0 {
		score -= 20
	}
	if stats.MaxWeekLoad > 40 {
		score -= 10
	}
	if score < 0 {
		score = 0
	}
	stats.BalanceScore = score

	recs := []string{}
	has := func(code string) bool {
		for _, c := range conflicts {
			if c.Code == code {
				return true
			}
		}
		return false
	}
	if stats.Breaks == 0 || stats.LongestGap > 126 {
		recs = append(recs, "add_break")
	}
	if has("peaks_too_close") {
		recs = append(recs, "space_peaks")
	}
	if has("peak_after_break") {
		recs = append(recs, "rebuild_after_break")
	}
	if has("same_day") {
		recs = append(recs, "split_same_day")
	}
	if stats.Peaks > 0 {
		recs = append(recs, "taper_before_peak", "recovery_after_peak")
	}
	if stats.KeyDates == 0 {
		recs = append(recs, "plan_key_dates")
	}
	if stats.MaxWeekLoad > 40 {
		recs = append(recs, "reduce_load")
	}
	if len(conflicts) == 0 && stats.Breaks > 0 {
		recs = append(recs, "balanced")
	}

	phases := []PhaseCount{}
	for _, p := range []string{"base", "build", "taper", "peak", "recovery", "break"} {
		if phaseWeeks[p] > 0 {
			phases = append(phases, PhaseCount{p, phaseWeeks[p]})
		}
	}
	return Report{
		Athlete: in.Athlete, Start: in.Start, End: end.Format(dateLayout),
		Reference: ref.Format(dateLayout), Weeks: in.Weeks, Input: in,
		Events: out, WeekPlan: plan, Phases: phases, Conflicts: conflicts,
		NextKey: nextKey, DaysToNextPeak: daysToPeak, Stats: stats,
		Recommendations: recs,
	}, nil
}

// DemoInput is the deterministic fictional season (reference 2026-12-18).
func DemoInput() Input {
	return Input{
		Athlete: "Marina (fictional)", Start: "2026-09-07", Weeks: 44,
		Reference: "2026-12-18",
		Events: []Event{
			{"Base camp", "2026-09-14", "training", 6},
			{"Regional meet", "2026-10-17", "competition", 7},
			{"Strength block review", "2026-11-07", "key", 5},
			{"Winter break", "2026-12-21", "break", 1},
			{"Indoor opener", "2027-01-16", "competition", 7},
			{"National trials", "2027-03-13", "peak", 10},
			{"Spring camp", "2027-04-05", "training", 8},
			{"Spring break", "2027-04-26", "break", 1},
			{"Continental cup", "2027-05-22", "peak", 10},
			{"Selection deadline", "2027-06-05", "key", 6},
			{"Summer break", "2027-06-28", "break", 1},
		},
	}
}
