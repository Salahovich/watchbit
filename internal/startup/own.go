package startup

import (
	"errors"

	"golang.org/x/sys/windows/registry"
)

// own is the name of the entry for Watchbit itself.
const own = "Watchbit"

// Own tells whether Watchbit starts with Windows.
func Own() bool {
	user := places()[0]
	_, there := user.commands()[own]
	return there && user.on(own)
}

// SetOwn adds Watchbit to what starts with Windows, without its window, or takes it out.
func SetOwn(program string, on bool) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, run, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !on {
		if err := key.DeleteValue(own); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := key.SetStringValue(own, `"`+program+`" --hidden`); err != nil {
		return err
	}
	return Set(id(userKey, own), true)
}
