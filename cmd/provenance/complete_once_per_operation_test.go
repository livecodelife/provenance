package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// OncePerOperation specs: within one complete (and the commit it makes) a spec
// runs at most once; a hand-made commit still runs specs.

// onceRepo opens an overlap record (spec over.sh) and two records sharing
// spec.sh, seals the first so it governs a.go as a sealed record, then commits
// a change to a.go tagged with the two others so their completion touches it.
func onceRepo(t *testing.T, configure func(string) string) (root, cfg, counter string) {
	t.Helper()
	sealed, b, c := "prov-2026-0000a001", "prov-2026-0000a002", "prov-2026-0000a003"
	root, cfg, counter = hookedMultiRepo(t, []multiRec{
		{id: sealed, spec: "over.sh", body: "echo over >> \"$SPEC_COUNTER\"\n", cmd: "sh run.sh"},
		{id: b, spec: "spec.sh", body: "echo own >> \"$SPEC_COUNTER\"\n", cmd: "sh run.sh"},
		{id: c, spec: "spec.sh", body: "echo own >> \"$SPEC_COUNTER\"\n", cmd: "sh run.sh"},
	})
	writeFile(t, cfg, strings.Replace(readFile(t, cfg), "overlap_specs_on_complete: \"off\"", "overlap_specs_on_complete: \"block\"", 1))
	gitIn(t, root, "add", "-A")
	if out, err := commitThroughHooks(t, root, "Overlap on ["+sealed+"@1]"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	mustRun(t, "-c", cfg, "complete", sealed)
	writeFile(t, filepath.Join(root, "a.go"), "package a // changed\n")
	gitIn(t, root, "add", "a.go")
	if out, err := commitThroughHooks(t, root, "Change a ["+b+"@1] ["+c+"@1]"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if configure != nil {
		writeFile(t, cfg, configure(readFile(t, cfg)))
		gitIn(t, root, "add", "-A")
		if out, err := commitThroughHooks(t, root, "Configure ["+b+"@1]"); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	os.Remove(counter)
	return root, cfg, counter
}

func runs(t *testing.T, counter, name string) int {
	t.Helper()
	data, err := os.ReadFile(counter)
	if err != nil {
		return 0
	}
	return strings.Count(string(data), name+"\n")
}

const onceB, onceC = "prov-2026-0000a002", "prov-2026-0000a003"

func TestOncePerOperationBatch(t *testing.T) {
	root, cfg, counter := onceRepo(t, nil)
	before := commitCount(t, root)
	out := mustRun(t, "-c", cfg, "complete", onceB, onceC)
	if commitCount(t, root) != before+1 {
		t.Fatalf("no single commit:\n%s", out)
	}
	if o, s := runs(t, counter, "own"), runs(t, counter, "over"); o != 1 || s != 1 {
		t.Fatalf("own spec ran %d times, overlap spec %d times, want 1 and 1:\n%s", o, s, out)
	}
}

func TestOncePerOperationSingle(t *testing.T) {
	_, cfg, counter := onceRepo(t, nil)
	out := mustRun(t, "-c", cfg, "complete", onceB)
	if o, s := runs(t, counter, "own"), runs(t, counter, "over"); o != 1 || s != 1 {
		t.Fatalf("own spec ran %d times, overlap spec %d times, want 1 and 1:\n%s", o, s, out)
	}
}

// A spec that is both a record's own and a sealed record's overlap spec.
func TestOncePerOperationOwnSpecIsNotRerunAsOverlap(t *testing.T) {
	sealed, b := "prov-2026-0000a011", "prov-2026-0000a012"
	root, cfg, counter := hookedMultiRepo(t, sharedRecs(sealed, b))
	mustRun(t, "-c", cfg, "complete", sealed)
	writeFile(t, cfg, strings.Replace(readFile(t, cfg), "overlap_specs_on_complete: \"off\"", "overlap_specs_on_complete: \"block\"", 1))
	writeFile(t, filepath.Join(root, "a.go"), "package a // changed\n")
	gitIn(t, root, "add", "-A")
	if out, err := commitThroughHooks(t, root, "Change a ["+b+"@1]"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	os.Remove(counter)
	out := mustRun(t, "-c", cfg, "complete", b)
	if n := runCount(t, counter); n != 1 {
		t.Fatalf("the spec ran %d times, want 1:\n%s", n, out)
	}
}

// With --force nothing ran, so the hook behaves as before and runs the specs.
func TestOncePerOperationForceLeavesHookRunning(t *testing.T) {
	_, cfg, counter := onceRepo(t, nil)
	mustRun(t, "-c", cfg, "complete", onceB, onceC, "--force")
	if o := runs(t, counter, "own"); o != 1 {
		t.Fatalf("with --force the hook ran the spec %d times, want 1", o)
	}
}

func TestOncePerOperationSpecsOff(t *testing.T) {
	_, cfg, counter := onceRepo(t, func(s string) string {
		return strings.Replace(s, "run_associated_specs_on_complete: true", "run_associated_specs_on_complete: false", 1)
	})
	mustRun(t, "-c", cfg, "complete", onceB, onceC)
	if o := runs(t, counter, "own"); o != 0 {
		t.Fatalf("with specs off the spec ran %d times", o)
	}
}

// The signal is for one commit: a hand-made commit runs the specs even with a
// leftover or foreign value in its environment.
func TestOncePerOperationSignalDoesNotReachOtherCommits(t *testing.T) {
	ids := []string{"prov-2026-0000a021", "prov-2026-0000a022"}
	root, cfg, counter := hookedMultiRepo(t, sharedRecs(ids...))
	sealByHand(t, root, cfg, ids)
	os.Remove(counter)
	t.Setenv("PROVENANCE_VERIFIED_SPECS", strings.Repeat("0", 40)+","+strings.Repeat("1", 40)+",deadbeef")
	if out, err := commitThroughHooks(t, root, "Seal ["+ids[0]+"@1] ["+ids[1]+"@1]"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if n := runCount(t, counter); n != 1 {
		t.Fatalf("a hand-made commit ran the spec %d times, want 1", n)
	}
}

// complete leaves no signal behind in its own process.
func TestOncePerOperationRestoresEnvironment(t *testing.T) {
	t.Setenv("PROVENANCE_VERIFIED_SPECS", "before")
	_, cfg, _ := onceRepo(t, nil)
	mustRun(t, "-c", cfg, "complete", onceB, onceC)
	if got := os.Getenv("PROVENANCE_VERIFIED_SPECS"); got != "before" {
		t.Fatalf("environment left as %q", got)
	}
}

// A rejected single-record commit leaves nothing staged, evidence included.
func TestOncePerOperationRejectedSingleLeavesNothingStaged(t *testing.T) {
	_, cfg, _ := onceRepo(t, nil)
	root := filepath.Dir(cfg)
	hook := filepath.Join(root, ".git", "hooks", "commit-msg")
	writeFile(t, hook, "#!/bin/sh\nexit 1\n")
	if out, err := run(t, "-c", cfg, "complete", onceB); err == nil {
		t.Fatalf("a rejected commit exited zero:\n%s", out)
	}
	if s := gitStatus(t, root); s != "" {
		t.Fatalf("a rejected commit left changes behind:\n%s", s)
	}
}
