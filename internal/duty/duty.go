// Package duty is everything that Watchbit can do as an administrator. There are only these few
// jobs. Each one checks for itself what it is asked for, because it must not trust who has asked.
package duty

import (
	"errors"
	"strconv"
	"strings"

	"github.com/Salahovich/watchbit/internal/act"
	"github.com/Salahovich/watchbit/internal/apps"
	"github.com/Salahovich/watchbit/internal/elevate"
	"github.com/Salahovich/watchbit/internal/sensors"
	"github.com/Salahovich/watchbit/internal/startup"
)

const (
	end     = "end"
	closing = "close"
	calm    = "calm"
	entry   = "startup"
	on      = "on"
	off     = "off"
)

// The codes that it ends with.
const (
	done = iota
	failed
	gone
	guarded
	denied
)

var reasons = map[uint32]error{gone: act.ErrGone, guarded: act.ErrGuarded, denied: errors.New("Windows does not allow it, not even for an administrator.")}

var errFailed = errors.New("Windows did not do it.")

// End ends processes, Close closes their windows, and Calm switches their efficiency mode.
func End(targets []act.Target) error   { return ask(append([]string{end}, write(targets)...)) }
func Close(targets []act.Target) error { return ask(append([]string{closing}, write(targets)...)) }
func Calm(targets []act.Target, to bool) error {
	return ask(append([]string{calm, state(to)}, write(targets)...))
}

// Startup switches an entry that is for all accounts.
func Startup(id string, to bool) error { return ask([]string{entry, state(to), id}) }

func state(is bool) string {
	if is {
		return on
	}
	return off
}

func write(targets []act.Target) []string {
	list := make([]string, len(targets))
	for i, t := range targets {
		list[i] = strconv.FormatUint(uint64(t.PID), 10) + ":" + strconv.FormatInt(t.Born, 10)
	}
	return list
}

// ask returns when the job is done.
func ask(job []string) error {
	helper, err := elevate.Start(job...)
	if err != nil {
		return err
	}
	defer helper.Close()
	code, err := helper.Wait()
	if err != nil || code == done {
		return err
	}
	if reason := reasons[code]; reason != nil {
		return reason
	}
	return errFailed
}

// Do is what the other Watchbit does with its arguments. It returns the code to end with.
func Do(job []string) int {
	err := do(job)
	switch {
	case err == nil:
		return done
	case errors.Is(err, act.ErrGone):
		return gone
	case errors.Is(err, act.ErrGuarded):
		return guarded
	case errors.Is(err, act.ErrDenied):
		return denied
	}
	return failed
}

var errUnknown = errors.New("This is not one of the jobs.")

func do(job []string) error {
	if len(job) < 2 {
		return errUnknown
	}
	kind, rest := job[0], job[1:]
	switch kind {
	case sensors.Job:
		return sensors.Serve(rest)
	case entry:
		if len(rest) != 2 || rest[0] != on && rest[0] != off {
			return errUnknown
		}
		return startup.Set(rest[1], rest[0] == on)
	case end, closing:
		targets, err := read(rest)
		if err != nil {
			return err
		}
		if kind == closing {
			return shut(targets)
		}
		return act.End(targets)
	case calm:
		targets, err := read(rest[1:])
		if err != nil || rest[0] != on && rest[0] != off {
			return errors.Join(errUnknown, err)
		}
		if good, refused := act.CalmAll(targets, rest[0] == on); good == 0 {
			return refused
		}
		return nil
	}
	return errUnknown
}

// read leaves out what has ended since then.
func read(list []string) ([]act.Target, error) {
	var targets []act.Target
	for _, one := range list {
		number, time, _ := strings.Cut(one, ":")
		pid, err := strconv.ParseUint(number, 10, 32)
		if err != nil {
			return nil, errUnknown
		}
		born, err := strconv.ParseInt(time, 10, 64)
		if err != nil {
			return nil, errUnknown
		}
		target, err := act.Known(uint32(pid), born)
		if errors.Is(err, act.ErrGone) {
			continue
		}
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
	}
	return targets, nil
}

func shut(targets []act.Target) error {
	all := apps.Windows()
	var list []uintptr
	for _, t := range targets {
		if len(all[t.PID]) == 0 {
			continue
		}
		if err := act.Same(t); err != nil {
			return err
		}
		list = append(list, all[t.PID]...)
	}
	return act.Ask(list)
}
