package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/livecodelife/provenance/version"
)

// withBuildVars sets version.Commit and version.Date for one test.
func withBuildVars(t *testing.T, commit, date string) {
	t.Helper()
	oldCommit, oldDate := version.Commit, version.Date
	version.Commit, version.Date = commit, date
	t.Cleanup(func() { version.Commit, version.Date = oldCommit, oldDate })
}

func quoted(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestVersionBuildDefaultIsOneLine(t *testing.T) {
	withBuildVars(t, "0123456789abcdef0123", "2026-12-01T10:00:00Z")
	if got := mustRun(t, "version"); got != version.Version+"\n" {
		t.Fatalf("version printed %q, want %q", got, version.Version+"\n")
	}
}

func TestVersionBuildSecondLine(t *testing.T) {
	cases := []struct {
		name, commit, date, want string
	}{
		{"long commit is cut to 12", "0123456789abcdef0123", "2026-12-01T10:00:00Z", "build 0123456789ab 2026-12-01T10:00:00Z"},
		{"exactly 12", "0123456789ab", "2026-12-01T10:00:00Z", "build 0123456789ab 2026-12-01T10:00:00Z"},
		{"short commit is kept whole", "abc123", "2026-12-01T10:00:00Z", "build abc123 2026-12-01T10:00:00Z"},
		{"dirty keeps the suffix after 12", "0123456789abcdef0123-dirty", "2026-12-01T10:00:00Z", "build 0123456789ab-dirty 2026-12-01T10:00:00Z"},
		{"short dirty", "abc-dirty", "2026-12-01T10:00:00Z", "build abc-dirty 2026-12-01T10:00:00Z"},
		{"unknown commit", "unknown", "unknown", "build unknown unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			withBuildVars(t, c.commit, c.date)
			out := mustRun(t, "version", "--build")
			if want := version.Version + "\n" + c.want + "\n"; out != want {
				t.Fatalf("version --build printed %q, want %q", out, want)
			}
		})
	}
}

func TestVersionBuildJSON(t *testing.T) {
	commit, date := "0123456789abcdef0123456789abcdef01234567-dirty", "2026-12-01T10:00:00Z"
	withBuildVars(t, commit, date)
	want := `{"version":` + quoted(t, version.Version) + `,"commit":` + quoted(t, commit) + `,"date":` + quoted(t, date) + "}\n"
	for _, args := range [][]string{{"version", "--json"}, {"version", "--json", "--build"}, {"version", "--build", "--json"}} {
		out := mustRun(t, args...)
		if out != want {
			t.Errorf("%v printed %q, want %q", args, out, want)
		}
		if strings.Count(out, "\n") != 1 {
			t.Errorf("%v printed more than one line: %q", args, out)
		}
		if !strings.Contains(out, commit) {
			t.Errorf("%v: the commit must not be abbreviated: %q", args, out)
		}
	}
}

func TestVersionBuildJSONKeyOrder(t *testing.T) {
	withBuildVars(t, "abc", "2026-12-01")
	out := mustRun(t, "version", "--json")
	iv, ic, id := strings.Index(out, `"version"`), strings.Index(out, `"commit"`), strings.Index(out, `"date"`)
	if !(iv >= 0 && iv < ic && ic < id) {
		t.Fatalf("keys must be version, commit, date in that order: %q", out)
	}
	var obj map[string]string
	if err := json.Unmarshal([]byte(out), &obj); err != nil || len(obj) != 3 {
		t.Fatalf("not one object of three keys (%v): %q", err, out)
	}
}

func TestVersionBuildRunVersionWritesToTheWriter(t *testing.T) {
	withBuildVars(t, "0123456789abcdef", "2026-12-01")
	cmd := newVersionCmd()
	if err := cmd.Flags().Set("build", "true"); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := runVersion(&buf, cmd, nil); err != nil {
		t.Fatal(err)
	}
	if want := version.Version + "\nbuild 0123456789ab 2026-12-01\n"; buf.String() != want {
		t.Fatalf("runVersion wrote %q, want %q", buf.String(), want)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, os.ErrClosed }

func TestVersionBuildRunVersionReturnsTheWriteError(t *testing.T) {
	for _, flag := range []string{"", "build", "json"} {
		cmd := newVersionCmd()
		if flag != "" {
			if err := cmd.Flags().Set(flag, "true"); err != nil {
				t.Fatal(err)
			}
		}
		if err := runVersion(failingWriter{}, cmd, nil); err == nil {
			t.Errorf("flag %q: the write error was swallowed", flag)
		}
	}
}

func TestVersionBuildCommandShape(t *testing.T) {
	cmd := newVersionCmd()
	if cmd.Use != "version" || cmd.Short != "Print the provenance version" {
		t.Fatalf("Use = %q, Short = %q", cmd.Use, cmd.Short)
	}
	build, jsonFlag := cmd.Flags().Lookup("build"), cmd.Flags().Lookup("json")
	if build == nil || jsonFlag == nil {
		t.Fatal("the command needs the flags --build and --json")
	}
	if build.Value.Type() != "bool" || build.DefValue != "false" || !strings.Contains(build.Usage, "build id") {
		t.Errorf("--build: type %s, default %s, usage %q", build.Value.Type(), build.DefValue, build.Usage)
	}
	if jsonFlag.Value.Type() != "bool" || jsonFlag.DefValue != "false" || !strings.Contains(jsonFlag.Usage, "JSON") || !strings.Contains(jsonFlag.Usage, "build id") {
		t.Errorf("--json: type %s, default %s, usage %q", jsonFlag.Value.Type(), jsonFlag.DefValue, jsonFlag.Usage)
	}
	if _, err := run(t, "version", "extra"); err == nil {
		t.Error("version takes no positional argument")
	}
}

// TestVersionBuildLinkTimeValues builds the program with -ldflags and runs it:
// the link-time values are the build id, with no version control stamp needed.
func TestVersionBuildLinkTimeValues(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the program")
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go tool on PATH")
	}
	exe := filepath.Join(t.TempDir(), "provenance-under-test")
	pkg := "github.com/livecodelife/provenance/version"
	build := exec.Command(goBin, "build", "-o", exe,
		"-ldflags", "-X "+pkg+".Commit=0123456789abcdef0123 -X "+pkg+".Date=2026-12-01T10:00:00Z", ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	runExe := func(args ...string) string {
		out, err := exec.Command(exe, args...).Output()
		if err != nil {
			t.Fatalf("%s %v: %v", exe, args, err)
		}
		return string(out)
	}
	if got, want := runExe("version"), version.Version+"\n"; got != want {
		t.Errorf("version = %q, want %q", got, want)
	}
	if got, want := runExe("version", "--build"), version.Version+"\nbuild 0123456789ab 2026-12-01T10:00:00Z\n"; got != want {
		t.Errorf("version --build = %q, want %q", got, want)
	}
	want := `{"version":"` + version.Version + `","commit":"0123456789abcdef0123","date":"2026-12-01T10:00:00Z"}` + "\n"
	if got := runExe("version", "--json"); got != want {
		t.Errorf("version --json = %q, want %q", got, want)
	}
}
