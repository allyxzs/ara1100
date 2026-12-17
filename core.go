package main

import (
	"fmt"
	"math"
	"sort"
)

// Entry is one night in the sleep log. Times are "HH:MM" local clock times;
// bedtime may be before midnight and wake time after it.
type Entry struct {
	Date       string  `json:"date"`
	Bedtime    string  `json:"bedtime"`
	Wake       string  `json:"wake"`
	Quality    float64 `json:"quality"`    // 1 (poor) .. 5 (great), self-rated
	Awakenings int     `json:"awakenings"` // times woken during the night
	ScreenMin  int     `json:"screen_min"` // screen minutes in the last hour before bed
	CaffeineH  float64 `json:"caffeine_h"` // hours between last caffeine and bedtime; -1 = none
}

type Night struct {
	Date       string  `json:"date"`
	Bedtime    string  `json:"bedtime"`
	Wake       string  `json:"wake"`
	DurationH  float64 `json:"duration_h"`
	Quality    float64 `json:"quality"`
	Awakenings int     `json:"awakenings"`
	Score      float64 `json:"score"` // 0..100, illustrative
	bedMinutes int
}

type Summary struct {
	Nights       []Night  `json:"nights"`
	Count        int      `json:"count"`
	TargetH      float64  `json:"target_h"`
	AvgDurationH float64  `json:"avg_duration_h"`
	AvgQuality   float64  `json:"avg_quality"`
	Consistency  float64  `json:"consistency"` // 0..100, bedtime regularity
	MeanBedtime  string   `json:"mean_bedtime"`
	MeanWake     string   `json:"mean_wake"`
	SleepDebtH   float64  `json:"sleep_debt_h"` // vs target, summed over nights
	MeanScore    float64  `json:"mean_score"`
	Tips         []string `json:"tips"` // tip codes, translated by the UI
}

func parseClock(s string) (int, error) {
	var h, m int
	if _, err := fmt.Sscanf(s, "%d:%d", &h, &m); err != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, fmt.Errorf("invalid time %q (want HH:MM)", s)
	}
	return h*60 + m, nil
}

