package startup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows/registry"
)

func TestTheStartMenuHasChoices(t *testing.T) {
	began := time.Now()
	list := Choices()
	store := 0
	for _, one := range list {
		if one.Name == "" || one.Key == "" || one.Store == (one.Path != "") {
			t.Errorf("a strange choice: %+v", one)
		}
		if one.Store {
			store++
		}
	}
	t.Logf("%d choices, %d of them from the Store, in %v", len(list), store, time.Since(began))
}

// It adds its own small file, and takes it out again. Nothing else is touched.
func TestAddingAndRemoving(t *testing.T) {
	before := places()[0].commands()
	program := filepath.Join(t.TempDir(), "Watchbit add test.exe")
	if err := os.WriteFile(program, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	find := func() (Entry, bool) {
		for _, one := range List() {
			if strings.EqualFold(one.Path, program) {
				return one, true
			}
		}
		return Entry{}, false
	}
	t.Cleanup(func() {
		if one, ok := find(); ok {
			_ = Remove(one.ID)
		}
	})
	made, err := Add(program, "")
	if err != nil {
		t.Fatal(err)
	}
	one, ok := find()
	if !ok || !one.On || one.ID != made || one.Everyone || one.Name != "Watchbit add test" {
		t.Fatalf("it is %+v", one)
	}
	if _, err := Add(program, ""); err != errThere {
		t.Errorf("a second time: %v", err)
	}
	if err := Set(one.ID, false); err != nil {
		t.Fatal(err)
	}
	if again, err := Add(program, ""); err != nil || again != "" {
		t.Errorf("one that is off: %v", err)
	}
	if one, _ = find(); !one.On {
		t.Error("adding does not switch it on again")
	}
	if err := Remove(one.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := find(); ok {
		t.Error("it is still there")
	}
	if marks, err := registry.OpenKey(registry.CURRENT_USER, approved+"Run", registry.QUERY_VALUE); err == nil {
		defer marks.Close()
		if _, _, err := marks.GetBinaryValue(one.Name); err == nil {
			t.Error("its mark is still there")
		}
	}
	if after := places()[0].commands(); len(after) != len(before) {
		t.Errorf("there were %d entries, and now %d", len(before), len(after))
	}
}

func TestWhatCannotBeAdded(t *testing.T) {
	text := filepath.Join(t.TempDir(), "a.txt")
	_ = os.WriteFile(text, nil, 0o600)
	for _, key := range []string{"", "a.exe", text, `C:\nowhere\x.exe`, t.TempDir(), `C:\a" --x "b.exe`, `explorer.exe`, `Some_App!x & calc`} {
		if _, err := Add(key, "x"); err == nil {
			t.Errorf("it has added %q", key)
		}
	}
	if err := Remove(id("all", "Something")); err == nil {
		t.Error("it has removed an entry of all accounts")
	}
}

func TestNamesAndAppsFromTheStore(t *testing.T) {
	if got := free("Chat", map[string]string{"chat": "", "Chat 2": ""}); got != "Chat 3" {
		t.Errorf("got %q", got)
	}
	const app = "Microsoft.Todos_8wekyb3d8bbwe!App"
	if got := program(storeStart + app); got != app {
		t.Errorf("got %q", got)
	}
}
