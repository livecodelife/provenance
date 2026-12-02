package lint

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/livecodelife/provenance/record"
)

// TestMain keeps the package's tests away from the user's real parse cache
// directory: unless a test sets its own, the cache lives in a temporary one.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "lint-cache-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("PROVENANCE_CACHE_DIR", filepath.Join(dir, "default"))
	os.Unsetenv("PROVENANCE_NO_CACHE")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// loadOnlyStore hides every method of the wrapped store but the Store
// interface, so it has no LoadRecord.
type loadOnlyStore struct {
	record.Store
	mu    sync.Mutex
	loads int
}

func (s *loadOnlyStore) Load(id string) (*record.Record, *record.Document, error) {
	s.mu.Lock()
	s.loads++
	s.mu.Unlock()
	return s.Store.Load(id)
}

// loadRecordStore has the LoadRecord method and counts both ways in.
type loadRecordStore struct {
	record.Store
	inner       func(id string) (*record.Record, error)
	mu          sync.Mutex
	loadCalls   int
	recordCalls int
	ids         map[string]int
}

func (s *loadRecordStore) Load(id string) (*record.Record, *record.Document, error) {
	s.mu.Lock()
	s.loadCalls++
	s.mu.Unlock()
	return s.Store.Load(id)
}

func (s *loadRecordStore) LoadRecord(id string) (*record.Record, error) {
	s.mu.Lock()
	s.recordCalls++
	if s.ids == nil {
		s.ids = map[string]int{}
	}
	s.ids[id]++
	s.mu.Unlock()
	if s.inner != nil {
		return s.inner(id)
	}
	r, _, err := s.Store.Load(id)
	return r, err
}

// wrongShapeStore has a method called LoadRecord that is not the one Lint asks
// for, so it must be ignored.
type wrongShapeStore struct {
	record.Store
	called int
}

func (s *wrongShapeStore) LoadRecord(id string, extra int) (*record.Record, error) {
	s.called++
	return nil, errors.New("the wrong LoadRecord was called")
}

func ageTree(t *testing.T, root string) {
	t.Helper()
	old := time.Now().Add(-72 * time.Hour).Truncate(time.Second)
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if err := os.Chtimes(p, old, old); err != nil {
				t.Fatal(err)
			}
		}
		return nil
	})
}

func cacheEnv(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "cache")
	t.Setenv("PROVENANCE_CACHE_DIR", dir)
	t.Setenv("PROVENANCE_NO_CACHE", "")
	return dir
}

func idxFiles(dir string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, "*.idx"))
	return m
}

func TestLintResultsAreTheSameWithOrWithoutLoadRecord(t *testing.T) {
	cacheEnv(t)
	s, opts := focusRepo(t)
	ageTree(t, s.Root)

	want, wantErr := Lint(&loadOnlyStore{Store: s}, opts)
	if wantErr != nil {
		t.Fatal(wantErr)
	}
	if len(want.Issues) == 0 {
		t.Fatal("the fixture trips no rule")
	}
	for round := 0; round < 3; round++ { // cold cache, then warm ones
		got, err := Lint(s, opts)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("round %d: files store (LoadRecord through the cache): err %v\n got %+v\nwant %+v", round, err, got, want)
		}
	}
	viaLoad := &loadRecordStore{Store: s}
	if got, err := Lint(viaLoad, opts); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("a store with LoadRecord: err %v\n got %+v\nwant %+v", err, got, want)
	}
	if got, err := Lint(&wrongShapeStore{Store: s}, opts); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("a store with another LoadRecord signature: err %v", err)
	}

	t.Setenv("PROVENANCE_NO_CACHE", "1")
	if got, err := Lint(s, opts); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("PROVENANCE_NO_CACHE: err %v\n got %+v\nwant %+v", err, got, want)
	}
}

