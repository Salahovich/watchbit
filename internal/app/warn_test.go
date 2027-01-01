package app

import (
	"testing"
	"time"

	"github.com/Salahovich/watchbit/internal/probe"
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
