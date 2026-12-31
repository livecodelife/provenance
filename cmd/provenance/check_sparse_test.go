package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/livecodelife/provenance/record"
)

// These tests cover the sparse staged check: checkStaged builds a tree with
// only the files the staged change needs, and its violations must be the ones
// the full tree gives. Every fixture is a real git repository in a temporary
// directory. The environment is cleaned first: every GIT_* variable is
// cleared, HOME and GIT_CONFIG_GLOBAL point into a temporary directory that
// holds the identity, git is always run with -C, and each fixture asserts that
// git's top level is the temporary directory before it writes anything.

const (
	spA = "prov-2026-0000a001" // blueprint, spec tests/a_test.sh, parent of spC
	spC = "prov-2026-0000a002" // imprint implementing spA
	spB = "prov-2026-0000a003" // blueprint related to spA
	spI = "prov-2026-0000a004" // implemented
	spL = "prov-2026-0000a005" // implemented and locked, scope locked/**
	spG = "prov-2026-0000a006" // glob and regex scope
	spH = "prov-2026-0000a007" // open, alias prov-2026-0000dead
)

const spAlias = "prov-2026-0000dead"

// spIsolate cleans the environment for one test.
func spIsolate(t *testing.T) {
	t.Helper()
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "GIT_") {
			t.Setenv(name, "")
			os.Unsetenv(name)
		}
	}
	home := t.TempDir()
	hooks := filepath.Join(home, "no-hooks")
	if err := os.MkdirAll(hooks, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(home, ".gitconfig")
	body := "[user]\n\temail = test@example.com\n\tname = Test\n[core]\n\thooksPath = " + filepath.ToSlash(hooks) + "\n[init]\n\tdefaultBranch = main\n[commit]\n\tgpgsign = false\n"
	if err := os.WriteFile(cfg, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("PROVENANCE_CACHE_DIR", filepath.Join(t.TempDir(), "cache"))
	t.Setenv("PROVENANCE_NO_CACHE", "")
}

// spGit runs git -C dir with the cleaned environment and returns its trimmed
// standard output.
func spGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	c.Env = append(os.Environ(), "GIT_CEILING_DIRECTORIES="+filepath.Dir(dir))
	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr
	if err := c.Run(); err != nil {
		t.Fatalf("git -C %s %s: %v\n%s", dir, strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(stdout.String())
}

type spFix struct {
	t      *testing.T
	top    string // git top level
	sub    string // the config's directory below the top level, "" at the top
	cfgDir string
	store  *record.FilesStore
	r      *repo
}

// newSpFix builds the fixture repository. sub is "" for a config at the top
// level or a relative directory for a nested one.
func newSpFix(t *testing.T, sub string) *spFix {
	t.Helper()
	spIsolate(t)
	top, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	spGit(t, top, "init", "-q", "-b", "main")
	if got := spGit(t, top, "rev-parse", "--show-toplevel"); got != top {
		t.Fatalf("git's top level is %s, want the temporary directory %s: refusing to write", got, top)
	}
	f := &spFix{t: t, top: top, sub: sub, cfgDir: top}
	if sub != "" {
		f.cfgDir = filepath.Join(top, filepath.FromSlash(sub))
	}
	f.store = &record.FilesStore{Root: f.cfgDir}

	f.put(".provenance.yml", "dir: provenance\ncommit_tag_required: true\nexclude_paths: ['README.md']\n")
	for _, p := range []string{"src/a.go", "src/b.go", "src/c.go", "src/i.go", "src/h.go", "locked/l.txt", "rx/one.txt", "rx/two.md",
		"globs/d/x.md", "tests/a_test.sh", "README.md", "docs/with space/odd name.txt"} {
		f.put(p, "x "+p+"\n")
	}
	when := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)
	mk := func(id string, edit func(r *record.Record)) {
		r := &record.Record{
			Schema: 2, ID: id, Title: "Record " + id, Type: record.TypeBlueprint, Status: record.StatusOpen, Version: 1,
			CreatedAt: "2026-10-15", Author: "a@b", Intent: "Do the thing.", Constraints: []string{"Keep it small"},
		}
		edit(r)
		if _, err := record.Commit(f.store, r, nil, record.Bump{Author: "a@b", Now: when}); err != nil {
			t.Fatal(err)
		}
	}
	mk(spA, func(r *record.Record) {
		r.AffectedScope = []string{"src/a.go", "tests/a_test.sh"}
		r.AssociatedSpecs = []record.AssociatedSpec{{Path: "tests/a_test.sh", Type: "linespec", RunCommand: "sh tests/a_test.sh"}}
	})
	mk(spC, func(r *record.Record) {
		r.Type, r.Implements, r.ImplementsVersion = record.TypeImprint, spA, 1
		r.AffectedScope = []string{"src/a.go"}
	})
	mk(spB, func(r *record.Record) {
		r.AffectedScope = []string{"src/b.go"}
		r.Related = []string{spA}
	})
	mk(spI, func(r *record.Record) { r.AffectedScope = []string{"src/i.go"} })
	mk(spL, func(r *record.Record) { r.AffectedScope = []string{"locked/**"}; r.Locked = true })
	mk(spG, func(r *record.Record) { r.AffectedScope = []string{"globs/**/*.md", "re:^rx/.*\\.txt$"} })
	mk(spH, func(r *record.Record) { r.AffectedScope = []string{"src/h.go"}; r.Aliases = []string{spAlias} })
	for _, id := range []string{spI, spL} { // implemented without a new version
		r, doc, err := f.store.Load(id)
		if err != nil {
			t.Fatal(err)
		}
		r.Status, r.SealedAtSHA = record.StatusImplemented, "0123abc"
		if err := f.store.Save(r, doc); err != nil {
			t.Fatal(err)
		}
	}
	f.writeManifest()
	f.guard()
	spGit(t, top, "add", "-A")
	spGit(t, top, "commit", "-q", "-m", "fixture")

	cfg, err := readConfig(filepath.Join(f.cfgDir, ".provenance.yml"), false)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Dir == "" {
		cfg.Dir = "provenance"
	}
	f.r = &repo{Root: f.cfgDir, Config: cfg, ConfigPath: filepath.Join(f.cfgDir, ".provenance.yml"),
		Store: &record.FilesStore{Root: f.cfgDir, Dir: cfg.Dir}}
	return f
}

// guard asserts that git's top level is still the fixture directory.
func (f *spFix) guard() {
	f.t.Helper()
	if got := spGit(f.t, f.top, "rev-parse", "--show-toplevel"); got != f.top {
		f.t.Fatalf("git's top level is %s, want %s: refusing to write", got, f.top)
	}
}

// gitPath is the path of rel, a path relative to the config's directory, as
// seen from the top level.
func (f *spFix) gitPath(rel string) string {
	if f.sub == "" {
		return rel
	}
	return f.sub + "/" + rel
}

func (f *spFix) put(rel, body string) {
	f.t.Helper()
	p := filepath.Join(f.cfgDir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		f.t.Fatal(err)
	}
	os.Remove(p) // snapshot files are read-only
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// stage writes the files and adds them to the index.
func (f *spFix) stage(files map[string]string) {
	f.t.Helper()
	f.guard()
	for rel, body := range files {
		f.put(rel, body)
		spGit(f.t, f.top, "add", "--", f.gitPath(rel))
	}
}

// rm removes tracked files from the index and the working tree.
func (f *spFix) rm(rels ...string) {
	f.t.Helper()
	f.guard()
	for _, rel := range rels {
		spGit(f.t, f.top, "rm", "-q", "-f", "--", f.gitPath(rel))
	}
}

func (f *spFix) addAll(rels ...string) {
	f.t.Helper()
	f.guard()
	for _, rel := range rels {
		spGit(f.t, f.top, "add", "-A", "--", f.gitPath(rel))
	}
}

func (f *spFix) commitAll(msg string) {
	f.t.Helper()
	f.guard()
	spGit(f.t, f.top, "add", "-A")
	spGit(f.t, f.top, "commit", "-q", "-m", msg)
}

func (f *spFix) writeManifest() {
	f.t.Helper()
	lines, err := record.BuildManifest(f.store)
	if err != nil {
		f.t.Fatal(err)
	}
	f.put(record.ManifestPath, string(record.MarshalManifest(lines)))
}

// bump gives a record a new version and stages the record, its new snapshot
// and the manifest.
func (f *spFix) bump(id, reason string, edit func(r *record.Record)) {
	f.t.Helper()
	f.guard()
	r, doc, err := f.store.Load(id)
	if err != nil {
		f.t.Fatal(err)
	}
	edit(r)
	if _, err := record.Commit(f.store, r, doc, record.Bump{Reason: reason, Author: "a@b", Now: time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)}); err != nil {
		f.t.Fatal(err)
	}
	f.writeManifest()
	f.addAll("provenance", ".provenance")
}

func (f *spFix) recordPath(id string) string { return "provenance/" + id + ".yml" }

func spNorm(vs []violation) []violation {
	if len(vs) == 0 {
		return nil
	}
	return vs
}

// both runs the sparse check (checkStaged) and the full path (the whole
// staged tree and checkChange with five arguments).
func (f *spFix) both(msg string) (sparse, full []violation) {
	f.t.Helper()
	sparse, err := checkStaged(f.r, msg)
	if err != nil {
		f.t.Fatalf("checkStaged: %v", err)
	}
	paths, err := stagedPaths(f.r)
	if err != nil {
		f.t.Fatal(err)
	}
	tree, cleanup, err := stagedTree(f.r)
	if err != nil {
		f.t.Fatal(err)
	}
	defer cleanup()
	full, err = checkChange(f.r, "HEAD", tree, paths, msg)
	if err != nil {
		f.t.Fatalf("full check: %v", err)
	}
	return spNorm(sparse), spNorm(full)
}

// same fails unless both paths agree, in text and in order, and returns the
// violations.
func (f *spFix) same(msg string) []violation {
	f.t.Helper()
	sparse, full := f.both(msg)
	if !reflect.DeepEqual(sparse, full) {
		f.t.Errorf("message %q:\n sparse %+v\n   full %+v", msg, sparse, full)
	}
	return full
}

func spHas(vs []violation, substr string) bool {
	for _, v := range vs {
		if strings.Contains(v.Message, substr) {
			return true
		}
	}
	return false
}

func spDump(vs []violation) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, "  [%s] %s %s\n", v.RecordID, v.File, v.Message)
	}
	return b.String()
}

