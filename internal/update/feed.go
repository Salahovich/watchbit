// Package update checks a signed release feed, downloads verified installers, and launches them.
package update

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
)

const maxInstallerBytes = 200 << 20

// Release is the signed metadata for the newest version of Watchbit.
type Release struct {
	Version string   `json:"version"`
	URL     string   `json:"url"`
	Size    int64    `json:"size"`
	SHA256  string   `json:"sha256"`
	Notes   []string `json:"notes"`
}

// Envelope wraps the exact serialized Release JSON and its Ed25519 signature.
type Envelope struct {
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
}

var (
	errInvalidFeed = errors.New("The update information is not valid.")
	errBadChecksum = errors.New("The downloaded update did not match its checksum.")
)

// SignEnvelope serializes release and signs the exact UTF-8 payload bytes with priv.
func SignEnvelope(release Release, priv ed25519.PrivateKey) ([]byte, error) {
	if release.Notes == nil {
		release.Notes = []string{}
	}
	raw, err := json.Marshal(release)
	if err != nil {
		return nil, err
	}
	sig := ed25519.Sign(priv, raw)
	env := Envelope{
		Payload:   string(raw),
		Signature: base64.StdEncoding.EncodeToString(sig),
	}
	return json.MarshalIndent(env, "", "  ")
}

// VerifyFeed checks the Ed25519 signature over the exact payload and validates every field.
func VerifyFeed(data []byte, pub ed25519.PublicKey) (Release, error) {
	if len(pub) != ed25519.PublicKeySize {
		return Release{}, errInvalidFeed
	}
	var env Envelope
	if err := json.Unmarshal(data, &env); err != nil || env.Payload == "" || env.Signature == "" {
		return Release{}, errInvalidFeed
	}
	sig, err := base64.StdEncoding.DecodeString(env.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Release{}, errInvalidFeed
	}
	if !ed25519.Verify(pub, []byte(env.Payload), sig) {
		return Release{}, errInvalidFeed
	}
	var rel Release
	if err := json.Unmarshal([]byte(env.Payload), &rel); err != nil {
		return Release{}, errInvalidFeed
	}
	if _, ok := ParseSemver(rel.Version); !ok {
		return Release{}, errInvalidFeed
	}
	parsed, err := url.Parse(rel.URL)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return Release{}, errInvalidFeed
	}
	if rel.Size <= 0 || rel.Size > maxInstallerBytes || !validSHA256(rel.SHA256) {
		return Release{}, errInvalidFeed
	}
	rel.SHA256 = strings.ToLower(rel.SHA256)
	if rel.Notes == nil {
		rel.Notes = []string{}
	}
	return rel, nil
}

// ParseSemver parses major.minor.patch (with an optional leading v).
func ParseSemver(text string) ([3]int, bool) {
	text = strings.TrimPrefix(strings.TrimSpace(text), "v")
	parts := strings.Split(text, ".")
	if len(parts) != 3 {
		return [3]int{}, false
	}
	var out [3]int
	for i, part := range parts {
		if part == "" {
			return [3]int{}, false
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return [3]int{}, false
		}
		out[i] = n
	}
	return out, true
}

// Newer reports whether candidate is a strictly newer semver than current.
func Newer(candidate, current string) bool {
	a, okA := ParseSemver(candidate)
	b, okB := ParseSemver(current)
	if !okA || !okB {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

// ParseChangelog returns the "- " bullet points from the "## <version>" section of text.
func ParseChangelog(text, version string) []string {
	want := strings.TrimPrefix(strings.TrimSpace(version), "v")
	notes := []string{}
	inside := false
	for _, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "## ") {
			heading := strings.TrimPrefix(strings.TrimSpace(strings.TrimPrefix(line, "## ")), "v")
			heading, _, _ = strings.Cut(heading, " ")
			if inside {
				break
			}
			inside = heading == want
			continue
		}
		if inside && strings.HasPrefix(line, "- ") {
			if item := strings.TrimSpace(strings.TrimPrefix(line, "- ")); item != "" {
				notes = append(notes, item)
			}
		}
	}
	return notes
}

// VerifyFileSHA256 checks that path exists and matches the expected lowercase hex SHA-256 digest.
func VerifyFileSHA256(path, want string) error {
	if !validSHA256(want) {
		return errBadChecksum
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(sum.Sum(nil)), want) {
		return errBadChecksum
	}
	return nil
}

func validSHA256(s string) bool {
	if len(s) != 64 {
		return false
	}
	_, err := hex.DecodeString(s)
	return err == nil
}
