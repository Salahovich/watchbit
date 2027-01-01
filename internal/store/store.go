// Package store keeps the settings as a small file.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Settings are what the person has chosen.
type Settings struct {
	// Language is system, en or ar.
	Language string `json:"language"`
	Theme    string `json:"theme"`
	Palette  string `json:"palette"`
	// Percent shows parts of the whole instead of sizes and rates.
	Percent bool `json:"percent"`
	// KeepDays is how long the timeline goes back.
	KeepDays int `json:"keepDays"`
	// StayOpen keeps Watchbit beside the clock when its window is closed.
	StayOpen bool `json:"stayOpen"`
	Notify   bool `json:"notify"`
	// AutoUpdate looks for newer versions twice a day and installs them on quit.
	AutoUpdate bool `json:"autoUpdate"`
	// Ping measures the delay of the internet while the window is open.
	Ping bool `json:"ping"`
	// PlanGB is what may be used in a month, and 0 without a limit. RenewalDay is when it starts again.
	PlanGB     float64 `json:"planGB"`
	RenewalDay int     `json:"renewalDay"`
	// Calm are the apps in efficiency mode.
	Calm []string `json:"calm"`
	// Added are the entries that Watchbit has made to start apps with Windows.
	Added []string `json:"added"`
	// Told are the alerts that were shown already.
	Told []string `json:"told"`
}

// Standard are the settings of the first start.
func Standard() Settings {
	return Settings{Language: "system", Theme: "system", Palette: "watchbit", KeepDays: 30, StayOpen: true, Notify: true, AutoUpdate: true, Ping: true, RenewalDay: 1}
}

// Store is a folder.
type Store struct {
	path string
	mu   sync.Mutex
}

// Open makes the folder when it is not there.
func Open(folder string) (*Store, error) {
	return &Store{path: filepath.Join(folder, "settings.json")}, os.MkdirAll(folder, 0o700)
}

// Settings that are missing in the file, or make no sense, have their usual value.
func (s *Store) Settings() Settings {
	settings := Standard()
	if text, err := os.ReadFile(s.path); err == nil && json.Unmarshal(text, &settings) != nil {
		settings = Standard()
	}
	return Sound(settings)
}

// Sound puts numbers back to where they make sense.
func Sound(settings Settings) Settings {
	if settings.Language != "en" && settings.Language != "ar" {
		settings.Language = "system"
	}
	settings.KeepDays = min(365, max(1, settings.KeepDays))
	settings.RenewalDay = min(31, max(1, settings.RenewalDay))
	settings.PlanGB = max(0, settings.PlanGB)
	if settings.Calm == nil {
		settings.Calm = []string{}
	}
	if settings.Added == nil {
		settings.Added = []string{}
	}
	if settings.Told == nil {
		settings.Told = []string{}
	}
	return settings
}

// Save replaces them all, and never leaves half a file behind.
func (s *Store) Save(settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	text, err := json.MarshalIndent(Sound(settings), "", "  ")
	if err != nil {
		return err
	}
	draft := s.path + ".new"
	if err := os.WriteFile(draft, text, 0o600); err != nil {
		return err
	}
	return os.Rename(draft, s.path)
}
