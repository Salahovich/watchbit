// Package sensors gets the numbers that only an administrator may read. A second Watchbit reads
// them and writes them into a pipe. It never listens, so nobody can use it for anything else, and
// it ends as soon as nobody reads the pipe any more.
package sensors

import (
	"bufio"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/watchbit/internal/chip"
	"github.com/Salahovich/watchbit/internal/elevate"
	"github.com/Salahovich/watchbit/internal/frames"
	"golang.org/x/sys/windows"
)

// Job is the name of this job for the package duty.
const Job = "sensors"

const (
	prefix = `\\.\pipe\watchbit-`
	// What it reads.
	heat     = "heat"
	pictures = "frames"

	pace = time.Second
	// patience is how long the other one may take to start.
	patience = 20 * time.Second
	counting = "Watchbit frames for all"
)

// Reading is one line in the pipe.
type Reading struct {
	// Heat is that of the processor, or 0.
	Heat float64 `json:"heat,omitempty"`
	// Rates is how many pictures a second each process shows.
	Rates map[uint32]float64 `json:"rates,omitempty"`
	// Counts is true when it can count them.
	Counts bool `json:"counts,omitempty"`
	// Problem is why there is no heat.
	Problem string `json:"problem,omitempty"`
}

// Want is what to read.
type Want struct{ Heat, Frames bool }

// Listen lets Windows ask the person, and then calls tell about once a second, until the other one
// ends or tell returns false. It calls ready when the person has agreed.
func Listen(want Want, ready func(), tell func(Reading) bool) error {
	name := prefix + rand.Text()
	// Only one can connect, only from this computer, and only the first pipe with this name is ours.
	// It can go both ways, because Windows needs that to change how it waits. The other one only writes.
	const bothWays, first, nowait, onlyHere = 3, 0x80000, 1, 8
	pipe, err := windows.CreateNamedPipe(windows.StringToUTF16Ptr(name), bothWays|first, nowait|onlyHere, 1, 0, 1<<16, 0, nil)
	if err != nil {
		return err
	}
	job := []string{Job, name}
	if want.Heat {
		job = append(job, heat)
	}
	if want.Frames {
		job = append(job, pictures)
	}
	helper, err := elevate.Start(job...)
	if err != nil {
		windows.CloseHandle(pipe)
		return err
	}
	defer helper.Close()
	if err := meet(pipe, helper); err != nil {
		windows.CloseHandle(pipe)
		return err
	}
	ready()
	file := os.NewFile(uintptr(pipe), name)
	defer file.Close()
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		var r Reading
		if json.Unmarshal(lines.Bytes(), &r) == nil && !tell(r) {
			return nil
		}
	}
	return nil
}

var errNobody = errors.New("The part of Watchbit that reads the sensors did not answer.")

// meet waits for the other one, and sends away anybody else.
func meet(pipe windows.Handle, helper *elevate.Helper) error {
	for end := time.Now().Add(patience); time.Now().Before(end) && !helper.Ended(); time.Sleep(pace / 20) {
		err := windows.ConnectNamedPipe(pipe, nil)
		if !errors.Is(err, windows.ERROR_PIPE_CONNECTED) {
			continue
		}
		var pid uint32
		if windows.GetNamedPipeClientProcessId(pipe, &pid) != nil || pid != helper.PID() {
			_ = windows.DisconnectNamedPipe(pipe)
			continue
		}
		wait := uint32(windows.PIPE_WAIT)
		return windows.SetNamedPipeHandleState(pipe, &wait, nil, nil)
	}
	return errNobody
}

// Serve is the other one.
func Serve(job []string) error {
	if len(job) < 2 || !strings.HasPrefix(job[0], prefix) || strings.ContainsAny(job[0][len(prefix):], `\/`) {
		return errors.New("There is no pipe to write to.")
	}
	// Who reads the pipe gets the numbers, but cannot act as this one.
	const identify = windows.SECURITY_SQOS_PRESENT | windows.SECURITY_IDENTIFICATION
	pipe, err := windows.CreateFile(windows.StringToUTF16Ptr(job[0]), windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, identify, 0)
	if err != nil {
		return err
	}
	file := os.NewFile(uintptr(pipe), job[0])
	defer file.Close()

	var processor *chip.Chip
	problem := ""
	if slices.Contains(job[1:], heat) {
		if processor, err = chip.Open(); err != nil {
			problem = err.Error()
		} else {
			defer processor.Close()
		}
	}
	var counter *frames.Counter
	if slices.Contains(job[1:], pictures) {
		if counter, err = frames.Start(counting); err == nil {
			defer counter.Stop()
		}
	}
	write := json.NewEncoder(file)
	for {
		r := Reading{Problem: problem}
		if processor != nil {
			if degrees, err := processor.Heat(); err != nil {
				r.Problem = err.Error()
			} else if degrees > 0 && degrees < 150 {
				r.Heat = degrees
			}
		}
		if counter != nil {
			r.Rates, r.Counts = counter.Take(), true
		}
		// It cannot write when the other end is gone. Then there is nothing left to do.
		if write.Encode(r) != nil {
			return nil
		}
		time.Sleep(pace)
	}
}
