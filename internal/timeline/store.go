package timeline

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	layout = "2006-01-02"
	ending = ".days"
)

// Store is a folder with one file for each day.
type Store struct {
	folder string
	mu     sync.Mutex
	day    string
	file   *os.File
	names  names
}

// Open makes the folder when it is not there.
func Open(folder string) (*Store, error) {
	return &Store{folder: folder}, os.MkdirAll(folder, 0o700)
}

// Close ends the file of today.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.shut()
}

func (s *Store) shut() error {
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file, s.day, s.names = nil, "", names{}
	return err
}

func (s *Store) path(day string) string { return filepath.Join(s.folder, day+ending) }

// Add writes a slot down.
func (s *Store) Add(slot Slot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if day := time.Unix(slot.At, 0).Format(layout); day != s.day {
		if err := s.begin(day); err != nil {
			return err
		}
	}
	if _, err := s.file.Write(encode(slot, &s.names)); err != nil {
		// Part of it may be there. Opening the file again takes that away.
		_ = s.shut()
		return err
	}
	return nil
}

// begin goes on with a file, after the last record in it that is whole.
func (s *Store) begin(day string) error {
	if err := s.shut(); err != nil {
		return err
	}
	content, err := os.ReadFile(s.path(day))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var known names
	good, _ := decode(content, &known, nil)
	file, err := os.OpenFile(s.path(day), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	if err = file.Truncate(int64(good)); err == nil {
		_, err = file.Seek(int64(good), 0)
	}
	if err != nil {
		file.Close()
		return err
	}
	s.file, s.day, s.names = file, day, known
	return nil
}

// Read calls do with every slot from one second to before another, in order.
func (s *Store) Read(from, to int64, do func(Slot)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	last := time.Unix(to, 0)
	for day := noon(time.Unix(from, 0)); !day.After(noon(last)); day = day.AddDate(0, 0, 1) {
		content, err := os.ReadFile(s.path(day.Format(layout)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		// A damaged end only costs what is behind it.
		_, _ = decode(content, &names{}, func(slot Slot) {
			if slot.At >= from && slot.At < to {
				do(slot)
			}
		})
	}
	return nil
}

// noon is there on every day, also when the clocks change.
func noon(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 12, 0, 0, 0, t.Location())
}

// Forget deletes days that are older than some number of days. With 0, it deletes all of them.
func (s *Store) Forget(days int, now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	oldest := noon(now).AddDate(0, 0, 1-days).Format(layout)
	if days == 0 || s.day < oldest {
		if err := s.shut(); err != nil {
			return err
		}
	}
	return s.each(func(day, path string) error {
		if day >= oldest && days > 0 {
			return nil
		}
		return os.Remove(path)
	})
}

// each only knows files that Watchbit has made.
func (s *Store) each(do func(day, path string) error) error {
	list, err := os.ReadDir(s.folder)
	if err != nil {
		return err
	}
	for _, item := range list {
		day, ok := strings.CutSuffix(item.Name(), ending)
		if _, err := time.Parse(layout, day); !ok || err != nil {
			continue
		}
		if err := do(day, filepath.Join(s.folder, item.Name())); err != nil {
			return err
		}
	}
	return nil
}

// Size is how much room the timeline takes, and since when there is one.
func (s *Store) Size() (bytes, since int64) {
	_ = s.each(func(day, path string) error {
		if info, err := os.Stat(path); err == nil {
			bytes += info.Size()
		}
		if first, err := time.ParseInLocation(layout, day, time.Local); err == nil && (since == 0 || first.Unix() < since) {
			since = first.Unix()
		}
		return nil
	})
	return bytes, since
}
