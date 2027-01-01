package app

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/watchbit/internal/apps"
	"github.com/Salahovich/watchbit/internal/probe"
	"github.com/Salahovich/watchbit/internal/usage"
)

// Amount is one bar of the chart.
type Amount struct {
	At   int64   `json:"at"`
	Down float64 `json:"down"`
	Up   float64 `json:"up"`
}

// AppTraffic is what one app has sent and received.
type AppTraffic struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Down float64 `json:"down"`
	Up   float64 `json:"up"`
}

// Plan is the month of the contract with the provider.
type Plan struct {
	From  int64   `json:"from"`
	To    int64   `json:"to"`
	Limit float64 `json:"limit"`
	Used  float64 `json:"used"`
	// End is what will be used at the end of it, and Empty when nothing is left, or 0.
	End   float64 `json:"end"`
	Empty int64   `json:"empty"`
}

// Network is the page about it.
type Network struct {
	Offline bool     `json:"offline"`
	Hours   bool     `json:"hours"`
	Steps   []Amount `json:"steps"`
	Plan    Plan     `json:"plan"`
}

// between is the time that a page is about.
func (s *Service) between(span string) (from, to time.Time) {
	now := time.Now()
	to = usage.Midnight(now).AddDate(0, 0, 1)
	switch span {
	case "day":
		from = usage.Midnight(now)
	case "week":
		from = to.AddDate(0, 0, -7)
	case "plan":
		from, _ = usage.Cycle(now, s.settings().RenewalDay)
	default:
		from = to.AddDate(0, 0, -30)
	}
	return from, to
}

// Network tells what was used today, this week, this month or in this month of the plan.
func (s *Service) Network(span string) (Network, error) {
	n := Network{Steps: []Amount{}, Hours: span == "day"}
	from, to := s.between(span)
	ask := s.traffics.Days
	if n.Hours {
		ask = s.traffics.Hours
	}
	steps, err := ask(from, to)
	if errors.Is(err, usage.ErrOffline) {
		n.Offline = true
		return n, nil
	}
	if err != nil {
		return n, err
	}
	for _, one := range steps {
		n.Steps = append(n.Steps, Amount{one.At.UnixMilli(), float64(one.Down), float64(one.Up)})
	}
	n.Plan, err = s.plan(time.Now())
	return n, err
}

// NetworkApps tells who has used it. Windows needs a second or more for this.
func (s *Service) NetworkApps(span string) ([]AppTraffic, error) {
	from, to := s.between(span)
	list, err := usage.Apps(from, to)
	if errors.Is(err, usage.ErrOffline) {
		return []AppTraffic{}, nil
	}
	return s.traffic(list), err
}

// appOf finds the app for a name that Windows uses for the network.
func (s *Service) appOf(name string) string {
	id := apps.FromUsage(probe.WithLetter(name))
	if !strings.Contains(id, `\`) {
		if app, ok := s.watcher.Installed(id); ok {
			return app
		}
	}
	return id
}

// traffic adds up what belongs to the same app, the biggest first.
func (s *Service) traffic(list []usage.App) []AppTraffic {
	sums := map[string]*AppTraffic{}
	for _, one := range list {
		if one.Down+one.Up == 0 {
			continue
		}
		id := s.appOf(one.Name)
		sum := sums[id]
		if sum == nil {
			s.watcher.Remember(id, pathOf(one.Name))
			sum = &AppTraffic{ID: id, Name: s.watcher.Name(id)}
			sums[id] = sum
		}
		sum.Down += float64(one.Down)
		sum.Up += float64(one.Up)
	}
	all := make([]AppTraffic, 0, len(sums))
	for _, sum := range sums {
		all = append(all, *sum)
	}
	slices.SortFunc(all, func(a, b AppTraffic) int {
		return cmp.Or(cmp.Compare(b.Down+b.Up, a.Down+a.Up), cmp.Compare(a.ID, b.ID))
	})
	return all
}

func pathOf(name string) string {
	if path := probe.WithLetter(name); len(path) > 2 && path[1] == ':' {
		return path
	}
	return ""
}

func (s *Service) plan(now time.Time) (Plan, error) {
	settings := s.settings()
	from, to := usage.Cycle(now, settings.RenewalDay)
	begin := from
	if week := usage.Midnight(now).AddDate(0, 0, -7); week.Before(begin) {
		begin = week
	}
	days, err := s.traffics.Days(begin, usage.Midnight(now).AddDate(0, 0, 1))
	if err != nil {
		return Plan{}, err
	}
	limit := settings.PlanGB * (1 << 30)
	f := usage.Foresee(days, from, to, now, uint64(limit))
	plan := Plan{From: from.UnixMilli(), To: to.UnixMilli(), Limit: limit, Used: float64(f.Used), End: float64(f.End)}
	if !f.Empty.IsZero() {
		plan.Empty = f.Empty.UnixMilli()
	}
	return plan, nil
}
