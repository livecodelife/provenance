package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// BatchCommit specs: a batch complete makes one commit that the installed
// hooks accept, and the pre-commit hook runs the sealed records' specs once.

func buildProvenance(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "provenance")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(os.Environ(), "GOFLAGS=-modcacherw")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

// hookedMultiRepo is multiRepo with the hooks of the CLI under test installed.
func hookedMultiRepo(t *testing.T, recs []multiRec) (root, cfg, counter string) {
	t.Helper()
	t.Setenv("PROVENANCE", buildProvenance(t))
	root, cfg = multiRepo(t, recs)
	hooks := filepath.Join(root, ".git", "hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, root, "config", "core.hooksPath", hooks)
	mustRun(t, "-c", cfg, "hooks", "install")
	if gitStatus(t, root) != "" {
		gitIn(t, root, "config", "core.hooksPath", filepath.Join(os.Getenv("HOME"), "no-hooks"))
		gitIn(t, root, "add", "-A")
		gitIn(t, root, "commit", "-q", "-m", "attributes ["+recs[0].id+"]")
		gitIn(t, root, "config", "core.hooksPath", hooks)
	}
	counter = filepath.Join(t.TempDir(), "count")
	t.Setenv("SPEC_COUNTER", counter)
	return root, cfg, counter
}

func commitCount(t *testing.T, root string) int {
	t.Helper()
	return len(strings.Split(strings.TrimSpace(gitIn(t, root, "log", "--format=%h")), "\n"))
}

// commitThroughHooks commits what is staged with the installed hooks running.
func commitThroughHooks(t *testing.T, root, msg string) (string, error) {
	t.Helper()
	c := exec.Command("git", "-C", root, "commit", "-q", "-m", msg)
	c.Env = append(os.Environ(), "GIT_DIR="+filepath.Join(root, ".git"), "GIT_WORK_TREE="+root)
	out, err := c.CombinedOutput()
	return string(out), err
}

func TestBatchCommitIsOneCommitAcceptedByHooks(t *testing.T) {
	ids := []string{"prov-2026-0000e001", "prov-2026-0000e002", "prov-2026-0000e003"}
	root, cfg, counter := hookedMultiRepo(t, sharedRecs(ids...))
	before := commitCount(t, root)
	out := mustRun(t, "-c", cfg, "complete", ids[0], ids[1], ids[2])
	if got := commitCount(t, root) - before; got != 1 {
		t.Fatalf("batch made %d commits, want 1:\n%s", got, out)
	}
	msg := gitIn(t, root, "log", "-1", "--format=%s")
	want := "Complete provenance records [" + ids[0] + "@1] [" + ids[1] + "@1] [" + ids[2] + "@1]"
	if msg != want {
		t.Fatalf("message %q, want %q", msg, want)
	}
	for _, id := range ids {
		if !isSealed(t, root, id) {
			t.Fatalf("%s not sealed:\n%s", id, out)
		}
	}
	// Once for complete's shared run; the commit's pre-commit hook skips it.
	if n := runCount(t, counter); n != 1 {
		t.Fatalf("the shared spec ran %d times, want 1:\n%s", n, out)
	}
	if s := gitStatus(t, root); s != "" {
		t.Fatalf("batch left changes behind:\n%s", s)
	}
	mustRun(t, "-c", cfg, "check", "--commit", "HEAD")
}

func TestBatchCommitRejectedLeavesNothingBehind(t *testing.T) {
	ids := []string{"prov-2026-0000e011", "prov-2026-0000e012"}
	root, cfg, _ := hookedMultiRepo(t, sharedRecs(ids...))
	hook := filepath.Join(root, ".git", "hooks", "commit-msg")
	writeFile(t, hook, "#!/bin/sh\necho rejected-by-test >&2\nexit 1\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	before := commitCount(t, root)
	records := recordFile(t, root, ids[0]) + recordFile(t, root, ids[1])
	out, err := run(t, "-c", cfg, "complete", ids[0], ids[1])
	if err == nil {
		t.Fatalf("a rejected batch commit exited zero:\n%s", out)
	}
	if commitCount(t, root) != before {
		t.Fatal("a rejected batch still committed")
	}
	if got := recordFile(t, root, ids[0]) + recordFile(t, root, ids[1]); got != records {
		t.Fatalf("records were left changed:\n%s", got)
	}
	if s := gitStatus(t, root); s != "" {
		t.Fatalf("a rejected batch left changes behind:\n%s", s)
	}
	if strings.Contains(out, "marked as implemented") || strings.Contains(out, "Sealed 2") {
		t.Fatalf("output claims success:\n%s", out)
	}
}

func TestBatchCommitLeavesUnsealedRecordsOut(t *testing.T) {
	good1, bad, good2 := "prov-2026-0000e021", "prov-2026-0000e022", "prov-2026-0000e023"
	root, cfg, _ := hookedMultiRepo(t, []multiRec{
		{id: good1, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"},
		{id: bad, spec: "fail.sh", body: "exit 1\n", cmd: "sh run.sh"},
		{id: good2, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"},
	})
	before := commitCount(t, root)
	if out, err := run(t, "-c", cfg, "complete", good1, bad, good2); err == nil {
		t.Fatalf("a batch with a failing spec exited zero:\n%s", out)
	}
	if got := commitCount(t, root) - before; got != 1 {
		t.Fatalf("batch made %d commits, want 1", got)
	}
	files := gitIn(t, root, "show", "--name-only", "--format=%s", "HEAD")
	if strings.Contains(files, bad) {
		t.Fatalf("the failed record is in the commit:\n%s", files)
	}
}

// sealByHand marks the records implemented without committing, then stages them.
func sealByHand(t *testing.T, root, cfg string, ids []string) {
	t.Helper()
	body := readFile(t, cfg)
	writeFile(t, cfg, strings.Replace(body, "commit_on_status_change: true", "commit_on_status_change: false", 1))
	mustRun(t, append([]string{"-c", cfg, "complete"}, ids...)...)
	writeFile(t, cfg, body)
	gitIn(t, root, "add", "-A")
}

func TestBatchCommitByHandRunsSharedSpecOnce(t *testing.T) {
	ids := []string{"prov-2026-0000e031", "prov-2026-0000e032", "prov-2026-0000e033"}
	root, cfg, counter := hookedMultiRepo(t, sharedRecs(ids...))
	sealByHand(t, root, cfg, ids)
	if err := os.Remove(counter); err != nil {
		t.Fatal(err)
	}
	msg := "Seal [" + ids[0] + "@1] [" + ids[1] + "@1] [" + ids[2] + "@1]"
	if out, err := commitThroughHooks(t, root, msg); err != nil {
		t.Fatalf("hand-made seal commit refused: %v\n%s", err, out)
	}
	if n := runCount(t, counter); n != 1 {
		t.Fatalf("the hook ran the shared spec %d times, want 1", n)
	}
}

func TestBatchCommitHookNamesFailingSpecAndRecords(t *testing.T) {
	a, b := "prov-2026-0000e041", "prov-2026-0000e042"
	root, cfg, _ := hookedMultiRepo(t, []multiRec{
		{id: a, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"},
		{id: b, spec: "later.sh", body: "test ! -f \"$BREAK\"\n", cmd: "sh run.sh"},
	})
	flag := filepath.Join(t.TempDir(), "break")
	t.Setenv("BREAK", flag)
	sealByHand(t, root, cfg, []string{a, b})
	writeFile(t, flag, "")
	out, err := commitThroughHooks(t, root, "Seal ["+a+"@1] ["+b+"@1]")
	if err == nil {
		t.Fatalf("a failing spec did not block the commit:\n%s", out)
	}
	if !strings.Contains(out, "later.sh") || !strings.Contains(out, b) {
		t.Fatalf("output names neither the spec nor the record:\n%s", out)
	}
}

// A tag must still not cover a record that this commit does not seal.
func TestBatchCommitDoesNotCoverUnsealedSibling(t *testing.T) {
	a, b := "prov-2026-0000e051", "prov-2026-0000e052"
	root, cfg, _ := hookedMultiRepo(t, sharedRecs(a, b))
	sealByHand(t, root, cfg, []string{a})
	path := filepath.Join(root, "provenance", b+".yml")
	writeFile(t, path, readFile(t, path)+"# touched\n")
	gitIn(t, root, "add", "-A")
	if out, err := commitThroughHooks(t, root, "Seal ["+a+"@1] ["+b+"@1]"); err == nil {
		t.Fatalf("a sibling record edit rode along:\n%s", out)
	}
}

// An installed hook from an earlier release calls run-specs --record.
func TestBatchCommitRunSpecsSingleRecordStillWorks(t *testing.T) {
	a, b := "prov-2026-0000e061", "prov-2026-0000e062"
	root, cfg := multiRepo(t, sharedRecs(a, b))
	_ = root
	counter := filepath.Join(t.TempDir(), "count")
	t.Setenv("SPEC_COUNTER", counter)
	mustRun(t, "-c", cfg, "run-specs", "--record", a)
	if n := runCount(t, counter); n != 1 {
		t.Fatalf("--record ran %d times", n)
	}
	mustRun(t, "-c", cfg, "run-specs", "--records", a+","+b)
	if n := runCount(t, counter); n != 2 {
		t.Fatalf("--records ran the shared spec %d more times, want 1", n-1)
	}
	if _, err := run(t, "-c", cfg, "run-specs"); err == nil {
		t.Fatal("run-specs with no record succeeded")
	}
}