func spWant(t *testing.T, vs []violation, substrs ...string) {
	t.Helper()
	for _, s := range substrs {
		if !spHas(vs, s) {
			t.Errorf("no violation mentions %q:\n%s", s, spDump(vs))
		}
	}
}

func spWantNone(t *testing.T, vs []violation) {
	t.Helper()
	if len(vs) != 0 {
		t.Errorf("want no violation, got:\n%s", spDump(vs))
	}
}

// spLayouts runs a test on a config at the git top level and on one below it.
func spLayouts(t *testing.T, fn func(t *testing.T, f *spFix)) {
	t.Helper()
	for name, sub := range map[string]string{"top level": "", "nested config": "packages/service"} {
		sub := sub
		t.Run(name, func(t *testing.T) { fn(t, newSpFix(t, sub)) })
	}
}

func TestStagedSparseCleanRecordEdit(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.bump(spB, "Tighten B", func(r *record.Record) { r.Constraints = append(r.Constraints, "Keep it tidy") })
		spWantNone(t, f.same("Revise B ["+spB+"@2]"))
	})
}

func TestStagedSparseCleanCodeEdit(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/b.go": "package b // changed\n"})
		spWantNone(t, f.same("Change b ["+spB+"]"))
		spWantNone(t, f.same("Change b ["+spB+"@1]"))
	})
}

func TestStagedSparseScopeViolation(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/b.go": "package b // changed\n"})
		spWant(t, f.same("Change b ["+spA+"]"), spA+" forbids changes to src/b.go")
		// With two tags, each tagged record is held to its own scope.
		f.stage(map[string]string{"src/a.go": "package a // changed\n"})
		spWant(t, f.same("Change both ["+spA+"] ["+spB+"]"), spB+" forbids changes to src/a.go", spA+" forbids changes to src/b.go")
	})
}

func TestStagedSparseForbiddenScopeOfARecordFile(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.bump(spB, "Forbid B itself", func(r *record.Record) { r.ForbiddenScope = []string{"provenance/**"} })
		spWant(t, f.same("Revise B ["+spB+"@2]"), spB+" forbids changes to provenance/"+spB+".yml")
	})
}

func TestStagedSparseImplementedRecordEditedWithoutAVersion(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/i.go": "package i // changed\n"})
		spWant(t, f.same("Change i ["+spI+"]"), spI+" is implemented: run 'provenance revise")
		f.rm("src/i.go")
		spGit(t, f.top, "reset", "-q")
		spGit(t, f.top, "checkout", "--", f.gitPath("src/i.go"))

		r, doc, err := f.store.Load(spI)
		if err != nil {
			t.Fatal(err)
		}
		r.Constraints = append(r.Constraints, "A hand edit")
		if err := f.store.Save(r, doc); err != nil {
			t.Fatal(err)
		}
		f.addAll(f.recordPath(spI))
		vs := f.same("Edit i record [" + spI + "]")
		if len(vs) == 0 {
			t.Error("an implemented record edited without a version raised nothing")
		}
	})
}

func TestStagedSparseTagMissing(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/b.go": "package b // changed\n"})
		spWant(t, f.same("Change b with no tag"), "Commit tag required but no provenance ID found in message")
		// A staged file the config excludes needs no tag.
		spGit(t, f.top, "reset", "-q")
		spGit(t, f.top, "checkout", "--", ".")
		f.stage(map[string]string{"README.md": "hello\n"})
		spWantNone(t, f.same("Docs"))
	})
}

func TestStagedSparseTagForAVersionThatDoesNotExist(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/b.go": "package b // changed\n"})
		spWant(t, f.same("Change b ["+spB+"@5]"), spB)
		spWant(t, f.same("Change b ["+spB+"@2]"), spB)
		spWantNone(t, f.same("Change b ["+spB+"@1]"))
	})
}

func TestStagedSparseFallsBackForATagWithNoRecord(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/b.go": "package b // changed\n"})
		// An unversioned tag that names nothing is skipped; a versioned one is
		// a violation. The sparse path cannot hold it and must agree anyway.
		f.same("Change b [prov-2026-0000ffff]")
		spWant(t, f.same("Change b [prov-2026-0000ffff@1]"), "prov-2026-0000ffff")
		f.same("Change b [prov-2026-0000ffff] [" + spB + "]")
	})
}

func TestStagedSparseFallsBackForAnAliasTag(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/h.go": "package h // changed\n"})
		spWantNone(t, f.same("Change h ["+spAlias+"]"))
		f.stage(map[string]string{"src/b.go": "package b // changed\n"})
		spWant(t, f.same("Change h and b ["+spAlias+"]"), spH+" forbids changes to src/b.go")
	})
}

