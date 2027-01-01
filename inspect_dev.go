//go:build !production

package main

import (
	"os"

	"github.com/Salahovich/watchbit/internal/elevate"
)

// Tests cannot answer the question of Windows. With this, the other Watchbit gets no more rights.
func init() {
	if os.Getenv("WATCHBIT_SAME_RIGHTS") != "" {
		elevate.Verb = "open"
	}
}

// browserArguments lets a build for development be looked into: WATCHBIT_INSPECT is a port for the tools of a browser.
func browserArguments() []string {
	if port := os.Getenv("WATCHBIT_INSPECT"); port != "" {
		return []string{"--remote-debugging-port=" + port}
	}
	return nil
}
