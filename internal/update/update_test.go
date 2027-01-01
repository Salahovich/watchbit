package update

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSemverAndChangelog(t *testing.T) {
	if !Newer("0.4.0", "0.3.0") || !Newer("1.0.0", "0.9.9") || !Newer("0.3.1", "0.3.0") {
		t.Fatal("expected newer semver to be detected")
	}
	if Newer("0.3.0", "0.3.0") || Newer("0.2.9", "0.3.0") || Newer("bad", "0.3.0") {
		t.Fatal("expected equal, older, or invalid semver to return false")
	}
	log := "# Changelog\n\n## 0.4.0\n\n- Check for updates automatically.\n- Signed feed.\n\n## 0.3.0\n\n- Windows installer.\n"
	got := ParseChangelog(log, "0.4.0")
	want := []string{"Check for updates automatically.", "Signed feed."}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseChangelog got %v, want %v", got, want)
	}
}

func TestVerifyFeed(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("installer-bytes"))
	rel := Release{
		Version: "0.4.0",
		URL:     "https://example.com/Watchbit-0.4.0-windows-amd64-setup.exe",
		Size:    15,
		SHA256:  hex.EncodeToString(sum[:]),
		Notes:   []string{"One fix."},
	}
	signed, err := SignEnvelope(rel, priv)
	if err != nil {
		t.Fatal(err)
	}
	got, err := VerifyFeed(signed, pub)
	if err != nil {
		t.Fatalf("VerifyFeed failed on valid feed: %v", err)
	}
	if got.Version != "0.4.0" || len(got.Notes) != 1 {
		t.Fatalf("unexpected release: %+v", got)
	}

	// Tampered payload must fail.
	tampered := append([]byte{}, signed...)
	for i := range tampered {
		if tampered[i] == '4' {
			tampered[i] = '5'
			break
		}
	}
	if _, err := VerifyFeed(tampered, pub); err == nil {
		t.Fatal("expected tampered feed to be rejected")
	}

	// Non-HTTPS URL must fail even when signed.
	rel.URL = "http://example.com/setup.exe"
	badURL, err := SignEnvelope(rel, priv)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VerifyFeed(badURL, pub); err == nil {
		t.Fatal("expected non-HTTPS URL to be rejected")
	}
}

func TestUpdaterCheckDownloadAndVerify(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte("pretend-nsis-installer-binary-content")
	sum := sha256.Sum256(payload)
	hexSum := hex.EncodeToString(sum[:])

	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest.json":
			rel := Release{
				Version: "0.4.0",
				URL:     srv.URL + "/setup.exe",
				Size:    int64(len(payload)),
				SHA256:  hexSum,
				Notes:   []string{"Faster startup."},
			}
			out, _ := SignEnvelope(rel, priv)
			w.Write(out)
		case "/setup.exe":
			w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	binDir := filepath.Join(dir, "app")
	if err := os.MkdirAll(binDir, 0o700); err != nil {
		t.Fatal(err)
	}
	program := filepath.Join(binDir, "watchbit.exe")
	if err := os.WriteFile(filepath.Join(binDir, uninstallerName), []byte("u"), 0o600); err != nil {
		t.Fatal(err)
	}

	readyVersion := ""
	u := New(Config{
		Current:   "0.3.0",
		Program:   program,
		Dir:       filepath.Join(dir, "update"),
		FeedURL:   srv.URL + "/latest.json",
		PublicKey: pub,
		Client:    srv.Client(),
		OnReady:   func(v string) { readyVersion = v },
	})
	if !u.Status().Possible {
		t.Fatal("expected Possible=true when uninstaller exists beside binary")
	}
	u.Check(context.Background(), true)
	st := u.Status()
	if !st.Ready || st.Version != "0.4.0" || st.Problem != "" || readyVersion != "0.4.0" {
		t.Fatalf("unexpected status after download: %+v (readyVersion=%q)", st, readyVersion)
	}
	if !u.Ready() {
		t.Fatal("expected Ready()=true")
	}
}
