package update

import (
	"crypto/ed25519"
	"encoding/base64"
)

// FeedURL is the fixed HTTPS location of the signed release feed.
const FeedURL = "https://github.com/Salahovich/watchbit/releases/latest/download/latest.json"

// publicKeyBase64 is the Ed25519 public key used to verify latest.json.
const publicKeyBase64 = "yHrRd5vgT/cpI72fqNhiFE3X1HmD3y6M8F0zkgs+86Q="

// PublicKey returns the embedded Ed25519 public key.
func PublicKey() ed25519.PublicKey {
	raw, err := base64.StdEncoding.DecodeString(publicKeyBase64)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		panic("invalid embedded update public key")
	}
	return ed25519.PublicKey(raw)
}
