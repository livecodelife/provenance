package shellenv

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// install lays out a Git for Windows tree under root with usr/bin/sh.exe and
// returns root.
func install(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "Git")
	for _, d := range []string{"usr/bin", "cmd", "mingw64/libexec/git-core"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(d)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"usr/bin/sh.exe", "cmd/git.exe"} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(f)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func env(path map[string]string, execPath string, vars map[string]string) Env {
	return Env{
		LookPath: func(name string) (string, error) {
			if p, ok := path[name]; ok {
				return p, nil
			}
			return "", errors.New("not found")
		},
		GitExecPath: func() (string, error) {
			if execPath == "" {
				return "", errors.New("no git")
			}
			return execPath + "\n", nil
		},
		Getenv: func(k string) string { return vars[k] },
		IsFile: isFile,
	}
}

func TestFindLeavesPATHAloneWhenShIsThere(t *testing.T) {
	root := install(t)
	got := Find(env(map[string]string{"sh": "/bin/sh"}, filepath.Join(root, "mingw64", "libexec", "git-core"), nil))
	if got != "" {
		t.Fatalf("Find = %q, want \"\" when sh is on PATH", got)
	}
}

func TestFindUsesGitExecPath(t *testing.T) {
	root := install(t)
	got := Find(env(nil, filepath.Join(root, "mingw64", "libexec", "git-core"), nil))
	if want := filepath.Join(root, "usr", "bin"); got != want {
		t.Fatalf("Find = %q, want %q", got, want)
	}
}

func TestFindUsesGitOnPATH(t *testing.T) {
	root := install(t)
	got := Find(env(map[string]string{"git": filepath.Join(root, "cmd", "git.exe")}, "", nil))
	if want := filepath.Join(root, "usr", "bin"); got != want {
		t.Fatalf("Find = %q, want %q", got, want)
	}
}

func TestFindUsesProgramFiles(t *testing.T) {
	root := install(t)
	got := Find(env(nil, "", map[string]string{"ProgramFiles": filepath.Dir(root)}))
	if want := filepath.Join(root, "usr", "bin"); got != want {
		t.Fatalf("Find = %q, want %q", got, want)
	}
}

func TestFindReturnsNothingWithoutGit(t *testing.T) {
	if got := Find(env(nil, "", map[string]string{"ProgramFiles": t.TempDir()})); got != "" {
		t.Fatalf("Find = %q, want \"\"", got)
	}
}

func TestPrepend(t *testing.T) {
	sep := string(os.PathListSeparator)
	if got := Prepend("a"+sep+"b", "c"); got != "c"+sep+"a"+sep+"b" {
		t.Errorf("Prepend = %q", got)
	}
	if got := Prepend("a"+sep+"c", "c"); got != "a"+sep+"c" {
		t.Errorf("Prepend duplicated an entry: %q", got)
	}
	if got := Prepend("", "c"); got != "c" {
		t.Errorf("Prepend on empty PATH = %q", got)
	}
	if got := Prepend("a", ""); got != "a" {
		t.Errorf("Prepend with no dir = %q", got)
	}
}
