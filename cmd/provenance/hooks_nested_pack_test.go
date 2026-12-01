package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// nestedGit runs git on a fixture repository with every GIT_* variable
// cleared and a private HOME, after checking that dir is its own top level.
func nestedGit(t *testing.T, home, dir string, args ...string) string {
	t.Helper()
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "HOME=") {
			env = append(env, kv)
		}
	}
	env = append(env, "HOME="+home, "GIT_CONFIG_GLOBAL="+filepath.Join(home, ".gitconfig"))
	if args[0] != "init" {
		top := exec.Command("git", "-C", dir, "rev-parse", "--show-toplevel")
		top.Env = env
		out, err := top.Output()
		if err != nil {
			t.Fatalf("rev-parse in %s: %v", dir, err)
		}
		want, _ := filepath.EvalSymlinks(dir)
		if got, _ := filepath.EvalSymlinks(strings.TrimSpace(string(out))); got != want {
			t.Fatalf("%s is not a repository top level (got %s)", dir, got)
		}
	}
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Env = env
	res, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, res)
	}
	return string(res)
}

// nestedProv runs the built provenance binary in dir with no GIT_* variables
// and the hook's PROVENANCE set, so any hook it triggers runs for real.
func nestedProv(t *testing.T, bin, home, dir string, args ...string) (string, error) {
	t.Helper()
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") && !strings.HasPrefix(kv, "HOME=") && !strings.HasPrefix(kv, "PROVENANCE=") {
			env = append(env, kv)
		}
	}
	env = append(env, "HOME="+home, "GIT_CONFIG_GLOBAL="+filepath.Join(home, ".gitconfig"), "PROVENANCE="+bin)
	c := exec.Command(bin, args...)
	c.Dir = dir
	c.Env = env
	out, err := c.CombinedOutput()
	return string(out), err
}

// A pack whose config sits in a subdirectory must be able to open a record
// through the CLI's own auto-commit while the commit-msg hook is installed,
// in a primary checkout and in a linked worktree (where git exports GIT_DIR
// to the hook without GIT_WORK_TREE).
func TestNestedPackAutoCommitThroughHook(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "provenance")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(os.Environ(), "GOFLAGS=-modcacherw")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, mode := range []string{"primary", "worktree"} {
		t.Run(mode, func(t *testing.T) {
			tmp, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			home := filepath.Join(tmp, "home")
			writeFile(t, filepath.Join(home, ".gitconfig"), "[user]\n\temail = t@example.com\n\tname = T\n")
			main := filepath.Join(tmp, "main")
			if err := os.MkdirAll(main, 0o755); err != nil {
				t.Fatal(err)
			}
			nestedGit(t, home, main, "init", "-q")
			nestedGit(t, home, main, "commit", "-q", "--allow-empty", "-m", "init")
			root := main
			if mode == "worktree" {
				root = filepath.Join(tmp, "wt")
				nestedGit(t, home, main, "worktree", "add", "-q", root, "-b", "wt")
			}
			pack := filepath.Join(root, "packages", "foo")
			writeFile(t, filepath.Join(pack, ".provenance.yml"), "dir: .provenance\ncommit_on_status_change: true\n")
			writeFile(t, filepath.Join(pack, "foo.go"), "package foo\n")
			if out, err := nestedProv(t, bin, home, pack, "-c", ".provenance.yml", "hooks", "install"); err != nil {
				t.Fatalf("hooks install: %v\n%s", err, out)
			}
			nestedGit(t, home, root, "add", "-A")
			nestedGit(t, home, root, "commit", "-q", "-m", "config")

			out, err := nestedProv(t, bin, home, pack, "-c", ".provenance.yml", "create", "--no-edit", "--type", "blueprint", "--title", "t", "--intent", "i", "--scope", "foo.go")
			if err != nil {
				t.Fatalf("create: %v\n%s", err, out)
			}
			id := regexp.MustCompile(`prov-\d+-[0-9a-f]+`).FindString(out)
			if id == "" {
				t.Fatalf("no record id in:\n%s", out)
			}
			if out, err := nestedProv(t, bin, home, pack, "-c", ".provenance.yml", "open", "--record", id); err != nil {
				t.Fatalf("open was rejected by the commit-msg hook:\n%s", out)
			}
			if got := nestedGit(t, home, root, "log", "-1", "--format=%s"); !strings.Contains(got, id) {
				t.Fatalf("no auto-commit for %s: %q", id, got)
			}

			// The hook must still enforce: a file outside the record's scope
			// is refused, not waved through.
			writeFile(t, filepath.Join(pack, "other.go"), "package foo\n")
			nestedGit(t, home, root, "add", "-A")
			hook := exec.Command("git", "-C", root, "commit", "-q", "-m", "Other ["+id+"@1]")
			hook.Env = append(os.Environ(), "HOME="+home, "GIT_CONFIG_GLOBAL="+filepath.Join(home, ".gitconfig"), "PROVENANCE="+bin)
			hook.Env = filterGitEnv(hook.Env)
			if res, err := hook.CombinedOutput(); err == nil {
				t.Fatalf("an out-of-scope file in the nested pack was accepted:\n%s", res)
			}
		})
	}
}

// filterGitEnv drops inherited GIT_* variables except the config pair set by
// the caller after them (they are re-added last).
func filterGitEnv(env []string) []string {
	var out, keep []string
	for _, kv := range env {
		switch {
		case strings.HasPrefix(kv, "GIT_CONFIG_GLOBAL="):
			keep = append(keep, kv)
		case strings.HasPrefix(kv, "GIT_"):
		default:
			out = append(out, kv)
		}
	}
	return append(out, keep...)
}
