package auth

import (
	"io/fs"
	"runtime"
	"testing"
)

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
