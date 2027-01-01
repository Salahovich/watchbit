package app

import (
	"errors"
	"log"
	"math"
	"net/netip"
	"time"

	"github.com/Salahovich/watchbit/internal/apps"
	"github.com/Salahovich/watchbit/internal/frames"
	"github.com/Salahovich/watchbit/internal/probe"
	"github.com/Salahovich/watchbit/internal/usage"
	"github.com/Salahovich/watchbit/internal/watch"
)

// noGame is true for what may keep a graphics card busy, but is not played.
func noGame(id string) bool { return apps.IsWindows(id) || apps.IsBrowser(id) }

// play counts the pictures of a game, as long as there is one.
func (s *Service) play() {
	// quiet is how long a game may do nothing before the counter stops.
	const often, quiet = 5 * time.Second, 30 * time.Second
	free := frames.Allowed(s.session)
	s.change(func(now *Sensors) { now.Frames = free })
	clock := time.NewTicker(often)
	defer clock.Stop()
	var counter *frames.Counter
	var last time.Time
	defer func() {
		if counter != nil {
			counter.Stop()
		}
	}()
	for {
		select {
		case <-s.life.Done():
			return
		case <-clock.C:
		}
		id, _ := s.watcher.Playing(noGame)
		now := time.Now()
		if id != "" {
			last = now
		}
		s.watcher.Tell(func(o *watch.Outside) {
			if o.Game != id {
				o.Game, o.FPS = id, 0
			}
		})
		switch {
		case !free:
		case counter == nil && id != "":
			var err error
			if counter, err = frames.Start(s.session); err != nil {
				log.Println("cannot count the pictures of a game:", err)
				free = false
			}
		case counter != nil && now.Sub(last) > quiet:
			counter.Stop()
			counter = nil
		case counter != nil:
			s.shown(counter.Take())
		}
	}
}

// shown finds the game among those who show pictures.
func (s *Service) shown(rates map[uint32]float64) {
	id, processes := s.watcher.Playing(noGame)
	most := 0.0
	for process := range processes {
		// A launcher may belong to it, and has pictures of its own.
		most = max(most, rates[process])
	}
	s.watcher.Tell(func(o *watch.Outside) {
		if o.Game = id; id == "" {
			o.FPS = 0
			return
		}
		o.FPS = math.Round(most)
	})
}

// target is a computer that answers everywhere in the world, from a place nearby.
var target = netip.AddrFrom4([4]byte{1, 1, 1, 1})

// ping measures the delay, as long as the window can be seen and the person wants it.
func (s *Service) ping() {
	const often, patience = 5 * time.Second, time.Second
	clock := time.NewTimer(often)
	defer clock.Stop()
	clock.Stop()
	internet, router := usage.Delay{}, usage.Delay{}
	for {
		select {
		case <-s.life.Done():
			return
		case open := <-s.seen[1]:
			if !open {
				clock.Stop()
				continue
			}
		case <-clock.C:
		}
		if !s.settings().Ping {
			internet, router = usage.Delay{}, usage.Delay{}
		} else {
			if next := probe.Router(target); next.IsValid() {
				router.Add(probe.Echo(next, patience))
			} else {
				router = usage.Delay{}
			}
			internet.Add(probe.Echo(target, patience))
		}
		s.watcher.Tell(func(o *watch.Outside) { o.Ping, o.Router = internet.Usual(), router.Usual() })
		clock.Reset(often)
	}
}

// Sensors says where the numbers come from that Windows does not give to everybody.
type Sensors struct {
	// Heat is on, off, driver when it needs one first, or none when Watchbit cannot read it.
	Heat string `json:"heat"`
	// Frames is true when somebody can count the pictures of a game.
	Frames bool `json:"frames"`
	// Problem is why there is no heat, although it is on.
	Problem string `json:"problem"`
	// running is true while the other Watchbit works.
	running bool
}

var errRuns = errors.New("There is nothing that needs a permission.")
