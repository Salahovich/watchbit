package act

import (
	"strings"
	"testing"

	"github.com/Salahovich/watchbit/internal/probe"
)

// Windows has more than one name for some of its own parts.
func TestPartsOfWindowsOnThisComputerAreGuarded(t *testing.T) {
	p := probe.New()
	defer p.Close()
	sample, err := p.Read()
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range sample.Processes {
		// What has no file is a part of the kernel.
		if one.Path == "" && !strings.Contains(one.Name, ".") && !Guarded(one.Name) {
			t.Errorf("%q is not guarded", one.Name)
		}
	}
}