func clock(minutes int) string {
	minutes = ((minutes % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60)
}

// DurationHours handles crossing midnight.
func DurationHours(bed, wake string) (float64, error) {
	b, err := parseClock(bed)
	if err != nil {
		return 0, err
	}
	w, err := parseClock(wake)
	if err != nil {
		return 0, err
	}
	d := w - b
	if d <= 0 {
		d += 1440
	}
	return float64(d) / 60, nil
}

func Analyze(entries []Entry, targetH float64) (Summary, error) {
	if len(entries) == 0 {
		return Summary{}, fmt.Errorf("no nights provided")
	}
	if targetH <= 0 {
		targetH = 8
	}
	s := Summary{TargetH: targetH}
	var sumDur, sumQ, sumScore, debt float64
	var bedNorm []float64 // bedtime minutes shifted so evening times cluster
	var wakeSum float64
	screenLate, caffeineLate, manyAwake := 0, 0, 0
	for _, e := range entries {
		dur, err := DurationHours(e.Bedtime, e.Wake)
		if err != nil {
			return Summary{}, err
		}
		if e.Quality < 1 || e.Quality > 5 {
			return Summary{}, fmt.Errorf("quality must be 1..5 (night %s)", e.Date)
		}
		bed, _ := parseClock(e.Bedtime)
		wake, _ := parseClock(e.Wake)
		// duration closeness to target (60 pts) + quality (30) - awakenings (up to 10)
		score := 60*math.Max(0, 1-math.Abs(dur-targetH)/4) + 30*(e.Quality-1)/4
		score -= math.Min(10, float64(e.Awakenings)*2.5)
		if score < 0 {
			score = 0
		}
		s.Nights = append(s.Nights, Night{
			Date: e.Date, Bedtime: e.Bedtime, Wake: e.Wake,
			DurationH: round2(dur), Quality: e.Quality, Awakenings: e.Awakenings,
			Score: round1(score), bedMinutes: bed,
		})
		sumDur += dur
		sumQ += e.Quality
		sumScore += score
		if dur < targetH {
			debt += targetH - dur
		}
		norm := float64(bed)
		if norm < 720 { // after-midnight bedtimes belong to the same evening cluster
			norm += 1440
		}
		bedNorm = append(bedNorm, norm)
		wakeSum += float64(wake)
		if e.ScreenMin >= 45 {
			screenLate++
		}
		if e.CaffeineH >= 0 && e.CaffeineH < 6 {
			caffeineLate++
		}
		if e.Awakenings >= 3 {
			manyAwake++
		}
	}
	n := float64(len(entries))
	s.Count = len(entries)
	s.AvgDurationH = round2(sumDur / n)
	s.AvgQuality = round2(sumQ / n)
	s.MeanScore = round1(sumScore / n)
	s.SleepDebtH = round2(debt)
	meanBed := mean(bedNorm)
	s.MeanBedtime = clock(int(math.Round(meanBed)))
	s.MeanWake = clock(int(math.Round(wakeSum / n)))
	// consistency: 100 at zero bedtime spread, 0 at >= 2h stddev
	s.Consistency = round1(math.Max(0, 100-stddev(bedNorm, meanBed)/1.2))

	if s.AvgDurationH < targetH-0.5 {
		s.Tips = append(s.Tips, "tip_short")
	}
	if s.Consistency < 70 {
		s.Tips = append(s.Tips, "tip_irregular")
	}
	if screenLate*2 >= s.Count {
		s.Tips = append(s.Tips, "tip_screen")
	}
	if caffeineLate > 0 {
		s.Tips = append(s.Tips, "tip_caffeine")
	}
	if manyAwake > 0 {
		s.Tips = append(s.Tips, "tip_awakenings")
	}
	if s.AvgQuality < 3 {
		s.Tips = append(s.Tips, "tip_quality")
	}
	if len(s.Tips) == 0 {
		s.Tips = append(s.Tips, "tip_good")
	}
	sort.Slice(s.Nights, func(i, j int) bool { return s.Nights[i].Date < s.Nights[j].Date })
	return s, nil
}

func mean(xs []float64) float64 {
	t := 0.0
	for _, x := range xs {
		t += x
	}
	return t / float64(len(xs))
}

func stddev(xs []float64, m float64) float64 {
	t := 0.0
	for _, x := range xs {
		t += (x - m) * (x - m)
	}
	return math.Sqrt(t / float64(len(xs)))
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }
func round2(x float64) float64 { return math.Round(x*100) / 100 }

// DemoEntries is the deterministic offline demo week (reference 2026-12-17).
func DemoEntries() []Entry {
	return []Entry{
		{Date: "2026-12-10", Bedtime: "23:20", Wake: "06:50", Quality: 4, Awakenings: 1, ScreenMin: 20, CaffeineH: 9},
		{Date: "2026-12-11", Bedtime: "23:45", Wake: "06:40", Quality: 3, Awakenings: 2, ScreenMin: 55, CaffeineH: 7},
		{Date: "2026-12-12", Bedtime: "00:40", Wake: "07:30", Quality: 3, Awakenings: 2, ScreenMin: 70, CaffeineH: 5},
		{Date: "2026-12-13", Bedtime: "23:10", Wake: "06:55", Quality: 4, Awakenings: 0, ScreenMin: 15, CaffeineH: -1},
		{Date: "2026-12-14", Bedtime: "23:05", Wake: "07:05", Quality: 5, Awakenings: 0, ScreenMin: 10, CaffeineH: 10},
		{Date: "2026-12-15", Bedtime: "23:55", Wake: "06:45", Quality: 3, Awakenings: 3, ScreenMin: 60, CaffeineH: 4},
		{Date: "2026-12-16", Bedtime: "23:15", Wake: "07:00", Quality: 4, Awakenings: 1, ScreenMin: 25, CaffeineH: 8},
	}
}
