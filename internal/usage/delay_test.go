package usage

import (
	"testing"
	"time"
)

func TestDelay(t *testing.T) {
	var d Delay
	if got := d.Usual(); got != 0 {
		t.Errorf("before the first question it is %v", got)
	}
	for _, ms := range []int{40, 900, 42} {
		d.Add(time.Duration(ms)*time.Millisecond, true)
	}
	if got := d.Usual(); got != 42 {
		t.Errorf("one slow answer makes it %v", got)
	}
	d.Add(0, false)
	d.Add(0, false)
	if got := d.Usual(); got != 42 {
		t.Errorf("two lost questions make it %v", got)
	}
	d.Add(0, false)
	if got := d.Usual(); got != NoAnswer {
		t.Errorf("without answers it is %v", got)
	}
	d.Add(50*time.Millisecond, true)
	if got := d.Usual(); got <= 0 {
		t.Errorf("when it is back, it is %v", got)
	}
}
