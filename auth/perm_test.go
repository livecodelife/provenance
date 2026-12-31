package auth

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestFileStoreLoadModeRuleByOS checks FileStore.Load against a credential file
// whose mode lets other users read it: refused outside Windows, accepted on
// Windows, where Go reports synthesized bits (0666) for every writable file.
func TestFileStoreLoadModeRuleByOS(t *testing.T) {
	s := FileStore{Path: filepath.Join(t.TempDir(), "d", "credentials")}
	if err := s.Save(&Credential{Server: "https://x", RefreshToken: "R"}); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(s.Path, 0o644); err != nil {
		t.Fatal(err)
	}
	c, src, err := s.Load()
	if runtime.GOOS == "windows" {
		if err != nil || c == nil || c.RefreshToken != "R" || src != SourceFile {
			t.Fatalf("Windows load = %+v %v %v, want the saved credential from the file", c, src, err)
		}
		return
	}
	if err == nil {
		t.Fatalf("a 0644 credential file must be refused outside Windows, got %+v", c)
	}
}

func TestPermissionsTooOpen(t *testing.T) {
	cases := []struct {
		perm fs.FileMode
		open bool // the answer outside Windows
	}{
		{0o600, false},
		{0o400, false},
		{0o700, false},
		{0o640, true},
		{0o604, true},
		{0o644, true},
		{0o666, true},
		{0o777, true},
	}
	for _, c := range cases {
		want := c.open && runtime.GOOS != "windows"
		if got := permissionsTooOpen(c.perm); got != want {
			t.Errorf("permissionsTooOpen(%04o) on %s = %v, want %v", c.perm, runtime.GOOS, got, want)
		}
	}
}
