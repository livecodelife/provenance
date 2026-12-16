package main

import "testing"

// withUmask skips the test: Windows has no umask, and its file modes carry
// only the read-only bit, so a test about permission bits does not apply.
func withUmask(t *testing.T, mask int) {
	t.Helper()
	t.Skip("no umask on Windows")
}
