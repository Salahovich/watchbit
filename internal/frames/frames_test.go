package frames

import (
	"errors"
	"testing"
	"time"
	"unsafe"
)

// Windows reads these by their place, so a wrong size would be nonsense for it.
func TestTheShapesAreThoseOfWindows(t *testing.T) {
	if size := unsafe.Offsetof(properties{}.name); size != 120 {
		t.Errorf("the properties have %d bytes, and not 120", size)
	}
	if at := unsafe.Offsetof(file{}.each); at != 424 {
		t.Errorf("the function is at %d, and not at 424", at)
	}
	if size := unsafe.Sizeof(file{}); size != 448 {
		t.Errorf("the file has %d bytes, and not 448", size)
	}
	if at := unsafe.Offsetof(header{}.id); at != 40 {
		t.Errorf("the number of the event is at %d, and not at 40", at)
	}
}

func TestTheRateDoesNotDependOnWhenOneAsks(t *testing.T) {
	const frame = 1e7 / 100
	// The events of two seconds, although only one and a half have passed.
	s := &show{from: 5, to: 5 + 200*frame, count: 200}
	if got := s.take(); got != 100 {
		t.Errorf("it is %v, and not 100", got)
	}
	if got := s.take(); got != 0 {
		t.Errorf("without a new picture it is %v", got)
	}
	s.to, s.count = s.to+50*frame, 50
	if got := s.take(); got != 100 {
		t.Errorf("after that it is %v, and not 100", got)
	}
}

func TestCounting(t *testing.T) {
	const name = "Watchbit frames test"
	c, err := Start(name)
	if errors.Is(err, ErrDenied) {
		t.Skip("this account may not count")
	}
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(3 * time.Second)
	shown := c.Take()
	c.Stop()
	t.Logf("%v", shown)
	// One that was left behind by a crash must not stop the next one.
	for range 3 {
		if c, err = Start(name); err != nil {
			t.Fatal(err)
		}
	}
	c.Stop()
}
