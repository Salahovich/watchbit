package apps

import "testing"

// Every Windows with a Store has this one. Without it, there is nothing to test.
func TestIconsOfStoreApps(t *testing.T) {
	if icon := Icon(StorePlace + "nothing_0000000000000!x"); icon != "" {
		t.Error("an app that is not there has an icon")
	}
	t.Logf("the settings have an icon of %d bytes", len(Icon(StorePlace+"windows.immersivecontrolpanel_cw5n1h2txyewy!microsoft.windows.immersivecontrolpanel")))
}
