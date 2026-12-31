//go:build !windows

package auth

import "os"

// renameFile is os.Rename: outside Windows a rename replaces a file that
// another process has open.
func renameFile(from, to string) error {
	return os.Rename(from, to)
}

// readFile is os.ReadFile: outside Windows a read does not race a rename.
func readFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}