func TestLintResultsAreTheSameWhenALaterRunSeesAnEdit(t *testing.T) {
	cacheEnv(t)
	s, opts := focusRepo(t)
	ageTree(t, s.Root)
	if _, err := Lint(s, opts); err != nil {
		t.Fatal(err)
	}
	// Edit a record file (a new constraint, so a new size) and lint again:
	// a warm cache must not hide it.
	ids, _ := s.List()
	r, doc, err := s.Load(ids[0])
	if err != nil {
		t.Fatal(err)
	}
	r.Constraints = append(r.Constraints, "An edit that makes the hash stale")
	if err := s.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	want, err := Lint(&loadOnlyStore{Store: s}, opts)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Lint(s, opts)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("after an edit: err %v\n got %+v\nwant %+v", err, got, want)
	}
	found := false
	for _, i := range got.Issues {
		if i.RecordID == ids[0] && i.Rule == RuleUnbumpedChange {
			found = true
		}
	}
	if !found {
		t.Errorf("the edit of %s was not seen: %+v", ids[0], got.Issues)
	}
}

func TestLintLoadsEachRecordThroughLoadRecordWhenTheStoreHasIt(t *testing.T) {
	s, opts := focusRepo(t)
	ids, _ := s.List()
	st := &loadRecordStore{Store: s}
	if _, err := Lint(st, opts); err != nil {
		t.Fatal(err)
	}
	if st.loadCalls != 0 {
		t.Errorf("Load was called %d times although the store has LoadRecord", st.loadCalls)
	}
	for _, id := range ids {
		if st.ids[id] < 1 {
			t.Errorf("%s was not loaded through LoadRecord", id)
		}
	}
	if st.recordCalls < len(ids) {
		t.Errorf("LoadRecord was called %d times for %d records", st.recordCalls, len(ids))
	}
}

func TestLintFallsBackToLoadWhenTheStoreHasNoLoadRecord(t *testing.T) {
	s, opts := focusRepo(t)
	ids, _ := s.List()
	st := &loadOnlyStore{Store: s}
	if _, err := Lint(st, opts); err != nil {
		t.Fatal(err)
	}
	if st.loads != len(ids) {
		t.Errorf("Load was called %d times for %d records", st.loads, len(ids))
	}
	ws := &wrongShapeStore{Store: &loadOnlyStore{Store: s}}
	if _, err := Lint(ws, opts); err != nil {
		t.Fatalf("a method named LoadRecord with another signature must not be used: %v", err)
	}
	if ws.called != 0 {
		t.Errorf("the wrong LoadRecord was called %d times", ws.called)
	}
}

// A store whose Load fails but whose LoadRecord works is loaded through
// LoadRecord, and the other way round fails as Load fails.
func TestLintPrefersLoadRecord(t *testing.T) {
	s, opts := focusRepo(t)
	want, err := Lint(&loadOnlyStore{Store: s}, opts)
	if err != nil {
		t.Fatal(err)
	}
	st := &brokenLoadStore{loadRecordStore: loadRecordStore{Store: s}}
	got, err := Lint(st, opts)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("err %v; the result differs", err)
	}
}

type brokenLoadStore struct{ loadRecordStore }

func (s *brokenLoadStore) Load(id string) (*record.Record, *record.Document, error) {
	return nil, nil, errors.New("Load must not be used when LoadRecord exists")
}

