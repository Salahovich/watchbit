package app

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Salahovich/watchbit/internal/lang"
	"github.com/Salahovich/watchbit/internal/probe"
	"github.com/Salahovich/watchbit/internal/timeline"
)

func kinds(list []Alert) string {
	text := ""
	for _, a := range list {
		text += a.ID + " "
	}
	return text
}

func TestOnlyRealProblemsWithDisksAreTold(t *testing.T) {
	now := time.Date(2026, 3, 4, 0, 0, 0, 0, time.Local)
	got := kinds(diskAlerts([]probe.Health{
		{Name: "good", Tells: true, Worn: 89}, {Name: "silent"}, {Name: "old", Tells: true, Worn: 90}, {Name: "bad", Tells: true, Worn: 95, Failing: true},
	}, now))
	if want := "worn.old failing.bad.2026-03-04 "; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestADriveIsNearlyFull(t *testing.T) {
	const giga = 1 << 30
	got := kinds(roomAlerts([]probe.Volume{
		{Letter: "C:", Free: 9 * giga, Size: 500 * giga, System: true},
		// A big one with the same part left, a small one, and one that is small altogether.
		{Letter: "D:", Free: 90 * giga, Size: 4000 * giga}, {Letter: "E:", Free: 9 * giga, Size: 100 * giga}, {Letter: "R:", Free: 0.1 * giga, Size: giga},
	}))
	if want := "room.C: "; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestHeat(t *testing.T) {
	now := time.Date(2026, 3, 4, 0, 0, 0, 0, time.Local)
	if got := heatAlerts(95, 85, 70, now); len(got) != 0 {
		t.Errorf("normal heat is told: %v", got)
	}
	if got := kinds(heatAlerts(99, 0, 80, now)); got != "heat.cpu.2026-03-04 heat.disk.2026-03-04 " {
		t.Errorf("got %s", got)
	}
}

// Each word of an alert can be in a notification, so none may stay English.
func TestAlertsSpeakArabic(t *testing.T) {
	now := time.Date(2027, 1, 20, 12, 0, 0, 0, time.Local)
	day := func(after int) int64 { return now.AddDate(0, 0, after).UnixMilli() }
	list := heatAlerts(99, 99, 99, now)
	list = append(list, diskAlerts([]probe.Health{{Name: "Disk A", Letters: "C:", Failing: true}, {Name: "Disk B", Tells: true, Worn: 95}}, now)...)
	list = append(list, roomAlerts([]probe.Volume{{Letter: "C:", Size: 900 << 30, Free: 1 << 30, System: true}, {Letter: "D:", Size: 900 << 30, Free: 1 << 30}})...)
	list = append(list, leakAlert(timeline.Leak{Name: "Node.js", Before: 1 << 30, Now: 3 << 30}))
	for _, used := range []float64{85, 120} {
		list = append(list, planAlerts(Plan{From: day(-20), To: day(9), Limit: 100, Used: used}, now)...)
		list = append(list, planAlerts(Plan{From: day(-20), To: day(9), Limit: 100, Used: used, Empty: day(4)}, now)...)
	}
	english := regexp.MustCompile(`[a-z]{4,}`)
	for _, a := range list {
		for _, text := range []string{a.Title, a.Detail} {
			if said := lang.Say("ar", text); english.MatchString(strings.ReplaceAll(said, "Windows", "")) {
				t.Errorf("%q became %q", text, said)
			}
		}
	}
	if len(list) != 12 {
		t.Errorf("%d alerts", len(list))
	}
}
