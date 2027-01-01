package probe

import (
	"net/netip"
	"testing"
	"time"
)

// A part of a table as a mainboard gives it: an empty place, a stick, and the end.
func TestSticksReadsTheTableOfTheMainboard(t *testing.T) {
	place := func(size, rated, runs int) []byte {
		b := make([]byte, 0x28)
		b[0], b[1], b[0x12] = 17, byte(len(b)), 0x1a
		for at, value := range map[int]int{0x0c: size, 0x15: rated, 0x20: runs} {
			b[at], b[at+1] = byte(value), byte(value>>8)
		}
		return append(b, "Slot\x00Maker\x00\x00"...)
	}
	// One without texts still has two zeros.
	table := []byte{1, 4, 0, 0, 0, 0}
	table = append(table, place(0, 0, 0)...)
	table = append(table, place(8192, 3600, 2133)...)
	table = append(table, place(8192, 3200, 2133)...)
	table = append(table, 127, 4, 0, 0, 0, 0)
	if got, want := sticks(table), (Sticks{Kind: "DDR4", Count: 2, Slots: 3, Speed: 2133, Rated: 3200}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for cut := range table {
		sticks(table[:cut])
	}
}

func TestTheHealthPageOfADisk(t *testing.T) {
	log := make([]byte, 512)
	log[1], log[2], log[3], log[4], log[5] = 0x39, 0x01, 100, 10, 5
	var good Health
	readLog(&good, log)
	if good.Failing || good.Worn != 5 || good.Heat != 40 {
		t.Errorf("a good disk is read as %+v", good)
	}
	for name, change := range map[string]func([]byte){
		"no spare blocks": func(b []byte) { b[3] = 9 }, "not reliable": func(b []byte) { b[0] = 1 << 2 }, "read only": func(b []byte) { b[0] = 1 << 3 },
	} {
		bad := append([]byte{}, log...)
		change(bad)
		var h Health
		if readLog(&h, bad); !h.Failing {
			t.Errorf("%s: it does not say that the disk fails", name)
		}
	}
}

// What is there is different on every computer, so this only shows it and looks for nonsense.
func TestThisComputer(t *testing.T) {
	p := New()
	defer p.Close()
	s, err := p.Read()
	if err != nil {
		t.Fatal(err)
	}
	began := time.Now()
	for range 100 {
		hottest(p.hot)
	}
	t.Logf("graphics %.1f °C in %v each, disks %.0f °C", s.Graphics.Heat, time.Since(began)/100, s.DiskHeat)
	began = time.Now()
	t.Logf("disks %+v in %v", Healths(), time.Since(began))
	t.Logf("volumes %+v", Volumes())
	t.Logf("memory %+v, screens %+v, driver %+v, battery %+v", Memories(), Screens(), DriverOf(Here().Graphics), PowerNow())
	t.Logf("started %v", time.UnixMilli(Started(time.Now())))
	internet := netip.MustParseAddr("127.0.0.1")
	if _, ok := Echo(internet, time.Second); !ok {
		t.Error("this computer does not answer itself")
	}
	router := Router(netip.MustParseAddr("1.1.1.1"))
	t.Logf("router valid: %v, private: %v", router.IsValid(), router.IsPrivate())
	for _, v := range Volumes() {
		if v.Free > v.Size {
			t.Errorf("%s has more room than it is big", v.Letter)
		}
	}
}