func TestStagedSparseParentAndChildPresent(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		// A new version of the parent: its child still pins version 1.
		f.bump(spA, "Revise the parent", func(r *record.Record) { r.Constraints = append(r.Constraints, "Parent change") })
		f.same("Revise A [" + spA + "@2]")
	})
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"src/a.go": "package a // changed\n"})
		spWantNone(t, f.same("Change a ["+spC+"]"))
		spWantNone(t, f.same("Change a ["+spA+"]"))
	})
	spLayouts(t, func(t *testing.T, f *spFix) {
		// A child bumped with a new pin on the parent.
		f.bump(spC, "Repin", func(r *record.Record) { r.Constraints = append(r.Constraints, "Child change") })
		f.same("Revise C [" + spC + "@2]")
	})
}

func TestStagedSparseLockedRecord(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"locked/l.txt": "changed\n"})
		spWant(t, f.same("Touch locked ["+spA+"]"), spA+" forbids changes to locked/l.txt")
		spWant(t, f.same("Touch locked ["+spL+"]"), spL+" is implemented: run 'provenance revise")
	})
	spLayouts(t, func(t *testing.T, f *spFix) {
		// An open record whose scope reaches into a locked one.
		f.bump(spB, "Widen into the locked layer", func(r *record.Record) { r.AffectedScope = append(r.AffectedScope, "locked/**") })
		f.same("Widen B [" + spB + "@2]")
	})
}

func TestStagedSparseRegexAndGlobScope(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"rx/one.txt": "changed\n", "globs/d/x.md": "changed\n"})
		spWantNone(t, f.same("Change scoped files ["+spG+"]"))
		f.stage(map[string]string{"rx/two.md": "changed\n"})
		spWant(t, f.same("Change scoped files ["+spG+"]"), spG+" forbids changes to rx/two.md")
		spWant(t, f.same("Change scoped files ["+spB+"]"), spB+" forbids changes to rx/one.txt")
	})
}

func TestStagedSparseDeletions(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.rm("src/b.go")
		f.same("Remove b [" + spB + "]")
		f.same("Remove b [" + spA + "]")
	})
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.rm(f.recordPath(spB)) // a deleted record file, tagged and untagged
		f.same("Drop B [" + spB + "]")
		f.same("Drop B [" + spA + "]")
	})
}

func TestStagedSparseSnapshotsAreAppendOnly(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		snaps, _ := filepath.Glob(filepath.Join(f.cfgDir, "provenance", ".versions", spB, "1-*.yml"))
		if len(snaps) != 1 {
			t.Fatalf("snapshots %v", snaps)
		}
		rel, _ := filepath.Rel(f.cfgDir, snaps[0])
		data, _ := os.ReadFile(snaps[0])
		f.stage(map[string]string{filepath.ToSlash(rel): string(data) + "# rewritten\n"})
		spWant(t, f.same("Rewrite a snapshot ["+spB+"]"), "snapshot files are append-only")
	})
}

func TestStagedSparseManifestOfOtherRecordsIsNotHeldAgainstTheChange(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		// The manifest loses H's line and gets a line for a record that is
		// not there; neither concerns the tagged record B.
		lines, err := record.BuildManifest(f.store)
		if err != nil {
			t.Fatal(err)
		}
		var edited []record.ManifestLine
		for _, l := range lines {
			if l.ID != spH {
				edited = append(edited, l)
			}
		}
		edited = append(edited, record.ManifestLine{ID: "prov-2026-0000fff0", Version: 1, ContentHash: "sha256:00"})
		f.stage(map[string]string{record.ManifestPath: string(record.MarshalManifest(edited)), "src/b.go": "package b // changed\n"})
		spWantNone(t, f.same("Change b ["+spB+"]"))
	})
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{record.ManifestPath: "not a manifest\n", "src/b.go": "package b // changed\n"})
		spWant(t, f.same("Change b ["+spB+"]"), "PROV026", "malformed")
	})
	spLayouts(t, func(t *testing.T, f *spFix) {
		// A stale line for the changed record is reported.
		lines, _ := record.BuildManifest(f.store)
		for i := range lines {
			if lines[i].ID == spB {
				lines[i].Version = 9
			}
		}
		f.stage(map[string]string{record.ManifestPath: string(record.MarshalManifest(lines)), "src/b.go": "package b // changed\n"})
		spWant(t, f.same("Change b ["+spB+"]"), "PROV026")
	})
}

func TestStagedSparseWithOtherRecordsElsewhere(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		// A schema 1 record elsewhere in the repository.
		f.stage(map[string]string{"provenance/prov-2026-0000bb01.yml": v1("prov-2026-0000bb01", "blueprint", "draft", "")})
		f.commitAll("Add an old record")
		f.stage(map[string]string{"src/b.go": "package b // changed\n"})
		spWantNone(t, f.same("Change b ["+spB+"]"))
	})
}

func TestStagedSparseFallsBackForAStagedSchemaOneRecord(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		f.stage(map[string]string{"provenance/prov-2026-0000bb02.yml": v1("prov-2026-0000bb02", "blueprint", "draft", "")})
		f.same("Add an old record [" + spB + "]")
		f.same("Add an old record [prov-2026-0000bb02]")
	})
}

func TestStagedSparseFallsBackForAMissingParent(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		r := &record.Record{Schema: 2, ID: "prov-2026-0000bb03", Title: "Orphan", Type: record.TypeImprint, Status: record.StatusDraft, Version: 1,
			CreatedAt: "2026-10-15", Author: "a@b", Intent: "x", Constraints: []string{"c"}, Implements: "prov-2026-0000bb99", ImplementsVersion: 1}
		if err := f.store.Save(r, nil); err != nil {
			t.Fatal(err)
		}
		f.addAll(f.recordPath(r.ID))
		f.same("Add an orphan [" + r.ID + "]")
	})
}

func TestStagedSparseNewDraftRecord(t *testing.T) {
	spLayouts(t, func(t *testing.T, f *spFix) {
		r := &record.Record{Schema: 2, ID: "prov-2026-0000bb04", Title: "New", Type: record.TypeBlueprint, Status: record.StatusDraft, Version: 1,
			CreatedAt: "2026-11-01", Author: "a@b", Intent: "x", Constraints: []string{"c"}, AffectedScope: []string{"src/new.go"}}
		if err := f.store.Save(r, nil); err != nil {
			t.Fatal(err)
		}
		f.addAll(f.recordPath(r.ID))
		f.same("Draft [" + r.ID + "]")
		f.same("Draft [" + spB + "]")
	})
}

