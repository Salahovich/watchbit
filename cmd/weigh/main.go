// Weigh measures what the collector costs. Watchbit has to be lighter than what it finds.
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/Salahovich/watchbit/internal/probe"
	"golang.org/x/sys/windows"
)

func main() {
	p := probe.New()
	defer p.Close()
	fmt.Printf("%+v\n", probe.Here())
	const rounds = 15
	var last probe.Sample
	before, start := own(), time.Now()
	for i := range rounds {
		began := time.Now()
		s, err := p.Read()
		if err != nil {
			log.Fatal(err)
		}
		took := time.Since(began)
		if i > 0 && i%5 == 0 {
			named := 0
			for _, one := range s.Processes {
				if one.Path != "" {
					named++
				}
			}
			fmt.Printf("%v: %d processes, %d with a path, cpu %.1f%%, memory %d of %d MB, gpu %.1f%% %d MB, down %d up %d KB\n",
				took.Round(time.Millisecond/10), len(s.Processes), named,
				100*float64(s.Busy-last.Busy)/float64(s.Whole-last.Whole), s.Memory>>20, s.MemoryAll>>20,
				s.Graphics.Busy, s.Graphics.Memory>>20, (s.Down-last.Down)>>10, (s.Up-last.Up)>>10)
			for k, d := range s.Disks {
				fmt.Printf("   %s %s busy %.0f%%\n", d.Letters, d.Name, 100-100*float64(d.Idle-last.Disks[k].Idle)/float64(d.Asked-last.Disks[k].Asked))
			}
		}
		last = s
		time.Sleep(time.Second)
	}
	used := own() - before
	fmt.Printf("one look costs %.2f ms of one core; once a second is %.3f%% of this computer\n",
		used.Seconds()*1000/rounds, 100*used.Seconds()/time.Since(start).Seconds()/float64(probe.Here().Cores))
}

func own() time.Duration {
	var a, b, kernel, user windows.Filetime
	_ = windows.GetProcessTimes(windows.CurrentProcess(), &a, &b, &kernel, &user)
	return time.Duration(kernel.Nanoseconds() + user.Nanoseconds() - 2*(&windows.Filetime{}).Nanoseconds())
}
