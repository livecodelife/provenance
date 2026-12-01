package lint

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/livecodelife/provenance/record"
)

// midRepo has five records with snapshots (A to E), one draft with none (F) and
// a correct version manifest.
type midRepo struct {
	s     *record.FilesStore
	ids   map[string]string // letter -> id
	lines []record.ManifestLine
}

func newMidRepo(t *testing.T) *midRepo {
	t.Helper()
	m := &midRepo{s: &record.FilesStore{Root: t.TempDir()}, ids: map[string]string{}}
	for i, l := range []string{"A", "B", "C", "D", "E", "F"} {
		id := fmt.Sprintf("prov-2026-0000a%03d", i+1)
		m.ids[l] = id
		r := newRecord(id, record.StatusOpen)
		r.Title = "Record " + l
		if l == "F" {
			r.Status = record.StatusDraft
			if err := m.s.Save(r, nil); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if _, err := record.Commit(m.s, r, nil, record.Bump{Author: "a@b"}); err != nil {
			t.Fatal(err)
		}
	}
	// Give C a second version so a stale manifest line can differ in version.
	r, doc, err := m.s.Load(m.ids["C"])
	if err != nil {
		t.Fatal(err)
	}
	r.Constraints = append(r.Constraints, "More")
	if _, err := record.Commit(m.s, r, doc, record.Bump{Reason: "more", Author: "a@b"}); err != nil {
		t.Fatal(err)
	}
	m.lines, err = record.BuildManifest(m.s)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.lines) != 5 {
		t.Fatalf("manifest lines: %v", m.lines)
	}
	m.write(t, m.lines)
	return m
}

func (m *midRepo) write(t *testing.T, lines []record.ManifestLine) {
	t.Helper()
	writeManifest(t, m.s, record.MarshalManifest(lines))
}

func (m *midRepo) line(l string) record.ManifestLine {
	for _, x := range m.lines {
		if x.ID == m.ids[l] {
			return x
		}
	}
	panic("no line for " + l)
}

func (m *midRepo) set(letters ...string) map[string]bool {
	out := map[string]bool{}
	for _, l := range letters {
		out[m.ids[l]] = true
	}
	return out
}

// manifestRun lints with the manifest checked and returns the manifest issues.
func (m *midRepo) manifestRun(t *testing.T, path string, ids map[string]bool) ([]Issue, error) {
	t.Helper()
	res, err := Lint(m.s, Options{Root: m.s.Root, ManifestPath: path, ManifestIDs: ids})
	if err != nil {
		return nil, err
	}
	var out []Issue
	for _, i := range res.Issues {
		if i.Field == "manifest" {
			out = append(out, i)
		}
	}
	return out, nil
}

