// Package timeline writes down what the computer did, so that one can go back to any moment.
//
// There is one file a day. It only grows, and a few bytes for each ten seconds are enough: the
// numbers are small, and an app is a number, too, after its name was written once.
package timeline

import (
	"encoding/binary"
	"errors"
)

// Span is how many seconds one slot is about.
const Span = 10

// Slot is what happened on average in a few seconds.
type Slot struct {
	// At is the second when it begins.
	At int64
	// CPU, GPU and Disk are tenths of a percent.
	CPU, GPU, Disk uint32
	// Memory is in megabytes.
	Memory, MemoryAll uint32
	// The others are kilobytes a second.
	Read, Wrote, Down, Up uint32
	Apps                  []Share
	// The heats are in degrees Celsius. FPS is how many pictures a second the app showed whose
	// place in Apps is Game, counted from 1. What is not known is 0.
	CPUHeat, GPUHeat, DiskHeat uint32
	Game, FPS                  uint32
}

// later are the numbers that came with a newer Watchbit. They are at the end, where an older one
// does not look, and files without them are still good.
func (s *Slot) later() []*uint32 {
	return []*uint32{&s.CPUHeat, &s.GPUHeat, &s.DiskHeat, &s.Game, &s.FPS}
}

// Share is the part of one app, in the same units. Work is what it has read and written.
type Share struct {
	ID, Name               string
	CPU, GPU, Memory, Work uint32
}

const (
	kindName = 1
	kindSlot = 2
	// most is far more than a record needs. A bigger one is a broken file.
	most = 1 << 16
)

var errBroken = errors.New("the timeline of this day is damaged")

type name struct{ id, name string }

// names is the list of a file. The number of an app is its place in it.
type names struct {
	list  []name
	known map[string]int
}

func (n *names) add(one name) int {
	if n.known == nil {
		n.known = map[string]int{}
	}
	n.list = append(n.list, one)
	n.known[one.id] = len(n.list) - 1
	return len(n.list) - 1
}

// encode returns the record of a slot, and before it those of new names.
func encode(slot Slot, known *names) []byte {
	var out []byte
	body := []byte{kindSlot}
	put := func(values ...uint32) {
		for _, value := range values {
			body = binary.AppendUvarint(body, uint64(value))
		}
	}
	body = binary.AppendUvarint(body, uint64(slot.At))
	put(slot.CPU, slot.GPU, slot.Disk, slot.Memory, slot.MemoryAll, slot.Read, slot.Wrote, slot.Down, slot.Up, uint32(len(slot.Apps)))
	for _, app := range slot.Apps {
		number, ok := known.known[app.ID]
		if !ok {
			number = known.add(name{app.ID, app.Name})
			entry := []byte{kindName}
			entry = binary.AppendUvarint(entry, uint64(len(app.ID)))
			entry = append(append(entry, app.ID...), app.Name...)
			out = append(binary.AppendUvarint(out, uint64(len(entry))), entry...)
		}
		put(uint32(number), app.CPU, app.GPU, app.Memory, app.Work)
	}
	for _, value := range slot.later() {
		put(*value)
	}
	return append(binary.AppendUvarint(out, uint64(len(body))), body...)
}

// decode calls do with every slot. It returns how many bytes were good: what comes after
// them was only half written, for example when the power went away.
func decode(content []byte, known *names, do func(Slot)) (good int, err error) {
	for good < len(content) {
		size, n := binary.Uvarint(content[good:])
		if n <= 0 || size == 0 || size > most || uint64(len(content)-good-n) < size {
			return good, errBroken
		}
		body := content[good+n : good+n+int(size)]
		if !record(body, known, do) {
			return good, errBroken
		}
		good += n + int(size)
	}
	return good, nil
}

func record(body []byte, known *names, do func(Slot)) bool {
	kind, body := body[0], body[1:]
	ok := true
	next := func() uint64 {
		value, n := binary.Uvarint(body)
		if n <= 0 {
			ok = false
			return 0
		}
		body = body[n:]
		return value
	}
	if kind == kindName {
		size := next()
		if !ok || size > uint64(len(body)) {
			return false
		}
		known.add(name{string(body[:size]), string(body[size:])})
		return true
	}
	if kind != kindSlot {
		return false
	}
	slot := Slot{At: int64(next())}
	for _, into := range []*uint32{&slot.CPU, &slot.GPU, &slot.Disk, &slot.Memory, &slot.MemoryAll, &slot.Read, &slot.Wrote, &slot.Down, &slot.Up} {
		*into = uint32(next())
	}
	count := next()
	if !ok || count > uint64(len(body)) {
		return false
	}
	slot.Apps = make([]Share, 0, count)
	for range count {
		number := next()
		app := Share{CPU: uint32(next()), GPU: uint32(next()), Memory: uint32(next()), Work: uint32(next())}
		if !ok || number >= uint64(len(known.list)) {
			return false
		}
		app.ID, app.Name = known.list[number].id, known.list[number].name
		slot.Apps = append(slot.Apps, app)
	}
	for _, into := range slot.later() {
		if len(body) > 0 {
			*into = uint32(next())
		}
	}
	if !ok {
		return false
	}
	if do != nil {
		do(slot)
	}
	return true
}