func TestLintLoadFailureTextIsTheSameThroughEitherMethod(t *testing.T) {
	cacheEnv(t)
	s, opts := focusRepo(t)
	bad := filepath.Join(s.Root, "provenance", "prov-2026-0000bad0.yml")
	if err := os.WriteFile(bad, []byte("id: [broken\n  : :\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ageTree(t, s.Root)

	_, wantErr := Lint(&loadOnlyStore{Store: s}, opts)
	if wantErr == nil {
		t.Fatal("a broken record file did not fail the run")
	}
	for round := 0; round < 2; round++ {
		if _, err := Lint(s, opts); err == nil || err.Error() != wantErr.Error() {
			t.Fatalf("files store, round %d: err = %v, want text %q", round, err, wantErr)
		}
	}
	if _, err := Lint(&loadRecordStore{Store: s}, opts); err == nil || err.Error() != wantErr.Error() {
		t.Fatalf("LoadRecord via Load: err = %v, want text %q", err, wantErr)
	}

	// An injected failure comes back unchanged, whichever method the store has.
	boom := errors.New("cannot read prov-2026-0000f001")
	failing := &loadRecordStore{Store: s, inner: func(id string) (*record.Record, error) {
		if id == "prov-2026-0000f001" {
			return nil, boom
		}
		r, _, err := s.Load(id)
		return r, err
	}}
	os.Remove(bad)
	if _, err := Lint(failing, opts); err == nil || err.Error() != boom.Error() {
		t.Fatalf("injected failure: err = %v", err)
	}
}

// cacheableRepo is a small repository whose records the cache can store: each
// has an associated spec, and every file is aged.
func cacheableRepo(t *testing.T) *record.FilesStore {
	t.Helper()
	root := t.TempDir()
	// Build the fixture with caching off and a scratch cache root, so no
	// cache of the repository itself is opened before the test runs.
	prev, had := os.LookupEnv("PROVENANCE_NO_CACHE")
	os.Setenv("PROVENANCE_NO_CACHE", "1")
	defer func() {
		if had {
			os.Setenv("PROVENANCE_NO_CACHE", prev)
		} else {
			os.Unsetenv("PROVENANCE_NO_CACHE")
		}
	}()
	setup := &record.FilesStore{Root: root, CacheRoot: t.TempDir()}
	for i := 0; i < 4; i++ {
		r := newRecord(fmt.Sprintf("prov-2026-0000d%03d", i), record.StatusOpen)
		r.AffectedScope = []string{fmt.Sprintf("src/f%d.go", i)}
		r.AssociatedSpecs = []record.AssociatedSpec{{Path: "tests/x.sh", Type: "linespec", RunCommand: "sh tests/x.sh"}}
		if _, err := record.Commit(setup, r, nil, record.Bump{Author: "a@b"}); err != nil {
			t.Fatal(err)
		}
	}
	ageTree(t, root)
	return &record.FilesStore{Root: root}
}

func TestLintFlushesTheParseCachesWhenTheRunEnds(t *testing.T) {
	dir := cacheEnv(t)
	s := cacheableRepo(t)
	if _, err := Lint(s, Options{Root: s.Root}); err != nil {
		t.Fatal(err)
	}
	if len(idxFiles(dir)) != 1 {
		t.Fatalf("after a run the cache directory holds %v, want one cache file", idxFiles(dir))
	}
}

func TestLintFlushesTheParseCachesThroughAStoreWithLoadRecord(t *testing.T) {
	dir := cacheEnv(t)
	s := cacheableRepo(t)
	st := &loadRecordStore{Store: s, inner: s.LoadRecord}
	if _, err := Lint(st, Options{Root: s.Root}); err != nil {
		t.Fatal(err)
	}
	if len(idxFiles(dir)) != 1 {
		t.Fatalf("after a run the cache directory holds %v, want one cache file", idxFiles(dir))
	}
}

func TestLintFlushesTheParseCachesWhenTheRunFails(t *testing.T) {
	dir := cacheEnv(t)
	s := cacheableRepo(t)
	if err := os.WriteFile(filepath.Join(s.Root, "provenance", "prov-2026-0000bad0.yml"), []byte("id: [broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Lint(s, Options{Root: s.Root}); err == nil {
		t.Fatal("the broken record did not fail the run")
	}
	if len(idxFiles(dir)) != 1 {
		t.Fatalf("after a failed run the cache directory holds %v, want one cache file", idxFiles(dir))
	}
}

func TestLintKeepsNoStateBetweenRuns(t *testing.T) {
	cacheEnv(t)
	s := cacheableRepo(t)
	opts := Options{Root: s.Root, ManifestPath: record.ManifestPath}
	first, err := Lint(s, opts)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Lint(s, opts)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatalf("two runs differ: err %v\n%+v\n%+v", err, first, second)
	}
	// Touch a file between runs: the next run reflects it.
	ids, _ := s.List()
	r, doc, _ := s.Load(ids[0])
	r.Constraints = append(r.Constraints, "An unbumped edit")
	if err := s.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	third, err := Lint(s, opts)
	if err != nil || reflect.DeepEqual(first, third) {
		t.Fatalf("an edit between runs was not seen (err %v)", err)
	}
}
