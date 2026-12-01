package version

import (
	"runtime/debug"
	"testing"
)

// setBuildVars sets Commit and Date for one test and restores them after.
func setBuildVars(t *testing.T, commit, date string) {
	t.Helper()
	oldCommit, oldDate := Commit, Date
	Commit, Date = commit, date
	t.Cleanup(func() { Commit, Date = oldCommit, oldDate })
}

// infoCommit and infoDate are what the Go build information says, worked out
// from debug.ReadBuildInfo the way the BuildID record states it.
func infoCommit() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	rev, modified := "", false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if rev == "" {
		return "unknown"
	}
	if modified {
		rev += "-dirty"
	}
	return rev
}

func infoDate() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.time" && s.Value != "" {
			return s.Value
		}
	}
	return "unknown"
}

func TestBuildVarsAreEmptyByDefault(t *testing.T) {
	if Commit != "" || Date != "" {
		t.Fatalf("Commit = %q, Date = %q, want both empty unless set at link time", Commit, Date)
	}
}

func TestBuildIDVariablesWin(t *testing.T) {
	setBuildVars(t, "0123456789abcdef0123456789abcdef01234567", "2026-12-01T10:00:00Z")
	commit, date := BuildID()
	if commit != "0123456789abcdef0123456789abcdef01234567" || date != "2026-12-01T10:00:00Z" {
		t.Fatalf("BuildID() = %q, %q, want the variables", commit, date)
	}
}

func TestBuildIDCommitVariableIsReturnedAsItIs(t *testing.T) {
	// No -dirty is added to a commit taken from the variable, whatever the
	// build information says.
	setBuildVars(t, "abc123", "")
	if commit, _ := BuildID(); commit != "abc123" {
		t.Fatalf("commit = %q, want abc123", commit)
	}
	setBuildVars(t, "abc123-dirty", "")
	if commit, _ := BuildID(); commit != "abc123-dirty" {
		t.Fatalf("commit = %q, want abc123-dirty", commit)
	}
}

func TestBuildIDCommitAndDateAreDecidedIndependently(t *testing.T) {
	cases := []struct {
		name         string
		commit, date string
		wantCommit   string
		wantDate     string
	}{
		{"neither", "", "", infoCommit(), infoDate()},
		{"commit only", "feedface", "", "feedface", infoDate()},
		{"date only", "", "2026-01-02T03:04:05Z", infoCommit(), "2026-01-02T03:04:05Z"},
		{"both", "feedface", "2026-01-02T03:04:05Z", "feedface", "2026-01-02T03:04:05Z"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			setBuildVars(t, c.commit, c.date)
			commit, date := BuildID()
			if commit != c.wantCommit || date != c.wantDate {
				t.Fatalf("BuildID() = %q, %q, want %q, %q", commit, date, c.wantCommit, c.wantDate)
			}
		})
	}
}

// A test binary carries no VCS stamp, so with the variables empty both values
// fall through to the word unknown.
func TestBuildIDUnknownWithoutVariablesOrBuildInfo(t *testing.T) {
	info, ok := debug.ReadBuildInfo()
	stamped := false
	if ok {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" || s.Key == "vcs.time" {
				stamped = true
			}
		}
	}
	if stamped {
		t.Skip("this test binary carries VCS build settings")
	}
	setBuildVars(t, "", "")
	commit, date := BuildID()
	if commit != "unknown" || date != "unknown" {
		t.Fatalf("BuildID() = %q, %q, want unknown, unknown", commit, date)
	}
}

func TestBuildIDNeverEmpty(t *testing.T) {
	setBuildVars(t, "", "")
	commit, date := BuildID()
	if commit == "" || date == "" {
		t.Fatalf("BuildID() = %q, %q, want no empty value", commit, date)
	}
}
