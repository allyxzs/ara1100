package main

import (
	"math"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDurationCrossesMidnight(t *testing.T) {
	d, err := DurationHours("23:15", "07:00")
	if err != nil || math.Abs(d-7.75) > 0.001 {
		t.Fatalf("got %v %v", d, err)
	}
	d, _ = DurationHours("00:40", "07:30")
	if math.Abs(d-6.8333) > 0.001 {
		t.Fatalf("after-midnight bedtime: %v", d)
	}
	if _, err := DurationHours("25:00", "07:00"); err == nil {
		t.Fatal("invalid time must error")
	}
}

func TestDemoSummary(t *testing.T) {
	s, err := Analyze(DemoEntries(), 8)
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 7 || s.AvgDurationH < 7 || s.AvgDurationH > 7.6 {
		t.Fatalf("unexpected summary %+v", s)
	}
	if s.Consistency <= 0 || s.Consistency > 100 {
		t.Fatalf("consistency out of range %v", s.Consistency)
	}
	if s.SleepDebtH <= 0 {
		t.Fatalf("demo week should have some debt vs 8h: %v", s.SleepDebtH)
	}
	joined := strings.Join(s.Tips, ",")
	if !strings.Contains(joined, "tip_caffeine") {
		t.Fatalf("expected caffeine tip, got %v", s.Tips)
	}
}

func TestValidationAndGoodRoutine(t *testing.T) {
	if _, err := Analyze(nil, 8); err == nil {
		t.Fatal("empty must error")
	}
	bad := []Entry{{Date: "2026-12-17", Bedtime: "23:00", Wake: "07:00", Quality: 9}}
	if _, err := Analyze(bad, 8); err == nil {
		t.Fatal("quality >5 must error")
	}
	good := []Entry{
		{Date: "2026-12-15", Bedtime: "23:00", Wake: "07:00", Quality: 5, CaffeineH: -1},
		{Date: "2026-12-16", Bedtime: "23:05", Wake: "07:05", Quality: 5, CaffeineH: -1},
	}
	s, err := Analyze(good, 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Tips) != 1 || s.Tips[0] != "tip_good" || s.Consistency < 95 {
		t.Fatalf("good routine: %+v", s)
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG(DemoEntries()) != ChartSVG(DemoEntries()) {
		t.Fatal("chart not deterministic")
	}
	if !strings.Contains(ChartSVG(DemoEntries()), "#818cf8") {
		t.Fatal("indigo accent missing")
	}
}

func dictKeys(t *testing.T, lang string) []string {
	t.Helper()
	start := strings.Index(pageHTML, "\n"+lang+":{")
	if start < 0 {
		t.Fatalf("dict %s not found", lang)
	}
	seg := pageHTML[start:]
	end := strings.Index(seg, "},\n")
	if e2 := strings.Index(seg, "}};"); end < 0 || (e2 >= 0 && e2 < end) {
		end = e2
	}
	re := regexp.MustCompile(`(?:^|,)([a-z_]+):"`)
	var keys []string
	for _, m := range re.FindAllStringSubmatch(seg[:end], -1) {
		keys = append(keys, m[1])
	}
	return keys
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	en, pt, es := dictKeys(t, "en"), dictKeys(t, "pt"), dictKeys(t, "es")
	if len(en) < 25 || strings.Join(en, ",") != strings.Join(pt, ",") || strings.Join(en, ",") != strings.Join(es, ",") {
		t.Fatalf("i18n keys differ: en=%v pt=%v es=%v", en, pt, es)
	}
	if !strings.Contains(pageHTML, "localStorage") || !strings.Contains(pageHTML, "ara1100-lang") {
		t.Fatal("language selector/preference missing")
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		text := string(raw)
		if !strings.Contains(text, "README.pt-BR.md") || !strings.Contains(text, "README.es.md") || !strings.Contains(text, "assets/demo.gif") {
			t.Fatalf("%s missing links/demo", f)
		}
	}
}
