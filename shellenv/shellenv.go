// Package shellenv makes a POSIX sh reachable on Windows.
//
// provenance runs spec commands, the pre_push_command and shared-repo syncs
// through `sh -c`, and a spec's run_command is written in POSIX shell syntax
// (grep -q, &&, {{path}} substitution). On Windows the only sh most machines
// have is the one Git for Windows ships, and its directory (Git\usr\bin) is not
// on PATH outside Git Bash. Git itself puts that directory first on PATH when it
// runs hooks, so a command behaves the same in a hook and at the prompt only if
// provenance does the same.
//
// The decision: when sh is not already on PATH, find Git for Windows' usr\bin
// and put it first on this process's PATH, so every `sh -c` (and the tar, grep,
// find and vi that scripts and the editor fallback expect) resolves to Git's.
// There is no cmd.exe fallback: run_command is POSIX shell, and running it
// through cmd /c would change its meaning silently instead of failing.
package shellenv

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Env is what Find reads, so it can be tested without a Windows machine.
type Env struct {
	// LookPath reports where a program is on PATH (exec.LookPath).
	LookPath func(string) (string, error)
	// GitExecPath returns the output of `git --exec-path`.
	GitExecPath func() (string, error)
	// Getenv reads an environment variable (os.Getenv).
	Getenv func(string) string
	// IsFile reports whether path is an existing regular file.
	IsFile func(string) bool
}

// shNames are the file names a Git for Windows sh has, in order of preference.
var shNames = []string{"sh.exe", "sh"}

// Find returns the directory holding Git for Windows' sh, or "" when sh is
// already on PATH or no Git for Windows install is found. Candidates, in order:
// the install `git --exec-path` reports (<root>\mingw64\libexec\git-core or
// <root>\clangarm64\libexec\git-core), the install that git on PATH belongs to
// (<root>\cmd\git.exe, <root>\bin\git.exe or <root>\mingw64\bin\git.exe), then
// Git under %ProgramFiles%, %ProgramW6432%, %ProgramFiles(x86)% and
// %LOCALAPPDATA%\Programs.
func Find(e Env) string {
	if _, err := e.LookPath("sh"); err == nil {
		return ""
	}
	var roots []string
	if e.GitExecPath != nil {
		if p, err := e.GitExecPath(); err == nil {
			p = strings.TrimSpace(p)
			if p != "" {
				// <root>/<mingw64|clangarm64>/libexec/git-core
				roots = append(roots, filepath.Dir(filepath.Dir(filepath.Dir(filepath.Clean(p)))))
			}
		}
	}
	if git, err := e.LookPath("git"); err == nil {
		dir := filepath.Dir(git) // <root>\cmd, <root>\bin or <root>\mingw64\bin
		roots = append(roots, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir)))
	}
	for _, v := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)"} {
		if base := e.Getenv(v); base != "" {
			roots = append(roots, filepath.Join(base, "Git"))
		}
	}
	if base := e.Getenv("LOCALAPPDATA"); base != "" {
		roots = append(roots, filepath.Join(base, "Programs", "Git"))
	}
	for _, root := range roots {
		dir := filepath.Join(root, "usr", "bin")
		for _, name := range shNames {
			if e.IsFile(filepath.Join(dir, name)) {
				return dir
			}
		}
	}
	return ""
}

// Prepend returns path with dir first, using the OS list separator. A path
// that already lists dir is returned unchanged.
func Prepend(path, dir string) string {
	if dir == "" {
		return path
	}
	for _, p := range filepath.SplitList(path) {
		if strings.EqualFold(filepath.Clean(p), filepath.Clean(dir)) {
			return path
		}
	}
	if path == "" {
		return dir
	}
	return dir + string(os.PathListSeparator) + path
}

// Ensure puts Git for Windows' usr\bin first on PATH when sh is missing. It
// does nothing on other systems, and nothing when sh is already reachable or
// no Git for Windows is found (the `sh -c` callers then report sh missing).
func Ensure() {
	if runtime.GOOS != "windows" {
		return
	}
	dir := Find(Env{
		LookPath: exec.LookPath,
		GitExecPath: func() (string, error) {
			out, err := exec.Command("git", "--exec-path").Output()
			return string(out), err
		},
		Getenv: os.Getenv,
		IsFile: isFile,
	})
	if dir != "" {
		os.Setenv("PATH", Prepend(os.Getenv("PATH"), dir))
	}
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
