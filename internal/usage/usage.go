// Package usage asks Windows how much this computer has sent and received, also before Watchbit was there.
package usage

import (
	"time"
	"unsafe"
)

// Amount is what went through the network in an hour or a day.
type Amount struct {
	At   time.Time
	Down uint64
	Up   uint64
}

// App is what one app has used. The name is a path in the way of Windows, or the name of a package.
type App struct {
	Name string
	Down uint64
	Up   uint64
}

// hours returns one amount for each hour. The times have to be whole ones. How long that takes
// depends on the time between them, and not on the number of amounts.
func hours(from, to time.Time) ([]Amount, error) {
	const byHour = 1
	list := make([]Amount, int(to.Sub(from)/time.Hour))
	for i := range list {
		list[i].At = from.Add(time.Duration(i) * time.Hour)
	}
	err := ask(&profile2, func(profile *object) (waiting *object, err error) {
		// The states of the network do not matter, so both are 0.
		err = profile.call(slotUsage, moment(from), moment(to), byHour, 0, uintptr(unsafe.Pointer(&waiting)))
		return waiting, err
	}, func() func(*object) bool {
		i := 0
		return func(item *object) bool {
			down, up := item.number(slotReceived), item.number(slotSent)
			if i < len(list) {
				list[i].Down += down
				list[i].Up += up
			}
			i++
			return down+up > 0
		}
	}, to.Sub(from) > 30*24*time.Hour)
	return list, err
}

// Apps returns what each app has used, in no order. It is about a minute behind.
func Apps(from, to time.Time) ([]App, error) {
	sums := map[string]*App{}
	err := ask(&profile3, func(profile *object) (waiting *object, err error) {
		err = profile.call(slotAppUsage, moment(from), moment(to), 0, uintptr(unsafe.Pointer(&waiting)))
		return waiting, err
	}, func() func(*object) bool {
		return func(item *object) bool {
			name := item.text(slotAppID)
			if sums[name] == nil {
				sums[name] = &App{Name: name}
			}
			sums[name].Down += item.number(slotReceived)
			sums[name].Up += item.number(slotSent)
			return true
		}
	}, false)
	list := make([]App, 0, len(sums))
	for _, one := range sums {
		list = append(list, *one)
	}
	return list, err
}
