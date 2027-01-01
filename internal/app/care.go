package app

import (
	"fmt"
	"log"
	"reflect"
	"slices"
	"time"

	"github.com/Salahovich/watchbit/internal/apps"
	"github.com/Salahovich/watchbit/internal/store"
	"github.com/Salahovich/watchbit/internal/timeline"
	"github.com/Salahovich/watchbit/internal/usage"
)

// Alert is something the person should know, also when the window is closed.
type Alert struct {
	ID string `json:"id"`
	// Kind is plan, leak, disk, room or heat.
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
	App    string `json:"app"`
}

const (
	rounds = 5 * time.Minute
	// nearly is the part of the plan after which there is a first word about it.
	nearly = 0.8
	// mostTold are the last alerts that were shown, so that a restart does not show them again.
	mostTold = 20
)

// care looks for alerts now and then, and deletes old days of the timeline.
func (s *Service) care() {
	// The first question to Windows takes some seconds, so it is not left to the page.
	s.done.Go(func() { _, _ = s.traffics.Days(usage.Midnight(time.Now()), time.Now()) })
	clock := time.NewTicker(rounds)
	defer clock.Stop()
	for {
		if err := s.times.Forget(s.settings().KeepDays, time.Now()); err != nil {
			log.Println("cannot delete old days:", err)
		}
		s.check()
		select {
		case <-s.life.Done():
			return
		case <-clock.C:
		}
	}
}

func (s *Service) check() {
	now := time.Now()
	var list []Alert
	if s.settings().PlanGB > 0 {
		if plan, err := s.plan(now); err == nil {
			list = append(list, planAlerts(plan, now)...)
		}
	}
	leaks, err := s.times.Leaks(now.Unix())
	if err != nil {
		log.Println("cannot read the timeline:", err)
	}
	for _, leak := range leaks {
		if !apps.IsWindows(leak.ID) {
			list = append(list, leakAlert(leak))
		}
	}

	list = append(list, s.hardware(now)...)

	s.mu.Lock()
	list = slices.DeleteFunc(list, func(a Alert) bool { return s.quiet[a.ID] })
	same := reflect.DeepEqual(s.alerts, list) || len(s.alerts)+len(list) == 0
	s.alerts = list
	var fresh []Alert
	for _, a := range list {
		if !slices.Contains(s.chosen.Told, a.ID) {
			fresh = append(fresh, a)
		}
	}
	s.mu.Unlock()
	for _, a := range fresh {
		s.notify(a)
	}
	if len(fresh) > 0 {
		if err := s.save(func(settings *store.Settings) {
			told := slices.Clone(settings.Told)
			for _, a := range fresh {
				told = append(told, a.ID)
			}
			settings.Told = told[max(0, len(told)-mostTold):]
		}); err != nil {
			log.Println("cannot save the settings:", err)
		}
	} else if !same {
		s.changed()
	}
}

func planAlerts(plan Plan, now time.Time) []Alert {
	part := plan.Used / plan.Limit
	if part < nearly {
		return nil
	}
	until := time.UnixMilli(plan.To).Format("January 2")
	a := Alert{Kind: "plan", ID: fmt.Sprintf("plan.%d.%d.%.0f", plan.From, 80, plan.Limit/(1<<30))}
	a.Title = fmt.Sprintf("%.0f%% of your internet plan is used", part*100)
	a.Detail = "It starts again on " + until + "."
	if plan.Empty > 0 {
		a.Detail = fmt.Sprintf("Like this, it is empty on %s. It starts again on %s.", time.UnixMilli(plan.Empty).Format("January 2"), until)
	}
	if part >= 1 {
		a.ID = fmt.Sprintf("plan.%d.%d.%.0f", plan.From, 100, plan.Limit/(1<<30))
		a.Title = "Your internet plan is used up"
		a.Detail = "This computer alone has used all of it. It starts again on " + until + "."
	}
	return []Alert{a}
}

func leakAlert(leak timeline.Leak) Alert {
	const giga = 1 << 30
	return Alert{
		ID: "leak." + leak.ID + "." + time.Unix(leak.Until, 0).Format("2006-01-02"), Kind: "leak", App: leak.ID,
		Title:  "More and more memory goes to " + leak.Name,
		Detail: fmt.Sprintf("From %.1f to %.1f GB in 3 hours, without going down. Starting it again usually helps.", leak.Before/giga, leak.Now/giga),
	}
}

// DismissAlert hides an alert until Watchbit starts again.
func (s *Service) DismissAlert(id string) {
	s.mu.Lock()
	s.quiet[id] = true
	s.alerts = slices.DeleteFunc(slices.Clone(s.alerts), func(a Alert) bool { return a.ID == id })
	s.mu.Unlock()
	s.changed()
}
