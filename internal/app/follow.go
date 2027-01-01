package app

import (
	"time"

	"github.com/Salahovich/watchbit/internal/usage"
	"github.com/Salahovich/watchbit/internal/watch"
)

// follow asks Windows what each app sends and receives, as long as the window can be seen.
func (s *Service) follow() {
	// often is the time between two questions. An answer that takes long also costs more, so
	// Windows then gets a longer pause.
	const often, pause = 2500 * time.Millisecond, 12
	clock := time.NewTimer(time.Hour)
	defer clock.Stop()
	clock.Stop()
	open, meter := false, usage.Meter{}
	for {
		select {
		case <-s.life.Done():
			return
		case seen := <-s.seen[0]:
			if seen == open {
				continue
			}
			if open = seen; !open {
				clock.Stop()
				meter = usage.Meter{}
				s.watcher.Flows(nil, 0)
				continue
			}
		case <-clock.C:
		}
		began := time.Now()
		list, passed, err := meter.Read()
		flows := map[string]watch.Flow{}
		if err == nil && passed > 0 {
			for _, one := range list {
				if one.Down+one.Up == 0 {
					continue
				}
				id := s.appOf(one.Name)
				sum := flows[id]
				flows[id] = watch.Flow{Down: sum.Down + float64(one.Down)/passed.Seconds(), Up: sum.Up + float64(one.Up)/passed.Seconds()}
			}
		}
		s.watcher.Flows(flows, passed)
		clock.Reset(max(often, pause*time.Since(began)))
	}
}
