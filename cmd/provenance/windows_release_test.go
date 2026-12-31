package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestGoreleaserBuildsWindowsZips(t *testing.T) {
	cfg := repoFile(t, ".goreleaser.yml")
	for _, want := range []string{"- windows", "format_overrides:", "goos: windows", "- zip"} {
		if !strings.Contains(cfg, want) {
			t.Errorf(".goreleaser.yml lacks %q", want)
		}
	}
	// Every other target keeps its tar.gz, which install.sh unpacks.
	if !strings.Contains(cfg, "- tar.gz") {
		t.Error(".goreleaser.yml no longer builds tar.gz archives")
	}
}

// fakeWindowsRelease lays out a release holding provenance_9.9.9_windows_amd64.zip
// with provenance.exe inside, as a file:// releases URL.
func fakeWindowsRelease(t *testing.T, exe []byte) string {
	t.Helper()
	dir := t.TempDir()
	rel := filepath.Join(dir, "download", "v9.9.9")
	if err := os.MkdirAll(rel, 0o755); err != nil {
		t.Fatal(err)
	}
	name := "provenance_9.9.9_windows_amd64.zip"
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("provenance.exe")
	if err != nil {
		t.Fatal(err)
	}
	w.Write(exe)
	zw.Close()
	writeFile(t, filepath.Join(rel, name), buf.String())
	writeFile(t, filepath.Join(rel, "checksums.txt"), fmt.Sprintf("%x  %s\n", sha256.Sum256(buf.Bytes()), name))
	return "file://" + dir
}

// install.sh under Git Bash sees `uname -s` = MINGW64_NT-…: it installs the
// Windows zip's provenance.exe instead of falling back to a source build.
func TestInstallScriptInstallsTheWindowsZipUnderGitBash(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fakes uname with a POSIX shim")
	}
	for _, tool := range []string{"sh", "curl", "unzip"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not found", tool)
		}
	}
	shim := t.TempDir()
	writeFile(t, filepath.Join(shim, "uname"), "#!/bin/sh\ncase \"$1\" in -s) echo MINGW64_NT-10.0-19045 ;; -m) echo x86_64 ;; *) echo MINGW64_NT ;; esac\n")
	if err := os.Chmod(filepath.Join(shim, "uname"), 0o755); err != nil {
		t.Fatal(err)
	}
	exe := []byte("MZ not really a Windows binary\n")
	bindir := filepath.Join(t.TempDir(), "bin")
	c := exec.Command("sh", filepath.Join("..", "..", "install.sh"))
	c.Env = append(os.Environ(),
		"PATH="+shim+string(os.PathListSeparator)+os.Getenv("PATH"),
		"PROVENANCE_RELEASES_URL="+fakeWindowsRelease(t, exe),
		"PROVENANCE_BIN_DIR="+bindir,
		"PROVENANCE_VERSION=9.9.9",
	)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("install failed: %v\n%s", err, out)
	}
	got, err := os.ReadFile(filepath.Join(bindir, "provenance.exe"))
	if err != nil || !bytes.Equal(got, exe) {
		t.Fatalf("provenance.exe not installed intact (%v)\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(bindir, "provenance")); err == nil {
		t.Error("a Windows install also wrote a provenance without .exe")
	}
}

// PowerShell is not available on the Linux runners, so install.ps1 is checked
// for the properties that matter instead of being run.
func TestInstallPS1(t *testing.T) {
	ps := repoFile(t, "install.ps1")
	for _, want := range []string{
		// Same knobs as install.sh.
		"PROVENANCE_VERSION", "PROVENANCE_BIN_DIR", "PROVENANCE_REF", "PROVENANCE_RELEASES_URL",
		// The asset goreleaser publishes, verified against checksums.txt.
		`provenance_${version}_windows_${arch}.zip`, "checksums.txt", "Get-FileHash -Algorithm SHA256",
		"'AMD64'", "'ARM64'", "provenance.exe",
		// Replaces the binary in one move, and never edits PATH itself.
		"Move-Item", "is not on your PATH",
	} {
		if !strings.Contains(ps, want) {
			t.Errorf("install.ps1 lacks %q", want)
		}
	}
	code := regexp.MustCompile(`(?m)^\s*#.*$`).ReplaceAllString(ps, "")
	// Piped to iex, an exit would close the caller's window.
	if regexp.MustCompile(`(?i)\bexit\b`).MatchString(code) {
		t.Error("install.ps1 calls exit; it must throw instead")
	}
	if strings.Contains(code, "SetEnvironmentVariable('Path'") && !strings.Contains(code, "Write-Host \"    [Environment]::SetEnvironmentVariable('Path'") {
		t.Error("install.ps1 edits PATH instead of printing how to")
	}
	// A here-string ends with '@ at the start of a line, or PowerShell reads on.
	if strings.Count(ps, "@'\n") != strings.Count(ps, "\n'@") {
		t.Error("install.ps1 has a here-string whose '@ is not at the start of a line")
	}
	// It must stay ASCII with LF endings so Windows PowerShell 5.1 reads it the
	// same however it is downloaded.
	for i, r := range ps {
		if r > 0x7e || (r < 0x20 && r != '\n' && r != '\t') {
			t.Fatalf("install.ps1 has byte %q at %d", r, i)
		}
	}
	// The pinned source ref is the one install.sh falls back to.
	sh := repoFile(t, "install.sh")
	ref := regexp.MustCompile(`DEFAULT_REF=([0-9a-f]{40})`).FindStringSubmatch(sh)
	if ref == nil || !strings.Contains(ps, "'"+ref[1]+"'") {
		t.Error("install.ps1 and install.sh fall back to different source refs")
	}
}
