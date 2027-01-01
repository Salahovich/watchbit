package app

import (
	"fmt"
	"log"
	"time"

	"github.com/Salahovich/watchbit/internal/probe"
)

const (
	// A drive with less room than both of these soon makes trouble.
	littleRoom = 10 << 30
	littlePart = 0.05
	// worn is when a disk has used up nearly all of the life that its maker promises.
	worn = 90
	// These are above what is normal, also under full load.
	hotCPU, hotGPU, hotDisk = 98, 92, 75
)

// hardware only warns of what a person should do something about.
func (s *Service) hardware(now time.Time) []Alert {
	list := append(diskAlerts(probe.Healths(), now), roomAlerts(probe.Volumes())...)
	cpu, gpu, disk, err := s.times.Heats(now.Add(-rounds).Unix(), now.Unix())
	if err != nil {
		log.Println("cannot read the timeline:", err)
		return list
	}
	return append(list, heatAlerts(cpu, gpu, disk, now)...)
}

func diskAlerts(disks []probe.Health, now time.Time) []Alert {
	var list []Alert
	for _, d := range disks {
		switch {
		case d.Failing:
			list = append(list, Alert{
				ID: "failing." + d.Name + "." + now.Format("2006-01-02"), Kind: "disk", Title: d.Name + " is failing",
				Detail: "The disk itself says so. Copy what you need from " + d.Letters + " to another one now.",
			})
		case d.Tells && d.Worn >= worn:
			list = append(list, Alert{
				ID: "worn." + d.Name, Kind: "disk", Title: fmt.Sprintf("%s has used %.0f%% of its life", d.Name, d.Worn),
				Detail: "It still works, but have a backup, and think about a new one.",
			})
		}
	}
	return list
}

func roomAlerts(volumes []probe.Volume) []Alert {
	var list []Alert
	for _, v := range volumes {
		// A small one, such as for recovery, is always nearly full.
		if v.Size < 4*littleRoom || v.Free >= littleRoom || v.Free/v.Size >= littlePart {
			continue
		}
		detail := "Free some space on it."
		if v.System {
			detail = "Windows needs room for updates and memory. Free some space."
		}
		list = append(list, Alert{ID: "room." + v.Letter, Kind: "room", Title: v.Letter + " is nearly full", Detail: fmt.Sprintf("Only %.1f GB are left. %s", v.Free/(1<<30), detail)})
	}
	return list
}

func heatAlerts(cpu, gpu, disk float64, now time.Time) []Alert {
	var list []Alert
	for _, one := range []struct {
		name, what  string
		heat, limit float64
	}{
		{"cpu", "processor", cpu, hotCPU}, {"gpu", "graphics card", gpu, hotGPU}, {"disk", "disk", disk, hotDisk},
	} {
		if one.heat >= one.limit {
			list = append(list, Alert{
				ID: "heat." + one.name + "." + now.Format("2006-01-02"), Kind: "heat", Title: "The " + one.what + " is very hot",
				Detail: fmt.Sprintf("It was at %.0f °C for five minutes, and becomes slower to protect itself. Dust and blocked air are the usual reasons.", one.heat),
			})
		}
	}
	return list
}
