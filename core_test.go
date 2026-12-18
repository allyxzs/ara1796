package main

import "testing"

func TestDemoSeason(t *testing.T) {
	r, err := Analyze(DemoInput())
	if err != nil {
		t.Fatal(err)
	}
	if r.Weeks != 44 || r.End != "2027-07-11" || len(r.WeekPlan) != 44 {
		t.Fatalf("window: weeks=%d end=%s plan=%d", r.Weeks, r.End, len(r.WeekPlan))
	}
	if r.Stats.Peaks != 2 || r.Stats.Breaks != 3 || r.Stats.KeyDates != 2 || r.Stats.Events != 11 {
		t.Fatalf("stats: %+v", r.Stats)
	}
	if len(r.Conflicts) != 0 {
		t.Fatalf("demo conflicts: %+v", r.Conflicts)
	}
	if r.NextKey == nil || r.NextKey.Name != "Winter break" && r.NextKey.Name != "Indoor opener" {
		t.Fatalf("next key: %+v", r.NextKey)
	}
	if r.DaysToNextPeak <= 0 {
		t.Fatalf("days to peak: %d", r.DaysToNextPeak)
	}
	total := 0
	for _, p := range r.Phases {
		total += p.Weeks
	}
	if total != 44 {
		t.Fatalf("phase weeks sum %d", total)
	}
	peakWeeks := 0
	for _, wk := range r.WeekPlan {
		if wk.Phase == "peak" {
			peakWeeks++
			if wk.Load < 20 {
				t.Fatalf("peak week %d load %.1f", wk.Index, wk.Load)
			}
		}
	}
	if peakWeeks != 2 {
		t.Fatalf("peak weeks %d", peakWeeks)
	}
}

func TestConflicts(t *testing.T) {
	in := Input{Athlete: "X", Start: "2026-09-07", Weeks: 20, Reference: "2026-09-07",
		Events: []Event{
			{"Peak A", "2026-11-07", "peak", 10},
			{"Peak B", "2026-11-14", "peak", 10},
			{"Same day cup", "2026-11-07", "competition", 8},
			{"Break", "2026-12-01", "break", 1},
			{"Peak C", "2026-12-05", "peak", 9},
		}}
	r, err := Analyze(in)
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]bool{}
	for _, c := range r.Conflicts {
		codes[c.Code] = true
	}
	for _, want := range []string{"same_day", "peaks_too_close", "peak_after_break"} {
		if !codes[want] {
			t.Errorf("missing conflict %s in %+v", want, r.Conflicts)
		}
	}
	if r.Stats.BalanceScore >= 70 {
		t.Errorf("balance should drop, got %d", r.Stats.BalanceScore)
	}
}

func TestNoBreakRecommendation(t *testing.T) {
	in := Input{Athlete: "X", Start: "2026-09-07", Weeks: 40, Reference: "2026-09-07",
		Events: []Event{{"Only peak", "2027-03-01", "peak", 10}}}
	r, err := Analyze(in)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, rec := range r.Recommendations {
		if rec == "add_break" {
			found = true
		}
	}
	if !found {
		t.Fatalf("recommendations %v", r.Recommendations)
	}
}

func TestValidation(t *testing.T) {
	bad := []Input{
		{Athlete: "", Start: "2026-09-07", Weeks: 20, Events: []Event{{"A", "2026-10-01", "peak", 5}}},
		{Athlete: "X", Start: "07/09/2026", Weeks: 20, Events: []Event{{"A", "2026-10-01", "peak", 5}}},
		{Athlete: "X", Start: "2026-09-07", Weeks: 3, Events: []Event{{"A", "2026-10-01", "peak", 5}}},
		{Athlete: "X", Start: "2026-09-07", Weeks: 20, Events: nil},
		{Athlete: "X", Start: "2026-09-07", Weeks: 20, Events: []Event{{"A", "2026-10-01", "party", 5}}},
		{Athlete: "X", Start: "2026-09-07", Weeks: 20, Events: []Event{{"A", "2026-10-01", "peak", 11}}},
		{Athlete: "X", Start: "2026-09-07", Weeks: 20, Events: []Event{
			{"A", "2026-10-01", "peak", 5}, {"A", "2026-11-01", "key", 5}}},
	}
	for i, in := range bad {
		if _, err := Analyze(in); err == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestPhaseSequenceAroundPeak(t *testing.T) {
	in := Input{Athlete: "X", Start: "2026-09-07", Weeks: 16, Reference: "2026-09-07",
		Events: []Event{
			{"Break", "2026-09-14", "break", 1},
			{"Peak", "2026-11-16", "peak", 10}, // week 11
		}}
	r, err := Analyze(in)
	if err != nil {
		t.Fatal(err)
	}
	if r.WeekPlan[1].Phase != "break" || r.WeekPlan[9].Phase != "taper" ||
		r.WeekPlan[10].Phase != "peak" || r.WeekPlan[11].Phase != "recovery" {
		t.Fatalf("phases: %s %s %s %s", r.WeekPlan[1].Phase, r.WeekPlan[9].Phase,
			r.WeekPlan[10].Phase, r.WeekPlan[11].Phase)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	r, _ := Analyze(DemoInput())
	a, b := GraficoSVG(r), GraficoSVG(r)
	if a != b {
		t.Fatal("grafico not deterministic")
	}
	for _, needle := range []string{"#fb923c", "Season Calendar Planner", "</svg>"} {
		found := false
		for i := 0; i+len(needle) <= len(a); i++ {
			if a[i:i+len(needle)] == needle {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("grafico missing %q", needle)
		}
	}
}
