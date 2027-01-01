// Command signfeed builds and signs latest.json from CHANGELOG.md and the Windows installer,
// and optionally writes the matching release notes bullets for GitHub Releases.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Salahovich/watchbit/internal/update"
)

func main() {
	version := flag.String("version", "", "semver version (e.g. 0.4.0)")
	installer := flag.String("installer", "", "path to the Windows setup executable")
	url := flag.String("url", "", "HTTPS download URL of the installer")
	changelog := flag.String("changelog", "CHANGELOG.md", "path to CHANGELOG.md")
	out := flag.String("out", "latest.json", "output path for signed latest.json")
	notesOut := flag.String("notes-out", "", "optional output path for Markdown bullet notes")
	flag.Parse()

	if *version == "" || *installer == "" || *url == "" {
		fail("signfeed requires -version, -installer and -url")
	}
	priv, err := parseKey(os.Getenv("UPDATE_SIGNING_KEY"))
	if err != nil {
		fail(err.Error())
	}
	size, sum, err := hashFile(*installer)
	if err != nil {
		fail(err.Error())
	}
	rawLog, err := os.ReadFile(*changelog)
	if err != nil {
		fail(err.Error())
	}
	notes := update.ParseChangelog(string(rawLog), *version)
	rel := update.Release{
		Version: strings.TrimPrefix(*version, "v"),
		URL:     *url,
		Size:    size,
		SHA256:  sum,
		Notes:   notes,
	}
	signed, err := update.SignEnvelope(rel, priv)
	if err != nil {
		fail(err.Error())
	}
	// Verify against the public key embedded in Watchbit before publishing.
	if _, err := update.VerifyFeed(signed, update.PublicKey()); err != nil {
		fail("signed feed failed verification against embedded public key: " + err.Error())
	}
	if err := os.WriteFile(*out, append(signed, '\n'), 0o644); err != nil {
		fail(err.Error())
	}
	if *notesOut != "" {
		var b strings.Builder
		for _, item := range notes {
			b.WriteString("- ")
			b.WriteString(item)
			b.WriteByte('\n')
		}
		if err := os.WriteFile(*notesOut, []byte(b.String()), 0o644); err != nil {
			fail(err.Error())
		}
	}
	fmt.Printf("signed %s for v%s (%d notes, %d bytes)\n", *out, rel.Version, len(notes), size)
}

func parseKey(encoded string) (ed25519.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("invalid UPDATE_SIGNING_KEY base64: %w", err)
	}
	switch len(raw) {
	case ed25519.SeedSize:
		return ed25519.NewKeyFromSeed(raw), nil
	case ed25519.PrivateKeySize:
		return ed25519.PrivateKey(raw), nil
	default:
		return nil, fmt.Errorf("UPDATE_SIGNING_KEY must be 32-byte seed or 64-byte key (got %d bytes)", len(raw))
	}
}

func hashFile(path string) (int64, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer file.Close()
	sum := sha256.New()
	n, err := io.Copy(sum, file)
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(sum.Sum(nil)), nil
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "signfeed:", msg)
	os.Exit(1)
}
