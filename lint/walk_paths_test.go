package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The walked file list is matched against "/"-separated scope patterns, so it
// must hold "/"-separated paths on every system (on Windows the walk yields
// "\"). On Linux and macOS this pins the contract; the Windows CI job exercises
// the separator conversion itself.
func TestWalkedFilesAreSlashSeparatedRepoPaths(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "src", "pkg", "a.go")
	if err := os.MkdirAll(filepath.Dir(nested), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(nested, []byte("package pkg\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	l := &linter{opts: Options{Root: root}}
	files := l.fileNames()
	if len(files) != 1 || files[0] != "src/pkg/a.go" {
		t.Fatalf("fileNames() = %q, want [\"src/pkg/a.go\"]", files)
	}
	for _, f := range files {
		if strings.Contains(f, `\`) {
			t.Errorf("walked path %q holds a backslash", f)
		}
	}
}
