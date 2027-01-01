package app

import (
	"errors"
	"log"
	"os/exec"
	"syscall"
	"time"

	"github.com/Salahovich/watchbit/internal/chip"
	"github.com/Salahovich/watchbit/internal/probe"
	"github.com/Salahovich/watchbit/internal/sensors"
	"github.com/Salahovich/watchbit/internal/timeline"
)

// Advanced is what the page with this name shows, besides what is live.
type Advanced struct {
	Memory  probe.Sticks   `json:"memory"`
	Screens []probe.Screen `json:"screens"`
	Driver  probe.Driver   `json:"driver"`
	// Started is when Windows has started, in milliseconds.
	Started int64          `json:"started"`
	Battery probe.Battery  `json:"battery"`
	Disks   []probe.Health `json:"disks"`
	Volumes []probe.Volume `json:"volumes"`
	Sensors Sensors        `json:"sensors"`
}

// Advanced asks for all of it.
func (s *Service) Advanced() Advanced {
	s.change(func(now *Sensors) {
		// The driver may have been installed in the meantime.
		if !now.running {
			now.Heat = atFirst().Heat
		}
	})
	s.mu.Lock()
	now := s.sensors
	s.mu.Unlock()
	return Advanced{
		Memory: probe.Memories(), Screens: probe.Screens(), Driver: probe.DriverOf(s.machine.Graphics),
		Started: probe.Started(time.Now()), Battery: probe.PowerNow(), Disks: probe.Healths(), Volumes: probe.Volumes(), Sensors: now,
	}
}

// Games are the last ones that were played while Watchbit ran.
func (s *Service) Games() ([]timeline.Game, error) {
	const days = 30
	now := time.Now()
	list, err := s.times.Games(now.AddDate(0, 0, -days).Unix(), now.Unix()+1, noGame)
	for _, game := range list {
		// Most of them do not run now, but their icon is still there.
		s.watcher.Remember(game.ID, game.ID)
	}
	return list, err
}

func atFirst() Sensors {
	switch {
	case !chip.Supported():
		return Sensors{Heat: "none"}
	case !chip.Installed():
		return Sensors{Heat: "driver"}
	}
	return Sensors{Heat: "off"}
}

func (s *Service) change(do func(*Sensors)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	do(&s.sensors)
}

// StartSensors lets Windows ask the person, and then reads what only an administrator can, until
// Watchbit ends. It returns when the person has answered.
func (s *Service) StartSensors() error {
	s.mu.Lock()
	now := s.sensors
	if now.running || now.Heat != "off" && now.Frames {
		s.mu.Unlock()
		return errRuns
	}
	s.sensors.running = true
	s.mu.Unlock()

	want := sensors.Want{Heat: now.Heat == "off", Frames: !now.Frames}
	answer := make(chan error, 1)
	// Nobody waits for it at the end, because the other one only ends when this one is gone.
	go func() {
		err := sensors.Listen(want, func() {
			s.change(func(now *Sensors) {
				now.Frames = now.Frames || want.Frames
				if want.Heat {
					now.Heat = "on"
				}
			})
			answer <- nil
		}, s.sensed)
		s.change(func(after *Sensors) { *after = Sensors{Heat: atFirst().Heat, Frames: now.Frames} })
		s.watcher.Warm(0)
		answer <- err
	}()
	return <-answer
}

func (s *Service) sensed(r sensors.Reading) bool {
	s.watcher.Warm(r.Heat)
	s.change(func(now *Sensors) { now.Problem = r.Problem })
	if r.Counts {
		s.shown(r.Rates)
	}
	return s.life.Err() == nil
}

// places are what Watchbit can open outside of itself.
var places = map[string]string{
	"display": "ms-settings:display",
	"storage": "ms-settings:storagesense",
	"updates": "ms-settings:windowsupdate",
	"driver":  "https://pawnio.eu/",
}

// Open opens a page of the settings of Windows, or the website of the driver.
func (s *Service) Open(place string) error {
	address, ok := places[place]
	if !ok {
		return errors.New("There is no such place.")
	}
	command := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", address)
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	err := command.Start()
	if err != nil {
		log.Println("cannot open", place, err)
	}
	return err
}