func (m *midRepo) mustRun(t *testing.T, ids map[string]bool) []Issue {
	t.Helper()
	got, err := m.manifestRun(t, record.ManifestPath, ids)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func onlyAbout(issues []Issue, ids map[string]bool) []Issue {
	var out []Issue
	for _, i := range issues {
		if i.RecordID != "" && ids[i.RecordID] {
			out = append(out, i)
		}
	}
	return out
}

func TestManifestIDsMatchingManifestYieldsNothing(t *testing.T) {
	m := newMidRepo(t)
	for name, ids := range map[string]map[string]bool{
		"nil": nil, "empty": {}, "one": m.set("A"), "all": m.set("A", "B", "C", "D", "E", "F"),
	} {
		if got := m.mustRun(t, ids); len(got) != 0 {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestManifestIDsRestrictBothDirections(t *testing.T) {
	m := newMidRepo(t)
	ghost, noFile := "prov-2026-0000ffff", "prov-2026-0000fffe"
	stale := append([]record.ManifestLine(nil), m.lines...)
	for i := range stale {
		switch stale[i].ID {
		case m.ids["C"]:
			stale[i].Version = 7 // stale version
		case m.ids["D"]:
			stale[i].ContentHash = "sha256:00" // stale hash
		}
	}
	var dropped []record.ManifestLine // no line for B
	for _, l := range stale {
		if l.ID != m.ids["B"] {
			dropped = append(dropped, l)
		}
	}
	dropped = append(dropped,
		record.ManifestLine{ID: m.ids["F"], Version: 1, ContentHash: "sha256:11"}, // a line, but F has no snapshots
		record.ManifestLine{ID: noFile, Version: 1, ContentHash: "sha256:22"},     // no record file at all
		record.ManifestLine{ID: ghost, Version: 2, ContentHash: "sha256:33"},
	)
	sortLines(dropped)
	m.write(t, dropped)

	full := m.mustRun(t, nil)
	if len(full) != 6 {
		t.Fatalf("the fixture should trip six findings with nil ManifestIDs, got %d: %+v", len(full), full)
	}
	sets := map[string]map[string]bool{
		"B (missing line)":            m.set("B"),
		"C (stale version)":           m.set("C"),
		"D (stale hash)":              m.set("D"),
		"F (line, no snapshots)":      m.set("F"),
		"A and E (clean)":             m.set("A", "E"),
		"B C D":                       m.set("B", "C", "D"),
		"a line whose record is gone": {ghost: true},
		"a line with no record":       {noFile: true, ghost: true},
		"everything":                  {m.ids["A"]: true, m.ids["B"]: true, m.ids["C"]: true, m.ids["D"]: true, m.ids["E"]: true, m.ids["F"]: true, ghost: true, noFile: true},
		"a set holding false":         {m.ids["B"]: false, m.ids["C"]: true},
		"empty":                       {},
	}
	for name, ids := range sets {
		got := m.mustRun(t, ids)
		inSet := map[string]bool{}
		for id, v := range ids {
			if v {
				inSet[id] = true
			}
		}
		want := onlyAbout(full, inSet)
		if len(got) == 0 {
			got = nil
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", name, got, want)
		}
	}
	// Spot checks, so the comparison above cannot pass on two empty lists.
	if got := m.mustRun(t, m.set("B", "C")); len(got) != 2 {
		t.Errorf("B and C: %+v", got)
	}
	if got := m.mustRun(t, map[string]bool{m.ids["B"]: false}); len(got) != 0 {
		t.Errorf("a false entry is not in the set: %+v", got)
	}
}

func TestManifestIDsMessagesAndFields(t *testing.T) {
	m := newMidRepo(t)
	noFile := "prov-2026-0000fffe"
	c := m.line("C")
	stale := []record.ManifestLine{m.line("A")}
	staleC := c
	staleC.Version, staleC.ContentHash = 7, "sha256:00"
	stale = append(stale, staleC, m.line("D"), m.line("E"),
		record.ManifestLine{ID: m.ids["F"], Version: 3, ContentHash: "sha256:11"},
		record.ManifestLine{ID: noFile, Version: 1, ContentHash: "sha256:22"})
	sortLines(stale)
	m.write(t, stale)

	got := m.mustRun(t, m.set("B", "C", "F", "A"))
	got = append(got, m.mustRun(t, map[string]bool{noFile: true})...)
	want := []Issue{
		{Rule: "PROV026", RecordID: m.ids["B"], Field: "manifest", Severity: SeverityError,
			Message: fmt.Sprintf("Version manifest has no line for this record (snapshots are at version %d).", m.line("B").Version)},
		{Rule: "PROV026", RecordID: m.ids["C"], Field: "manifest", Severity: SeverityError,
			Message: fmt.Sprintf("Version manifest says version 7 (sha256:00) but the latest snapshot is version %d (%s).", c.Version, c.ContentHash)},
		{Rule: "PROV026", RecordID: m.ids["F"], Field: "manifest", Severity: SeverityError,
			Message: "Version manifest lists version 3 but this record has no snapshots."},
		{Rule: "PROV026", RecordID: noFile, Field: "manifest", Severity: SeverityError,
			Message: "Version manifest lists " + noFile + ", which has no record file."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
}

func TestManifestIDsMissingFile(t *testing.T) {
	m := newMidRepo(t)
	if err := os.Remove(filepath.Join(m.s.Root, record.ManifestPath)); err != nil {
		t.Fatal(err)
	}
	msg := func(n int) string {
		return fmt.Sprintf("Version manifest %s is missing but %d records have snapshots. Rebuild it from the snapshots.", record.ManifestPath, n)
	}
	cases := []struct {
		name string
		ids  map[string]bool
		want int // 0: no issue
	}{
		{"nil", nil, 5},
		{"all records", m.set("A", "B", "C", "D", "E", "F"), 5},
		{"only records that have snapshots count", m.set("A", "B", "F"), 2},
		{"one", m.set("E"), 1},
		{"a draft only", m.set("F"), 0},
		{"empty set", map[string]bool{}, 0},
		{"false entries", map[string]bool{m.ids["A"]: false}, 0},
	}
	for _, c := range cases {
		got := m.mustRun(t, c.ids)
		if c.want == 0 {
			if len(got) != 0 {
				t.Errorf("%s: %+v", c.name, got)
			}
			continue
		}
		if len(got) != 1 || got[0].RecordID != "" || got[0].Rule != "PROV026" || got[0].Field != "manifest" ||
			got[0].Severity != SeverityError || got[0].Message != msg(c.want) {
			t.Errorf("%s: got %+v, want one repo-level issue %q", c.name, got, msg(c.want))
		}
	}
}

func TestManifestIDsMissingFileAtACustomPath(t *testing.T) {
	m := newMidRepo(t)
	got, err := m.manifestRun(t, "custom/where.jsonl", m.set("A", "B"))
	if err != nil {
		t.Fatal(err)
	}
	want := "Version manifest custom/where.jsonl is missing but 2 records have snapshots. Rebuild it from the snapshots."
	if len(got) != 1 || got[0].Message != want {
		t.Fatalf("got %+v, want %q", got, want)
	}
}

func TestManifestIDsMalformedManifest(t *testing.T) {
	m := newMidRepo(t)
	writeManifest(t, m.s, []byte("garbage\n"))
	_, perr := record.ParseManifest([]byte("garbage\n"))
	if perr == nil {
		t.Fatal("garbage parses")
	}
	want := "Version manifest " + record.ManifestPath + " is malformed: " + perr.Error()
	for name, ids := range map[string]map[string]bool{"nil": nil, "set": m.set("A"), "empty set": {}} {
		got := m.mustRun(t, ids)
		if len(got) != 1 || got[0].RecordID != "" || got[0].Message != want || got[0].Rule != "PROV026" ||
			got[0].Field != "manifest" || got[0].Severity != SeverityError {
			t.Errorf("%s: got %+v, want one repo-level issue %q", name, got, want)
		}
	}
}

func TestManifestIDsUnreadableManifestIsAnError(t *testing.T) {
	m := newMidRepo(t)
	p := filepath.Join(m.s.Root, record.ManifestPath)
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(p, 0o755); err != nil { // reading a directory fails, not with not-exist
		t.Fatal(err)
	}
	for name, ids := range map[string]map[string]bool{"nil": nil, "set": m.set("A")} {
		if _, err := m.manifestRun(t, record.ManifestPath, ids); err == nil {
			t.Errorf("%s: no error for a manifest that cannot be read", name)
		}
	}
}

func TestManifestIDsNilKeepsTheFullCheck(t *testing.T) {
	m := newMidRepo(t)
	stale := append([]record.ManifestLine(nil), m.lines[1:]...) // no line for A
	sortLines(stale)
	m.write(t, stale)
	nilRun := m.mustRun(t, nil)
	if len(nilRun) != 1 || nilRun[0].RecordID != m.ids["A"] {
		t.Fatalf("nil ManifestIDs: %+v", nilRun)
	}
	// A full-set run is the same as nil, issue for issue.
	allRun := m.mustRun(t, m.set("A", "B", "C", "D", "E", "F"))
	if !reflect.DeepEqual(nilRun, allRun) {
		t.Fatalf("\n nil %+v\n all %+v", nilRun, allRun)
	}
}

// failingStore wraps a store and fails chosen calls. It has no LoadRecord.
type failingStore struct {
	record.Store
	listErr     error
	versionsErr map[string]error
	snapshotErr map[string]error
}

func (f *failingStore) List() ([]string, error) {
	if f.listErr != nil {
		return nil, f.listErr
	}
	return f.Store.List()
}

func (f *failingStore) Versions(id string) ([]int, error) {
	if err := f.versionsErr[id]; err != nil {
		return nil, err
	}
	return f.Store.Versions(id)
}

func (f *failingStore) Snapshot(id string, v int) (*record.Snapshot, error) {
	if err := f.snapshotErr[id]; err != nil {
		return nil, err
	}
	return f.Store.Snapshot(id, v)
}

func TestManifestIDsErrorsFromTheStoreAreReturned(t *testing.T) {
	m := newMidRepo(t)
	boom := errors.New("boom")
	cases := map[string]*failingStore{
		"Versions": {Store: m.s, versionsErr: map[string]error{m.ids["B"]: boom}},
		"Snapshot": {Store: m.s, snapshotErr: map[string]error{m.ids["B"]: boom}},
		"List":     {Store: m.s, listErr: boom},
	}
	for name, st := range cases {
		_, err := Lint(st, Options{Root: m.s.Root, ManifestPath: record.ManifestPath, ManifestIDs: m.set("B")})
		if err == nil || !errors.Is(err, boom) {
			t.Errorf("%s: err = %v, want the store's error", name, err)
		}
	}
}

func TestManifestIDsWorksOverAStoreThatOnlyHasTheInterface(t *testing.T) {
	m := newMidRepo(t)
	stale := append([]record.ManifestLine(nil), m.lines[1:]...)
	sortLines(stale)
	m.write(t, stale)
	st := &failingStore{Store: m.s}
	res, err := Lint(st, Options{Root: m.s.Root, ManifestPath: record.ManifestPath, ManifestIDs: m.set("A")})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, i := range res.Issues {
		if i.Field == "manifest" {
			n++
			if i.RecordID != m.ids["A"] || !strings.Contains(i.Message, "no line") {
				t.Errorf("unexpected %+v", i)
			}
		}
	}
	if n != 1 {
		t.Fatalf("%d manifest issues, want 1", n)
	}
}

func sortLines(lines []record.ManifestLine) {
	for i := 1; i < len(lines); i++ {
		for j := i; j > 0 && lines[j].ID < lines[j-1].ID; j-- {
			lines[j], lines[j-1] = lines[j-1], lines[j]
		}
	}
}
