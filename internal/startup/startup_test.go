package startup

import (
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

func TestProgram(t *testing.T) {
	for command, want := range map[string]string{
		`"C:\Program Files\A b\a.exe" --hidden "x"`: `C:\Program Files\A b\a.exe`,
		`C:\Program Files\A b\a.exe -x`:             `C:\Program Files\A b\a.exe`,
		`\"C:\A b\a.exe\" --watch`:                  `C:\A b\a.exe`,
		`C:\a.exe`:                                  `C:\a.exe`,
		`something`:                                 `something`,
	} {
		if got := program(command); got != want {
			t.Errorf("%s became %s", command, got)
		}
	}
}

func TestMark(t *testing.T) {
	if on := mark(true, time.Now()); len(on) != 12 || on[0] != 2 {
		t.Error(on)
	}
	off := mark(false, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	if len(off) != 12 || off[0] != 3 {
		t.Error(off)
	}
	if off[8] == 0 && off[9] == 0 && off[10] == 0 {
		t.Error("it does not say since when")
	}
}

// It makes its own entry, which points to nothing, and takes it away again.
func TestSwitching(t *testing.T) {
	const name = "Watchbit test entry"
	key, err := registry.OpenKey(registry.CURRENT_USER, run, registry.SET_VALUE)
	if err != nil {
		t.Skip(err)
	}
	defer key.Close()
	if err := key.SetStringValue(name, `"C:\nowhere\watchbit-test.exe"`); err != nil {
		t.Skip(err)
	}
	defer func() {
		_ = key.DeleteValue(name)
		if marks, err := registry.OpenKey(registry.CURRENT_USER, approved+"Run", registry.SET_VALUE); err == nil {
			_ = marks.DeleteValue(name)
			marks.Close()
		}
	}()
	find := func() Entry {
		for _, one := range List() {
			if one.Name == name {
				return one
			}
		}
		t.Fatal("it is not in the list")
		return Entry{}
	}
	if one := find(); !one.On || !one.Missing || one.Everyone {
		t.Errorf("%+v", one)
	}
	for _, on := range []bool{false, true} {
		if err := Set(find().ID, on); err != nil {
			t.Fatal(err)
		}
		if find().On != on {
			t.Errorf("it is not %v", on)
		}
	}
	if err := Set(id("user", "Something that is not there"), false); err == nil {
		t.Error("it has switched something that is not there")
	}
}