// TestStagedSparseSpecOutsideTheConfigDirectory: a record whose spec lives
// outside the config's directory (a path starting with ../) is checked against
// that spec in the full tree. The sparse check must give the same answer: an
// unchanged outside spec raises nothing, and a changed one is reported.
func TestStagedSparseSpecOutsideTheConfigDirectory(t *testing.T) {
	f := newSpFix(t, "packages/service")
	const id = "prov-2026-0000a008"
	if err := os.MkdirAll(filepath.Join(f.top, "spec"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(f.top, "spec", "outside.sh"), []byte("true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f.put("src/o.go", "package o\n")
	r := &record.Record{
		Schema: 2, ID: id, Title: "Outside spec", Type: record.TypeBlueprint, Status: record.StatusOpen, Version: 1,
		CreatedAt: "2026-10-15", Author: "a@b", Intent: "x", Constraints: []string{"c"},
		AffectedScope:   []string{"src/o.go"},
		AssociatedSpecs: []record.AssociatedSpec{{Path: "../../spec/outside.sh", Type: "linespec", RunCommand: "sh ../../spec/outside.sh"}},
	}
	if _, err := record.Commit(f.store, r, nil, record.Bump{Author: "a@b", Now: time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	f.writeManifest()
	f.commitAll("Add a record with an outside spec")

	f.stage(map[string]string{"src/o.go": "package o // changed\n"})
	vs := f.same("Change o [" + id + "]")
	if spHas(vs, "PROV018") || spHas(vs, "PROV024") {
		t.Errorf("an unchanged outside spec was reported:\n%s", spDump(vs))
	}
	spGit(t, f.top, "reset", "-q")
	if err := os.WriteFile(filepath.Join(f.top, "spec", "outside.sh"), []byte("true # changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	spGit(t, f.top, "add", "--", "spec/outside.sh")
	vs = f.same("Change the outside spec [" + id + "]")
	if !spHas(vs, "PROV024") {
		t.Errorf("a changed outside spec was not reported:\n%s", spDump(vs))
	}
}

// ---- unit cases ------------------------------------------------------------

func TestStagedRecordReadsTheIndexNotTheWorkingTree(t *testing.T) {
	f := newSpFix(t, "")
	r, ok := stagedRecord(f.r, spB)
	if !ok || r == nil || r.ID != spB || r.Title != "Record "+spB {
		t.Fatalf("stagedRecord = %+v, %v", r, ok)
	}
	// A working tree edit that is not staged is not seen.
	f.put(f.recordPath(spB), strings.Replace(readFile(t, filepath.Join(f.cfgDir, f.recordPath(spB))), "Record "+spB, "Edited", 1))
	if r, _ := stagedRecord(f.r, spB); r == nil || r.Title != "Record "+spB {
		t.Fatalf("the working tree was read: %+v", r)
	}
	// A staged edit is.
	spGit(t, f.top, "add", "--", f.gitPath(f.recordPath(spB)))
	if r, ok := stagedRecord(f.r, spB); !ok || r.Title != "Edited" {
		t.Fatalf("the staged edit was not read: %+v, %v", r, ok)
	}
	// A record deleted from the working tree but still in the index is read.
	if err := os.Remove(filepath.Join(f.cfgDir, f.recordPath(spA))); err != nil {
		t.Fatal(err)
	}
	if r, ok := stagedRecord(f.r, spA); !ok || r.ID != spA {
		t.Fatalf("a file only in the index: %+v, %v", r, ok)
	}
	// Unknown ids and files that do not parse give nil and false.
	if r, ok := stagedRecord(f.r, "prov-2026-0000ffff"); ok || r != nil {
		t.Fatalf("unknown id: %+v, %v", r, ok)
	}
	f.stage(map[string]string{f.recordPath("prov-2026-0000bad1"): "id: [broken\n  : :\n"})
	if r, ok := stagedRecord(f.r, "prov-2026-0000bad1"); ok || r != nil {
		t.Fatalf("a file that does not parse: %+v, %v", r, ok)
	}
	// Staged, then removed from the index.
	f.rm(f.recordPath(spB))
	if r, ok := stagedRecord(f.r, spB); ok || r != nil {
		t.Fatalf("a record removed from the index: %+v, %v", r, ok)
	}
}

func TestStagedRecordInANestedConfig(t *testing.T) {
	f := newSpFix(t, "packages/service")
	if r, ok := stagedRecord(f.r, spC); !ok || r.Implements != spA {
		t.Fatalf("%+v, %v", r, ok)
	}
}

func TestStagedGrepIDs(t *testing.T) {
	f := newSpFix(t, "")
	ids, err := stagedGrepIDs(f.r, []string{"-F", "-e", "implements: " + spA})
	if err != nil || !reflect.DeepEqual(ids, []string{spC}) {
		t.Fatalf("ids = %v, err = %v", ids, err)
	}
	// Snapshot files match too, and are skipped; so are files outside the
	// records directory.
	ids, err = stagedGrepIDs(f.r, []string{"-F", "-e", spA})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{spA, spC, spB} // A itself, C (implements), B (related); in path order
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids = %v, want %v", ids, want)
	}
	// No match is not an error.
	ids, err = stagedGrepIDs(f.r, []string{"-F", "-e", "no such text anywhere"})
	if err != nil || len(ids) != 0 {
		t.Fatalf("no match: %v, %v", ids, err)
	}
	// Any other git failure is.
	ids, err = stagedGrepIDs(f.r, []string{"-E", "-e", "("})
	if err == nil || ids != nil {
		t.Fatalf("a bad pattern: %v, %v", ids, err)
	}
	// The index is searched, not the working tree.
	f.put("provenance/"+spH+".yml", readFile(t, filepath.Join(f.cfgDir, "provenance", spH+".yml"))+"# marker-text-only-here\n")
	if ids, err := stagedGrepIDs(f.r, []string{"-F", "-e", "marker-text-only-here"}); err != nil || len(ids) != 0 {
		t.Fatalf("the working tree was searched: %v, %v", ids, err)
	}
	spGit(t, f.top, "add", "--", f.gitPath("provenance/"+spH+".yml"))
	if ids, err := stagedGrepIDs(f.r, []string{"-F", "-e", "marker-text-only-here"}); err != nil || !reflect.DeepEqual(ids, []string{spH}) {
		t.Fatalf("the staged file was not found: %v, %v", ids, err)
	}
}

func TestStagedGrepIDsInANestedConfig(t *testing.T) {
	f := newSpFix(t, "packages/service")
	ids, err := stagedGrepIDs(f.r, []string{"-F", "-e", "implements: " + spA})
	if err != nil || !reflect.DeepEqual(ids, []string{spC}) {
		t.Fatalf("ids = %v, err = %v", ids, err)
	}
}

func TestStagedChildren(t *testing.T) {
	f := newSpFix(t, "")
	if got, err := stagedChildren(f.r, spA); err != nil || !reflect.DeepEqual(got, []string{spC}) {
		t.Fatalf("children of A = %v, %v (B only mentions A in related)", got, err)
	}
	if got, err := stagedChildren(f.r, spC); err != nil || len(got) != 0 {
		t.Fatalf("children of C = %v, %v", got, err)
	}
	// The index decides: C staged as the child of B instead.
	r, doc, err := f.store.Load(spC)
	if err != nil {
		t.Fatal(err)
	}
	r.Implements = spB
	if err := f.store.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	if got, _ := stagedChildren(f.r, spB); len(got) != 0 {
		t.Fatalf("the working tree was read: %v", got)
	}
	spGit(t, f.top, "add", "--", f.gitPath(f.recordPath(spC)))
	if got, _ := stagedChildren(f.r, spB); !reflect.DeepEqual(got, []string{spC}) {
		t.Fatalf("children of B = %v", got)
	}
	if got, _ := stagedChildren(f.r, spA); len(got) != 0 {
		t.Fatalf("children of A = %v", got)
	}
	// Two children come back in the order git lists them.
	r2, doc2, _ := f.store.Load(spH)
	r2.Implements = spB
	if err := f.store.Save(r2, doc2); err != nil {
		t.Fatal(err)
	}
	spGit(t, f.top, "add", "--", f.gitPath(f.recordPath(spH)))
	if got, _ := stagedChildren(f.r, spB); !reflect.DeepEqual(got, []string{spC, spH}) {
		t.Fatalf("children of B = %v", got)
	}
}

func TestStagedLocked(t *testing.T) {
	f := newSpFix(t, "")
	if got, err := stagedLocked(f.r); err != nil || !reflect.DeepEqual(got, []string{spL}) {
		t.Fatalf("locked = %v, %v", got, err)
	}
	// A file that says locked: false is a candidate that is not kept.
	body := readFile(t, filepath.Join(f.cfgDir, "provenance", spB+".yml"))
	if !strings.Contains(body, "locked:") {
		body += "locked: false\n"
	}
	f.stage(map[string]string{"provenance/" + spB + ".yml": strings.Replace(body, "locked: true", "locked: false", 1)})
	if got, err := stagedLocked(f.r); err != nil || !reflect.DeepEqual(got, []string{spL}) {
		t.Fatalf("locked = %v, %v", got, err)
	}
	// Locking H in the index adds it, after L in path order.
	r, doc, _ := f.store.Load(spH)
	r.Locked = true
	if err := f.store.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	if got, _ := stagedLocked(f.r); !reflect.DeepEqual(got, []string{spL}) {
		t.Fatalf("the working tree was read: %v", got)
	}
	spGit(t, f.top, "add", "--", f.gitPath(f.recordPath(spH)))
	if got, _ := stagedLocked(f.r); !reflect.DeepEqual(got, []string{spL, spH}) {
		t.Fatalf("locked = %v", got)
	}
}

func TestStagedIndexFiles(t *testing.T) {
	f := newSpFix(t, "")
	f.put("untracked.txt", "u\n")
	f.stage(map[string]string{"new/staged.txt": "s\n"})
	files, err := stagedIndexFiles(f.r)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{".provenance.yml", "src/a.go", "docs/with space/odd name.txt", "new/staged.txt",
		record.ManifestPath, "provenance/" + spA + ".yml"} {
		if !files[want] {
			t.Errorf("%q is not listed", want)
		}
	}
	if files["untracked.txt"] {
		t.Error("an untracked file is listed")
	}
	for k, v := range files {
		if !v || k == "" || strings.Contains(k, "\\") || strings.HasPrefix(k, "/") {
			t.Errorf("bad entry %q: %v", k, v)
		}
	}
	// A file removed from the working tree is still in the index; one removed
	// from the index is gone.
	os.Remove(filepath.Join(f.cfgDir, "src", "a.go"))
	f.rm("src/b.go")
	files, _ = stagedIndexFiles(f.r)
	if !files["src/a.go"] || files["src/b.go"] {
		t.Errorf("src/a.go %v, src/b.go %v", files["src/a.go"], files["src/b.go"])
	}
}

func TestStagedIndexFilesBelowTheTopLevel(t *testing.T) {
	f := newSpFix(t, "packages/service")
	f.stage(map[string]string{"../elsewhere.txt": "outside the config's directory\n"})
	files, err := stagedIndexFiles(f.r)
	if err != nil {
		t.Fatal(err)
	}
	if !files["src/a.go"] || !files[".provenance.yml"] {
		t.Errorf("paths are not relative to the repo root: %v", files)
	}
	for k := range files {
		if strings.HasPrefix(k, "packages/") || strings.HasPrefix(k, "..") || k == "elsewhere.txt" {
			t.Errorf("a path outside the repo root: %q", k)
		}
	}
}

func TestStagedIndexFilesError(t *testing.T) {
	r := &repo{Root: filepath.Join(t.TempDir(), "does", "not", "exist"), Config: config{Dir: "provenance"}}
	files, err := stagedIndexFiles(r)
	if err == nil || files != nil {
		t.Fatalf("%v, %v", files, err)
	}
}

func TestStagedBaseFiles(t *testing.T) {
	all := map[string]bool{".provenance.yml": true, ".linespec.yml": true, manifestPath: true, "custom.yml": true, "src/a.go": true}
	cases := []struct {
		name    string
		cfgPath string
		indexed map[string]bool
		want    []string
	}{
		{"default config name is not repeated", "/repo/.provenance.yml", all, []string{".provenance.yml", ".linespec.yml", manifestPath}},
		{"a custom config comes first", "/repo/custom.yml", all, []string{"custom.yml", ".provenance.yml", ".linespec.yml", manifestPath}},
		{"no config path", "", all, []string{".provenance.yml", ".linespec.yml", manifestPath}},
		{"only the indexed ones", "/repo/custom.yml", map[string]bool{manifestPath: true, "custom.yml": true}, []string{"custom.yml", manifestPath}},
		{"false is not indexed", "", map[string]bool{".provenance.yml": false, ".linespec.yml": true}, []string{".linespec.yml"}},
		{"nothing", "", map[string]bool{"src/a.go": true}, nil},
		{"a config in another directory does not count", "", map[string]bool{"sub/.provenance.yml": true}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := &repo{ConfigPath: c.cfgPath, Config: config{Dir: "provenance"}}
			got := stagedBaseFiles(r, c.indexed)
			if len(got) == 0 && len(c.want) == 0 {
				return
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestStagedRecordFiles(t *testing.T) {
	r := &repo{Config: config{Dir: "provenance"}}
	idx := map[string]bool{
		"provenance/prov-2026-0000a001.yml":                                true,
		"provenance/.versions/prov-2026-0000a001/1-aa.yml":                 true,
		"provenance/.versions/prov-2026-0000a001/2-bb.yml":                 true,
		"provenance/.versions/prov-2026-0000a001/pins.jsonl":               true,
		"provenance/prov-2026-0000a0011.yml":                               true,
		"provenance/.versions/prov-2026-0000a0011/1-cc.yml":                true,
		"provenance/prov-2026-0000a002.yml":                                false,
		"provenance/.versions/prov-2026-0000a002/1-dd.yml":                 true,
		"provenance/prov-2026-0000a003.yml":                                true,
		"provenance/prov-2026-0000a005.yml":                                true,
		"src/prov-2026-0000a001.yml":                                       true,
		"provenance/notes/prov-2026-0000a003.yml":                          true,
		"other/.versions/prov-2026-0000a003/1-ee.yml":                      true,
		"provenance/.versions/prov-2026-0000a003x/1-ff.yml":                true,
		"provenance/.versions/prov-2026-0000a005/1-gg.yml/nested/file.yml": true,
	}
	got := stagedRecordFiles(r, []string{"prov-2026-0000a001", "prov-2026-0000a002", "prov-2026-0000a003", "prov-2026-0000a004", "prov-2026-0000a005"}, idx)
	want := []string{
		"provenance/.versions/prov-2026-0000a001/1-aa.yml",
		"provenance/.versions/prov-2026-0000a001/2-bb.yml",
		"provenance/.versions/prov-2026-0000a001/pins.jsonl",
		"provenance/prov-2026-0000a001.yml",
		"provenance/.versions/prov-2026-0000a002/1-dd.yml",
		"provenance/prov-2026-0000a003.yml",
		"provenance/.versions/prov-2026-0000a005/1-gg.yml/nested/file.yml",
		"provenance/prov-2026-0000a005.yml",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := stagedRecordFiles(r, nil, idx); len(got) != 0 {
		t.Errorf("no ids: %v", got)
	}
	if got := stagedRecordFiles(r, []string{"prov-2026-0000a004"}, idx); len(got) != 0 {
		t.Errorf("an id with no indexed file: %v", got)
	}
}

func TestStagedRecordFilesUsesTheConfigDirectory(t *testing.T) {
	r := &repo{Config: config{Dir: "records"}}
	idx := map[string]bool{"records/prov-2026-0000a001.yml": true, "provenance/prov-2026-0000a001.yml": true, "records/.versions/prov-2026-0000a001/1-aa.yml": true}
	got := stagedRecordFiles(r, []string{"prov-2026-0000a001"}, idx)
	want := []string{"records/.versions/prov-2026-0000a001/1-aa.yml", "records/prov-2026-0000a001.yml"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func spSet(ss []string) map[string]bool {
	m := map[string]bool{}
	for _, s := range ss {
		m[s] = true
	}
	return m
}

func TestStagedScopeFiles(t *testing.T) {
	f := newSpFix(t, "")
	idx, err := stagedIndexFiles(f.r)
	if err != nil {
		t.Fatal(err)
	}
	// A: one exact scope entry that is indexed, one more, and a spec.
	got, err := stagedScopeFiles(f.r, []string{spA}, idx)
	if err != nil || !reflect.DeepEqual(got, []string{"src/a.go", "tests/a_test.sh", "tests/a_test.sh"}) {
		t.Fatalf("A: %v, %v", got, err)
	}
	// G: a glob and a regex name the files that match.
	got, err = stagedScopeFiles(f.r, []string{spG}, idx)
	if err != nil || !reflect.DeepEqual(spSet(got), spSet([]string{"globs/d/x.md", "rx/one.txt"})) {
		t.Fatalf("G: %v, %v", got, err)
	}
	// Ids it cannot read are skipped; nothing is listed for them.
	got, err = stagedScopeFiles(f.r, []string{"prov-2026-0000ffff", spB}, idx)
	if err != nil || !reflect.DeepEqual(got, []string{"src/b.go"}) {
		t.Fatalf("unreadable id: %v, %v", got, err)
	}
	// An entry that names no indexed file is not listed.
	if got, err := stagedScopeFiles(f.r, []string{spB}, map[string]bool{"src/b.go": false, "src/a.go": true}); err != nil || len(got) != 0 {
		t.Fatalf("false value: %v, %v", got, err)
	}
	if got, err := stagedScopeFiles(f.r, []string{spA}, map[string]bool{}); err != nil || len(got) != 0 {
		t.Fatalf("nothing indexed: %v, %v", got, err)
	}
	// Forbidden entries are listed too.
	r, doc, _ := f.store.Load(spH)
	r.ForbiddenScope = []string{"docs/**", "src/c.go"}
	if err := f.store.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	spGit(t, f.top, "add", "--", f.gitPath(f.recordPath(spH)))
	got, err = stagedScopeFiles(f.r, []string{spH}, idx)
	if err != nil || !reflect.DeepEqual(spSet(got), spSet([]string{"src/h.go", "docs/with space/odd name.txt", "src/c.go"})) {
		t.Fatalf("H: %v, %v", got, err)
	}
	// A pattern that is not a valid regex is an error.
	r, doc, _ = f.store.Load(spH)
	r.AffectedScope = []string{"re:("}
	if err := f.store.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	spGit(t, f.top, "add", "--", f.gitPath(f.recordPath(spH)))
	if got, err := stagedScopeFiles(f.r, []string{spH}, idx); err == nil || got != nil {
		t.Fatalf("bad regex: %v, %v", got, err)
	}
}

func TestStagedNeededFiles(t *testing.T) {
	f := newSpFix(t, "")
	snapshot := func(id string) []string {
		out := spGit(t, f.top, "ls-files", "--", "provenance/.versions/"+id)
		return strings.Fields(out)
	}
	got, err := stagedNeededFiles(f.r, []string{spB})
	if err != nil {
		t.Fatal(err)
	}
	want := append([]string{".provenance.yml", record.ManifestPath, "provenance/" + spB + ".yml", "src/b.go"}, snapshot(spB)...)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("B:\n got %v\nwant %v", got, want)
	}

	got, err = stagedNeededFiles(f.r, []string{spA, spC, spL})
	if err != nil {
		t.Fatal(err)
	}
	want = []string{".provenance.yml", record.ManifestPath, "src/a.go", "tests/a_test.sh", "locked/l.txt"}
	for _, id := range []string{spA, spC, spL} {
		want = append(want, "provenance/"+id+".yml")
		want = append(want, snapshot(id)...)
	}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("A, C, L:\n got %v\nwant %v", got, want)
	}
	if !sort.StringsAreSorted(got) {
		t.Error("not sorted")
	}
	for i := 1; i < len(got); i++ {
		if got[i] == got[i-1] {
			t.Errorf("duplicate %s", got[i])
		}
	}
	// Nothing of the other records.
	for _, p := range got {
		if strings.Contains(p, spB) || strings.Contains(p, spH) || p == "README.md" || p == "src/b.go" {
			t.Errorf("%s belongs to a record outside the ids", p)
		}
	}
	// No ids: only the config and the manifest.
	got, err = stagedNeededFiles(f.r, nil)
	if err != nil || !reflect.DeepEqual(got, []string{".provenance.yml", record.ManifestPath}) {
		t.Fatalf("no ids: %v, %v", got, err)
	}
}

func TestStagedNeededFilesErrors(t *testing.T) {
	f := newSpFix(t, "")
	r, doc, _ := f.store.Load(spH)
	r.AffectedScope = []string{"re:("}
	if err := f.store.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	spGit(t, f.top, "add", "--", f.gitPath(f.recordPath(spH)))
	if got, err := stagedNeededFiles(f.r, []string{spH}); err == nil || got != nil {
		t.Fatalf("scope error: %v, %v", got, err)
	}
	bad := &repo{Root: filepath.Join(t.TempDir(), "gone"), Config: config{Dir: "provenance"}}
	if got, err := stagedNeededFiles(bad, []string{spH}); err == nil || got != nil {
		t.Fatalf("index error: %v, %v", got, err)
	}
}

func TestStagedRecordIDs(t *testing.T) {
	f := newSpFix(t, "")
	ids := func(paths []string, msg string) []string {
		t.Helper()
		got, err := stagedRecordIDs(f.r, paths, msg)
		if err != nil {
			t.Fatalf("stagedRecordIDs(%v, %q): %v", paths, msg, err)
		}
		return got
	}
	rp := func(id string) string { return "provenance/" + id + ".yml" }
	locked := []string{spL}

	// Code only, one tag: the tagged record, its child and the locked records.
	if got, want := ids([]string{"src/a.go"}, "x ["+spA+"]"), []string{spA, spC, spL}; !reflect.DeepEqual(got, want) {
		t.Errorf("tag A: %v, want %v", got, want)
	}
	// A child: its parent comes along.
	if got, want := ids([]string{"src/c.go"}, "x ["+spC+"]"), []string{spA, spC, spL}; !reflect.DeepEqual(got, want) {
		t.Errorf("tag C: %v, want %v", got, want)
	}
	// A related record, readable or not.
	if got, want := ids(nil, "x ["+spB+"]"), []string{spA, spB, spL}; !reflect.DeepEqual(got, want) {
		t.Errorf("tag B: %v, want %v", got, want)
	}
	// A versioned tag counts by its id.
	if got, want := ids(nil, "x ["+spG+"@1]"), []string{spL, spG}; !reflect.DeepEqual(got, want) {
		t.Errorf("tag G@1: %v, want %v", got, want)
	}
	// Nothing tagged, nothing staged: only the locked records.
	if got := ids(nil, "nothing"); !reflect.DeepEqual(got, locked) {
		t.Errorf("no tag: %v, want %v", got, locked)
	}
	// Staged record files and snapshot files count by their ids.
	snap := strings.Fields(spGit(t, f.top, "ls-files", "--", "provenance/.versions/"+spH))[0]
	if got, want := ids([]string{rp(spH), snap, "src/b.go", "README.md", "provenance/notes.txt", "provenance/.versions/"}, "x"), []string{spL, spH}; !reflect.DeepEqual(got, want) {
		t.Errorf("staged H: %v, want %v", got, want)
	}
	if got, want := ids([]string{snap}, "x"), []string{spL, spH}; !reflect.DeepEqual(got, want) {
		t.Errorf("staged snapshot of H: %v, want %v", got, want)
	}
	// Two tags and a staged record, with a duplicate: sorted, no duplicates.
	if got, want := ids([]string{rp(spC)}, "x ["+spG+"] ["+spA+"] ["+spA+"@1]"), []string{spA, spC, spL, spG}; !reflect.DeepEqual(got, want) {
		t.Errorf("mixed: %v, want %v", got, want)
	}
	// A staged record file that was deleted is included by its id.
	f.rm(rp(spI))
	if got, want := ids([]string{rp(spI)}, "x"), []string{spI, spL}; !reflect.DeepEqual(got, want) {
		t.Errorf("deleted record: %v, want %v", got, want)
	}
}

func TestStagedRecordIDsErrors(t *testing.T) {
	f := newSpFix(t, "")
	_, err := stagedRecordIDs(f.r, nil, "x [prov-2026-0000ffff]")
	if err == nil || err.Error() != "tag prov-2026-0000ffff has no record file in the staged index" {
		t.Errorf("unknown tag: %v", err)
	}
	// An alias is not a record file.
	if _, err := stagedRecordIDs(f.r, nil, "x ["+spAlias+"]"); err == nil || err.Error() != "tag "+spAlias+" has no record file in the staged index" {
		t.Errorf("alias tag: %v", err)
	}
	// A tagged record that is gone from the index.
	f.rm("provenance/" + spB + ".yml")
	if _, err := stagedRecordIDs(f.r, nil, "x ["+spB+"]"); err == nil || err.Error() != "tag "+spB+" has no record file in the staged index" {
		t.Errorf("deleted tagged record: %v", err)
	}
}

func TestStagedRecordIDsParents(t *testing.T) {
	f := newSpFix(t, "")
	mkRecord := func(id string, edit func(r *record.Record)) {
		r := &record.Record{Schema: 2, ID: id, Title: "R", Type: record.TypeImprint, Status: record.StatusDraft, Version: 1,
			CreatedAt: "2026-11-01", Author: "a@b", Intent: "x", Constraints: []string{"c"}}
		edit(r)
		if err := f.store.Save(r, nil); err != nil {
			t.Fatal(err)
		}
		f.addAll(f.recordPath(id))
	}
	// A parent that has no record in the index.
	mkRecord("prov-2026-0000bb10", func(r *record.Record) { r.Implements, r.ImplementsVersion = "prov-2026-0000bb11", 1 })
	_, err := stagedRecordIDs(f.r, nil, "x [prov-2026-0000bb10]")
	if err == nil || err.Error() != "parent prov-2026-0000bb11 of prov-2026-0000bb10 has no record file in the staged index" {
		t.Errorf("missing parent: %v", err)
	}
	// A parent kept elsewhere (implements_repo or implements_uri) is not looked for.
	mkRecord("prov-2026-0000bb12", func(r *record.Record) {
		r.Implements, r.ImplementsVersion, r.ImplementsRepo = "prov-2026-0000bb13", 1, "shared"
	})
	got, err := stagedRecordIDs(f.r, nil, "x [prov-2026-0000bb12]")
	if err != nil || !reflect.DeepEqual(got, []string{spL, "prov-2026-0000bb12"}) {
		t.Errorf("implements_repo: %v, %v", got, err)
	}
	mkRecord("prov-2026-0000bb14", func(r *record.Record) {
		r.Implements, r.ImplementsVersion = "prov-2026-0000bb15", 1
		r.ImplementsURI = "at://did:plc:abc/dev.provisio.provenance.record/prov-2026-0000bb15"
	})
	got, err = stagedRecordIDs(f.r, nil, "x [prov-2026-0000bb14]")
	if err != nil || !reflect.DeepEqual(got, []string{spL, "prov-2026-0000bb14"}) {
		t.Errorf("implements_uri: %v, %v", got, err)
	}
	// A related id with no record is skipped without an error.
	mkRecord("prov-2026-0000bb16", func(r *record.Record) {
		r.Type = record.TypeBlueprint
		r.Related = []string{"prov-2026-0000bb17", spG}
	})
	got, err = stagedRecordIDs(f.r, nil, "x [prov-2026-0000bb16]")
	if err != nil || !reflect.DeepEqual(got, []string{spL, spG, "prov-2026-0000bb16"}) {
		t.Errorf("related: %v, %v", got, err)
	}
}

func TestStagedRecordIDsSchemaOne(t *testing.T) {
	f := newSpFix(t, "")
	f.stage(map[string]string{"provenance/prov-2026-0000bb20.yml": v1("prov-2026-0000bb20", "blueprint", "draft", "")})
	_, err := stagedRecordIDs(f.r, []string{"provenance/prov-2026-0000bb20.yml"}, "x")
	if err == nil || err.Error() != "record prov-2026-0000bb20 uses schema 1" {
		t.Errorf("staged v1 record: %v", err)
	}
	if _, err := stagedRecordIDs(f.r, nil, "x [prov-2026-0000bb20]"); err == nil || err.Error() != "record prov-2026-0000bb20 uses schema 1" {
		t.Errorf("tagged v1 record: %v", err)
	}
}

func TestStagedRecordIDsReadTheIndex(t *testing.T) {
	f := newSpFix(t, "")
	// Unstaged: the working tree has a new child of G, the index does not.
	r := &record.Record{Schema: 2, ID: "prov-2026-0000bb30", Title: "R", Type: record.TypeImprint, Status: record.StatusDraft, Version: 1,
		CreatedAt: "2026-11-01", Author: "a@b", Intent: "x", Constraints: []string{"c"}, Implements: spG, ImplementsVersion: 1}
	if err := f.store.Save(r, nil); err != nil {
		t.Fatal(err)
	}
	got, err := stagedRecordIDs(f.r, nil, "x ["+spG+"]")
	if err != nil || !reflect.DeepEqual(got, []string{spL, spG}) {
		t.Fatalf("an unstaged record was seen: %v, %v", got, err)
	}
	f.addAll(f.recordPath(r.ID))
	got, err = stagedRecordIDs(f.r, nil, "x ["+spG+"]")
	if err != nil || !reflect.DeepEqual(got, []string{spL, spG, "prov-2026-0000bb30"}) {
		t.Fatalf("the staged child was not seen: %v, %v", got, err)
	}
}

func TestStagedCheckout(t *testing.T) {
	f := newSpFix(t, "")
	// Stage an edit, then change the working tree again: the index wins.
	f.stage(map[string]string{"src/a.go": "package a // staged\n"})
	f.put("src/a.go", "package a // working tree\n")
	dest := t.TempDir()
	if err := stagedCheckout(f.r, f.top, dest, "", []string{"src/a.go", ".provenance.yml"}); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, filepath.Join(dest, "src", "a.go")); got != "package a // staged\n" {
		t.Errorf("a.go = %q, want the staged content", got)
	}
	if _, err := os.Stat(filepath.Join(dest, ".provenance.yml")); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "src", "b.go")); !os.IsNotExist(err) {
		t.Errorf("a file that was not asked for was written (stat err %v)", err)
	}
	// No files: nothing is done.
	empty := filepath.Join(t.TempDir(), "never-created")
	if err := stagedCheckout(f.r, f.top, empty, "", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(empty); !os.IsNotExist(err) {
		t.Errorf("an empty file list created %s", empty)
	}
	// A file that is not in the index is an error.
	if err := stagedCheckout(f.r, f.top, t.TempDir(), "", []string{"no/such/file"}); err == nil {
		t.Error("a path that is not in the index passed")
	}
}

func TestStagedCheckoutPrefix(t *testing.T) {
	f := newSpFix(t, "packages/service")
	dest := t.TempDir()
	if err := stagedCheckout(f.r, f.top, dest, "packages/service/", []string{"src/a.go", "tests/a_test.sh"}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"src/a.go", "tests/a_test.sh"} {
		if _, err := os.Stat(filepath.Join(dest, "packages", "service", filepath.FromSlash(p))); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestStagedCheckoutInChunks(t *testing.T) {
	f := newSpFix(t, "")
	files := map[string]string{}
	var names []string
	for i := 0; i < 450; i++ {
		n := fmt.Sprintf("bulk/f%03d.txt", i)
		files[n] = n + "\n"
		names = append(names, n)
	}
	f.stage(files)
	dest := t.TempDir()
	if err := stagedCheckout(f.r, f.top, dest, "", names); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		if got := readFile(t, filepath.Join(dest, filepath.FromSlash(n))); got != n+"\n" {
			t.Fatalf("%s = %q", n, got)
		}
	}
	// The first failing chunk ends the run: no later chunk is checked out.
	dest = t.TempDir()
	bad := append([]string{"bulk/missing.txt"}, names...)
	if err := stagedCheckout(f.r, f.top, dest, "", bad); err == nil {
		t.Fatal("a missing path in the first chunk passed")
	}
	if _, err := os.Stat(filepath.Join(dest, "bulk", names[449][len("bulk/"):])); !os.IsNotExist(err) {
		t.Errorf("a later chunk was checked out after the first failed (stat err %v)", err)
	}
}

func spTreeFiles(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		if rel == "." {
			return nil
		}
		if info.IsDir() {
			rel += "/"
		}
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(out)
	return out
}

func TestStagedSparseTreeAtTheTopLevel(t *testing.T) {
	f := newSpFix(t, "")
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	f.stage(map[string]string{"src/a.go": "package a // staged\n"})
	f.put("src/a.go", "working tree\n")
	path, cleanup, err := stagedSparseTree(f.r, []string{"src/a.go", ".provenance.yml", "tests/a_test.sh"})
	if err != nil {
		t.Fatal(err)
	}
	if cleanup == nil {
		t.Fatal("no cleanup function")
	}
	if filepath.Dir(path) != tmp || !strings.HasPrefix(filepath.Base(path), "provenance-staged-") {
		t.Errorf("path %q: want a provenance-staged-* directory in %s", path, tmp)
	}
	want := []string{".provenance.yml", "src/", "src/a.go", "tests/", "tests/a_test.sh"}
	if got := spTreeFiles(t, path); !reflect.DeepEqual(got, want) {
		t.Errorf("tree holds %v, want %v", got, want)
	}
	if got := readFile(t, filepath.Join(path, "src", "a.go")); got != "package a // staged\n" {
		t.Errorf("a.go = %q", got)
	}
	cleanup()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("cleanup left %s (stat err %v)", path, err)
	}
}

func TestStagedSparseTreeBelowTheTopLevel(t *testing.T) {
	f := newSpFix(t, "packages/service")
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	path, cleanup, err := stagedSparseTree(f.r, []string{"src/a.go", ".provenance.yml"})
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	sep := string(os.PathSeparator)
	if !strings.HasSuffix(path, sep+"packages"+sep+"service"+sep) {
		t.Errorf("path %q keeps no trailing separator after the prefix", path)
	}
	root := filepath.Dir(filepath.Dir(filepath.Clean(path)))
	if filepath.Dir(root) != tmp || !strings.HasPrefix(filepath.Base(root), "provenance-staged-") {
		t.Errorf("the temporary directory is %q, want a provenance-staged-* directory in %s", root, tmp)
	}
	if st, err := os.Stat(path); err != nil || !st.IsDir() {
		t.Errorf("the returned path is not a directory: %v", err)
	}
	if got, want := spTreeFiles(t, root), []string{"packages/", "packages/service/", "packages/service/.provenance.yml", "packages/service/src/", "packages/service/src/a.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("tree holds %v, want %v", got, want)
	}
	cleanup()
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("cleanup left %s", root)
	}
}

func TestStagedSparseTreeEmptyFileListStillMakesTheDirectory(t *testing.T) {
	f := newSpFix(t, "packages/service")
	t.Setenv("TMPDIR", t.TempDir())
	path, cleanup, err := stagedSparseTree(f.r, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if st, err := os.Stat(path); err != nil || !st.IsDir() {
		t.Fatalf("%s: %v", path, err)
	}
}

func TestStagedSparseTreeErrors(t *testing.T) {
	f := newSpFix(t, "")
	// The temporary directory cannot be made.
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	path, cleanup, err := stagedSparseTree(f.r, []string{"src/a.go"})
	if err == nil || path != "" || cleanup != nil {
		t.Errorf("no temp dir: %q, %v, %v", path, cleanup != nil, err)
	}
	// A git command fails: the temporary directory is removed.
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	bad := &repo{Root: filepath.Join(t.TempDir(), "gone"), Config: config{Dir: "provenance"}}
	path, cleanup, err = stagedSparseTree(bad, []string{"src/a.go"})
	if err == nil || path != "" || cleanup != nil {
		t.Errorf("git failure: %q, %v, %v", path, cleanup != nil, err)
	}
	// stagedCheckout fails (a file that is not in the index).
	path, cleanup, err = stagedSparseTree(f.r, []string{"no/such/file"})
	if err == nil || path != "" || cleanup != nil {
		t.Errorf("checkout failure: %q, %v, %v", path, cleanup != nil, err)
	}
	entries, _ := os.ReadDir(tmp)
	if len(entries) != 0 {
		t.Errorf("failed calls left %d entries in the temporary location", len(entries))
	}
}

// TestStagedSparseTreeFeedsCheckChange: a tree built from the files the
// needed-files list names is enough for checkChange, with the repo root as
// the cache root of the store.
func TestStagedSparseTreeFeedsCheckChange(t *testing.T) {
	f := newSpFix(t, "")
	f.stage(map[string]string{"src/b.go": "package b // changed\n"})
	paths, _ := stagedPaths(f.r)
	ids, err := stagedRecordIDs(f.r, paths, "Change b ["+spB+"]")
	if err != nil {
		t.Fatal(err)
	}
	files, err := stagedNeededFiles(f.r, ids)
	if err != nil {
		t.Fatal(err)
	}
	tree, cleanup, err := stagedSparseTree(f.r, files)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	ids2 := map[string]bool{}
	for _, id := range ids {
		ids2[id] = true
	}
	sparse, err := checkChange(f.r, "HEAD", tree, paths, "Change b ["+spB+"]", ids2)
	if err != nil {
		t.Fatal(err)
	}
	full, err := checkChange(f.r, "HEAD", tree, paths, "Change b ["+spB+"]")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(spNorm(sparse), spNorm(full)) {
		t.Errorf("with and without manifestIDs:\n%s\n%s", spDump(sparse), spDump(full))
	}
}
