// Package probe reads what the computer does right now. All of it works without administrator rights.
package probe

import (
	"time"
)

// Process is one process, with counters that only go up.
type Process struct {
	PID, Parent uint32
	// Born is when it started. A PID is used again, but not with the same time.
	Born int64
	Name string
	Path string
	// Busy is the time that processors have worked for it. It comes from their cycles, because
	// the times of Windows only grow in steps of 16 ms.
	Busy   time.Duration
	Memory uint64
	Read   uint64
	Wrote  uint64
}

// Disk is a physical disk, with counters that only go up.
type Disk struct {
	Number  int
	Name    string
	Letters string
	Read    uint64
	Wrote   uint64
	Idle    int64
	Asked   int64
}

// Graphics is what the graphics card does, in percent, by process and as a whole.
type Graphics struct {
	Busy   float64
	Memory uint64
	// Heat is in degrees Celsius, or 0 when it is not known.
	Heat      float64
	Processes map[uint32]float64
	Memories  map[uint32]uint64
}

// Sample is one look at the computer.
type Sample struct {
	At        time.Time
	Processes []Process
	// Busy and Whole are of all processors together.
	Busy, Whole time.Duration
	// Work is what the processors did since the last look, in percent, or 0 when it is not known.
	// Unlike the time, it counts a faster clock as more work. The Task Manager shows the same.
	Work      float64
	Memory    uint64
	MemoryAll uint64
	Disks     []Disk
	Down, Up  uint64
	// Link is how many bytes a second the fastest network card in use can receive.
	Link     uint64
	Graphics Graphics
	// DiskHeat is that of the hottest disk, or 0 when it is not known.
	DiskHeat float64
	// Free is the room that is left on the drive with Windows, and System its letter.
	Free   uint64
	System string
}

// Probe keeps what is expensive to open or to find out.
type Probe struct {
	buffer   []byte
	paths    map[identity]string
	devices  []device
	disks    []known
	cards    []uint32
	looked   time.Time
	graphics *graphics
	hot      []uint32
	diskHeat float64
	free     uint64
	system   string
	// clock is how many cycles a processor counts in a microsecond.
	clock uint64
}

type identity struct {
	pid  uint32
	born int64
}

// New is ready at once. A computer without a graphics card just has no values for it.
func New() *Probe {
	return &Probe{paths: map[identity]string{}, graphics: openGraphics(), clock: clockSpeed()}
}

// Close lets go of the counters.
func (p *Probe) Close() {
	p.graphics.close()
	closeAdapters(p.hot)
	p.hot = nil
}

// often is how long the lists of disks and network cards are good for.
const often = 30 * time.Second

// Read takes a look.
func (p *Probe) Read() (Sample, error) {
	s := Sample{At: time.Now()}
	if s.At.Sub(p.looked) > often {
		p.looked = s.At
		p.devices = devices()
		p.disks = findDisks()
		p.cards = findCards()
		p.diskHeat = diskHeats(p.disks)
		p.system, p.free = systemRoom()
		// After a new driver, the old handles do not answer any more.
		if hottest(p.hot) == 0 {
			closeAdapters(p.hot)
			p.hot = findHeat()
		}
	}
	var err error
	if s.Processes, err = p.processes(); err != nil {
		return s, err
	}
	s.Busy, s.Whole = processors()
	s.Memory, s.MemoryAll = memory()
	s.Disks = readDisks(p.disks)
	s.Down, s.Up, s.Link = traffic(p.cards)
	s.Graphics = p.graphics.read()
	s.Graphics.Heat, s.DiskHeat = hottest(p.hot), p.diskHeat
	s.System, s.Free = p.system, p.free
	s.Work = p.graphics.number(p.graphics.work)
	return s, nil
}
