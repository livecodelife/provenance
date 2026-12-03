package main

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/livecodelife/provenance/record"
)

// multiRec describes one fixture record: its id, the spec file it points at
// with that file's body and run command, and the blueprint it implements
// (empty for a blueprint).
type multiRec struct {
	id, spec, body, cmd, implements string
}

// multiRepo builds a committed repository holding open records. Each record
// governs a.go and its spec file; completion settings are appended after the
// records are opened, as completeRepo does.
func multiRepo(t *testing.T, recs []multiRec) (root, cfg string) {
	t.Helper()
	root = t.TempDir()
	cfg = filepath.Join(root, ".provenance.yml")
	writeFile(t, cfg, "dir: provenance\ncommit_tag_required: true\nexclude_paths: ['README.md']\n")
	writeFile(t, filepath.Join(root, "a.go"), "package a\n")
	writeFile(t, filepath.Join(root, "README.md"), "hi\n")
	// run.sh runs each spec path given to it on its own, since a batched
	// "sh a b" would run only a.
	writeFile(t, filepath.Join(root, "run.sh"), "for f in \"$@\"; do sh \"$f\" || exit 1; done\n")
	for _, r := range recs {
		rec := strings.Replace(v2Draft(r.id, "draft"), "affected_scope:\n  - a.go\n", "affected_scope:\n  - a.go\n  - "+r.spec+"\n", 1)
		rec = strings.Replace(rec, "associated_specs: []\n", "associated_specs:\n  - path: "+r.spec+"\n    run_command: "+r.cmd+"\n", 1)
		if r.implements != "" {
			rec = strings.Replace(rec, "type: blueprint\n", "type: imprint\nimplements: "+r.implements+"\nimplements_version: 1\n", 1)
		}
		writeFile(t, filepath.Join(root, "provenance", r.id+".yml"), rec)
		writeFile(t, filepath.Join(root, r.spec), r.body)
	}
	for _, r := range recs {
		if r.implements == "" {
			mustRun(t, "-c", cfg, "open", "--record", r.id)
		}
	}
	for _, r := range recs {
		if r.implements != "" {
			mustRun(t, "-c", cfg, "open", "--record", r.id)
		}
	}
	gitRepo(t, root)
	writeFile(t, cfg, readFile(t, cfg)+"run_associated_specs_on_complete: true\noverlap_specs_on_complete: \"off\"\ncommit_on_status_change: true\n")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "--allow-empty", "-m", "setup ["+recs[0].id+"]")
	return root, cfg
}

const counterSpec = "echo x >> \"$SPEC_COUNTER\"\n"

