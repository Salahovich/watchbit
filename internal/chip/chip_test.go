package chip

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
)

func TestWhichProcessorsItKnows(t *testing.T) {
	for _, one := range []struct {
		vendor, about string
		want          maker
	}{
		{"GenuineIntel", "Intel64 Family 6 Model 151 Stepping 5", intel},
		{"GenuineIntel", "Intel64 Family 15 Model 4 Stepping 1", nobody},
		{"AuthenticAMD", "AMD64 Family 25 Model 33 Stepping 2", amd},
		{"AuthenticAMD", "AMD64 Family 21 Model 2 Stepping 0", nobody},
		{"Qualcomm", "ARMv8 (64-bit) Family 8 Model 1", nobody},
		{"", "", nobody},
	} {
		if got := makerOf(one.vendor, one.about); got != one.want {
			t.Errorf("%s %s is %v, and not %v", one.vendor, one.about, got, one.want)
		}
	}
}

func TestReadingTheSensors(t *testing.T) {
	// The limit is 100, and it is 47 degrees below it.
	if got := intelHeat(0x882f0000, limitOf(0x00640000)); got != 53 {
		t.Errorf("Intel: %v and not 53", got)
	}
	if got := limitOf(0); got != 100 {
		t.Errorf("a processor without a limit has %v", got)
	}
	if got := amdHeat(50 * 8 << 21); got != 50 {
		t.Errorf("AMD: %v and not 50", got)
	}
	for _, flag := range []uint64{1 << 19, 3 << 16} {
		if got := amdHeat(99*8<<21 | flag); got != 50 {
			t.Errorf("AMD with another beginning: %v and not 50", got)
		}
	}
}

// The driver refuses a module that is not signed, so they must stay as they are.
func TestTheModulesAreThoseOfTheirMaker(t *testing.T) {
	for want, module := range map[string][]byte{
		"30a5a302283de1e080dfee99e686eca91d7e53e911095cb91a320fb961f1ce12": intelModule,
		"dae74615761b78bdf064dfb3e136252ddcc6fc727d88f14738d0e5800d427a91": amdModule,
	} {
		if sum := sha256.Sum256(module); hex.EncodeToString(sum[:]) != want {
			t.Errorf("a module has changed: %x", sum)
		}
	}
}

func TestOpenSaysWhyItCannot(t *testing.T) {
	c, err := Open()
	if err == nil {
		heat, err := c.Heat()
		t.Logf("%v °C, %v", heat, err)
		c.Close()
		return
	}
	if !Installed() && Supported() && !errors.Is(err, ErrNoDriver) {
		t.Errorf("without the driver it says %v", err)
	}
	t.Logf("supported %v, installed %v: %v", Supported(), Installed(), err)
}