func sharedRecs(ids ...string) []multiRec {
	var recs []multiRec
	for _, id := range ids {
		recs = append(recs, multiRec{id: id, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"})
	}
	return recs
}

func runCount(t *testing.T, counter string) int {
	t.Helper()
	data, err := os.ReadFile(counter)
	if err != nil {
		return 0
	}
	return strings.Count(string(data), "x\n")
}

func isSealed(t *testing.T, root, id string) bool {
	t.Helper()
	return load(t, root, id).Status == record.StatusImplemented
}

var sealedAt = regexp.MustCompile(`commit#[A-Z]`)

var evidenceAt = regexp.MustCompile(`"at": "[^"]*"`)

// sealState captures everything completion leaves behind, normalised so two
// repositories can be compared: record files with sealed_at_sha replaced by
// the position of the sealing commit, evidence with its timestamps and file
// nanos removed, and the commit subjects in order.
func sealState(t *testing.T, root string, ids []string) map[string]string {
	t.Helper()
	log := strings.Split(gitIn(t, root, "log", "--reverse", "--format=%H %s"), "\n")
	pos := map[string]string{}
	var subjects []string
	for i, l := range log {
		sha, subj, _ := strings.Cut(l, " ")
		pos[sha] = "commit#" + string(rune('A'+i))
		subjects = append(subjects, subj)
	}
	state := map[string]string{"log": strings.Join(subjects, "\n")}
	for _, id := range ids {
		body := recordFile(t, root, id)
		for sha, p := range pos {
			body = strings.ReplaceAll(body, sha, p)
		}
		state["record "+id] = body
		files, _ := filepath.Glob(filepath.Join(root, "provenance", ".evidence", id, "*.json"))
		sort.Strings(files)
		var ev []string
		for _, f := range files {
			ev = append(ev, filepath.Base(f)[:strings.Index(filepath.Base(f), "-")]+": "+evidenceAt.ReplaceAllString(readFile(t, f), `"at": "T"`))
		}
		state["evidence "+id] = strings.Join(ev, "\n")
	}
	return state
}

func diffStates(t *testing.T, a, b map[string]string) {
	t.Helper()
	for k, v := range a {
		if b[k] != v {
			t.Errorf("%s differs between one-at-a-time and batch completion:\n--- one at a time\n%s\n--- batch\n%s", k, v, b[k])
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			t.Errorf("batch completion left %s that one-at-a-time did not", k)
		}
	}
}

func TestCompleteMultiMatchesOneAtATime(t *testing.T) {
	ids := []string{"prov-2026-0000d001", "prov-2026-0000d002", "prov-2026-0000d003"}
	seqRoot, seqCfg := multiRepo(t, sharedRecs(ids...))
	seqCounter := filepath.Join(t.TempDir(), "count")
	t.Setenv("SPEC_COUNTER", seqCounter)
	for _, id := range ids {
		mustRun(t, "-c", seqCfg, "complete", "--record", id)
	}
	batRoot, batCfg := multiRepo(t, sharedRecs(ids...))
	batCounter := filepath.Join(t.TempDir(), "count")
	t.Setenv("SPEC_COUNTER", batCounter)
	out := mustRun(t, "-c", batCfg, "complete", ids[0], ids[1], ids[2])
	for _, id := range ids {
		if !isSealed(t, batRoot, id) {
			t.Fatalf("%s not sealed by the batch:\n%s", id, out)
		}
	}
	if n := runCount(t, seqCounter); n != 3 {
		t.Fatalf("one-at-a-time ran the spec %d times, want 3", n)
	}
	if n := runCount(t, batCounter); n != 1 {
		t.Fatalf("the batch ran the shared spec %d times, want 1:\n%s", n, out)
	}
	// The batch seals every record at one HEAD and commits once, so compare
	// everything but the commit log and the sealing position.
	seq, bat := sealState(t, seqRoot, ids), sealState(t, batRoot, ids)
	if n := strings.Count(bat["log"], "Complete provenance record"); n != 1 {
		t.Fatalf("the batch made %d seal commits, want 1:\n%s", n, bat["log"])
	}
	for _, state := range []map[string]string{seq, bat} {
		delete(state, "log")
		for k, v := range state {
			state[k] = sealedAt.ReplaceAllString(v, "commit#X")
		}
	}
	diffStates(t, seq, bat)
}

func TestCompleteMultiFailingSpecSealsTheRest(t *testing.T) {
	good1, bad, good2 := "prov-2026-0000d011", "prov-2026-0000d012", "prov-2026-0000d013"
	recs := []multiRec{
		{id: good1, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"},
		{id: bad, spec: "fail.sh", body: "exit 1\n", cmd: "sh run.sh"},
		{id: good2, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"},
	}
	root, cfg := multiRepo(t, recs)
	t.Setenv("SPEC_COUNTER", filepath.Join(t.TempDir(), "count"))
	before := recordFile(t, root, bad)
	out, err := run(t, "-c", cfg, "complete", good1, bad, good2)
	if err == nil {
		t.Fatalf("a batch with a failing spec exited zero:\n%s", out)
	}
	if !isSealed(t, root, good1) || !isSealed(t, root, good2) {
		t.Fatalf("records with passing specs were not sealed:\n%s", out)
	}
	if isSealed(t, root, bad) || recordFile(t, root, bad) != before {
		t.Fatalf("the record with a failing spec was sealed or changed:\n%s", out)
	}
	if !strings.Contains(out, bad) || !strings.Contains(out, "fail.sh") {
		t.Fatalf("output does not name the unsealed record and its spec:\n%s", out)
	}
}

func TestCompleteMultiSpecChangedAfterRunIsNotSealed(t *testing.T) {
	mut, late := "prov-2026-0000d021", "prov-2026-0000d022"
	recs := []multiRec{
		{id: mut, spec: "mutate.sh", body: "echo changed >> late.sh\n", cmd: "bash"},
		{id: late, spec: "late.sh", body: "true\n", cmd: "sh -e"},
	}
	root, cfg := multiRepo(t, recs)
	before := recordFile(t, root, late)
	out, err := run(t, "-c", cfg, "complete", mut, late)
	if err == nil {
		t.Fatalf("a spec changed by another spec's run still sealed everything:\n%s", out)
	}
	if isSealed(t, root, late) || recordFile(t, root, late) != before {
		t.Fatalf("a record whose spec changed after the run was sealed:\n%s", out)
	}
	if !strings.Contains(out, late) {
		t.Fatalf("output does not name the unsealed record:\n%s", out)
	}
}

func TestCompleteMultiWithChildren(t *testing.T) {
	bp, c1, c2 := "prov-2026-0000d031", "prov-2026-0000d032", "prov-2026-0000d033"
	recs := []multiRec{
		{id: bp, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"},
		{id: c1, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh", implements: bp},
		{id: c2, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh", implements: bp},
	}
	root, cfg := multiRepo(t, recs)
	counter := filepath.Join(t.TempDir(), "count")
	t.Setenv("SPEC_COUNTER", counter)
	out := mustRun(t, "-c", cfg, "complete", "--with-children", bp)
	for _, id := range []string{bp, c1, c2} {
		if !isSealed(t, root, id) {
			t.Fatalf("%s not sealed:\n%s", id, out)
		}
	}
	if n := runCount(t, counter); n != 1 {
		t.Fatalf("shared spec ran %d times, want 1", n)
	}
	log := gitIn(t, root, "log", "--format=%s", "-1")
	want := "Complete provenance records [" + c1 + "@1] [" + c2 + "@1] [" + bp + "@1]"
	if log != want {
		t.Fatalf("children must be sealed in id order, then the blueprint, in one commit:\n%s", log)
	}
}

func TestCompleteMultiFailedChildLeavesBlueprintUnsealed(t *testing.T) {
	bp, c1, c2 := "prov-2026-0000d041", "prov-2026-0000d042", "prov-2026-0000d043"
	recs := []multiRec{
		{id: bp, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh"},
		{id: c1, spec: "fail.sh", body: "exit 1\n", cmd: "sh run.sh", implements: bp},
		{id: c2, spec: "spec.sh", body: counterSpec, cmd: "sh run.sh", implements: bp},
	}
	root, cfg := multiRepo(t, recs)
	t.Setenv("SPEC_COUNTER", filepath.Join(t.TempDir(), "count"))
	out, err := run(t, "-c", cfg, "complete", "--with-children", bp)
	if err == nil {
		t.Fatalf("a failed child still exited zero:\n%s", out)
	}
	if !isSealed(t, root, c2) {
		t.Fatalf("the passing child was not sealed:\n%s", out)
	}
	if isSealed(t, root, c1) || isSealed(t, root, bp) {
		t.Fatalf("the failed child or the blueprint was sealed:\n%s", out)
	}
}

func TestCompleteMultiDuplicateIdsSealOnce(t *testing.T) {
	a, b := "prov-2026-0000d051", "prov-2026-0000d052"
	root, cfg := multiRepo(t, sharedRecs(a, b))
	counter := filepath.Join(t.TempDir(), "count")
	t.Setenv("SPEC_COUNTER", counter)
	out := mustRun(t, "-c", cfg, "complete", a, "--record", a, b, b)
	if !isSealed(t, root, a) || !isSealed(t, root, b) {
		t.Fatalf("records not sealed:\n%s", out)
	}
	if n := strings.Count(gitIn(t, root, "log", "--format=%s"), "["+a+"@1]"); n != 1 {
		t.Fatalf("%s sealed in %d commits, want 1", a, n)
	}
	if n := runCount(t, counter); n != 1 {
		t.Fatalf("shared spec ran %d times, want 1", n)
	}
}

func TestCompleteMultiForceSkipsSpecRuns(t *testing.T) {
	a, b := "prov-2026-0000d061", "prov-2026-0000d062"
	root, cfg := multiRepo(t, sharedRecs(a, b))
	counter := filepath.Join(t.TempDir(), "count")
	t.Setenv("SPEC_COUNTER", counter)
	mustRun(t, "-c", cfg, "complete", a, b, "--force")
	if !isSealed(t, root, a) || !isSealed(t, root, b) {
		t.Fatal("--force did not seal both records")
	}
	if n := runCount(t, counter); n != 0 {
		t.Fatalf("--force ran the spec %d times", n)
	}
}
