package record

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// scStore generates a store with a mix of records: blueprints and imprints,
// with and without specs, locked and implemented ones, several snapshot
// versions. When old is true every file is aged so the cache trusts path keys.
func scStore(t *testing.T, root string, old bool) *FilesStore {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "specs", "a.sh"), []byte("true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, done := icSetup(t, root)
	defer done()
	mk := func(n string, edit func(r *Record)) *Record {
		r := icRecord("prov-2026-0000a"+n, "Record "+n)
		if edit != nil {
			edit(r)
		}
		return r
	}
	recs := []*Record{
		mk("01", func(r *Record) { r.Type = TypeBlueprint }),
		mk("02", func(r *Record) { r.Implements, r.ImplementsVersion = "prov-2026-0000a01", 1 }),
		mk("03", func(r *Record) { r.AssociatedSpecs = nil }),
		mk("04", func(r *Record) { r.Status, r.Locked, r.AssociatedSpecs = StatusImplemented, true, nil }),
		mk("05", func(r *Record) { r.Related = []string{"prov-2026-0000a01"}; r.Aliases = []string{"prov-2026-0000dead"} }),
		mk("06", func(r *Record) { r.ForbiddenScope = []string{"docs/**"} }),
		mk("07", func(r *Record) { r.Status = StatusDraft }),
	}
	for _, r := range recs {
		if err := s.Save(r, nil); err != nil {
			t.Fatal(err)
		}
	}
	base := time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)
	for i, r := range recs {
		if r.Status == StatusDraft {
			continue
		}
		cur, doc, err := s.Load(r.ID)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Commit(s, cur, doc, Bump{Author: "a@b", Now: base.Add(time.Duration(i) * time.Hour)}); err != nil {
			t.Fatal(err)
		}
		if i%2 == 0 {
			cur, doc, _ = s.Load(r.ID)
			cur.Constraints = append(cur.Constraints, "Another constraint")
			if _, err := Commit(s, cur, doc, Bump{Reason: "More", Author: "a@b", Now: base.Add(48 * time.Hour)}); err != nil {
				t.Fatal(err)
			}
		}
	}
	if old {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				icSetTime(t, p, icOld())
			}
			return nil
		})
	}
	return &FilesStore{Root: root}
}

func TestFilesStoreLoadRecordEqualsLoad(t *testing.T) {
	for _, old := range []bool{true, false} {
		name := "fresh files"
		if old {
			name = "aged files"
		}
		t.Run(name, func(t *testing.T) {
			icEnv(t)
			root := icRoot(t)
			s := scStore(t, root, old)
			ids, err := s.List()
			if err != nil || len(ids) < 7 {
				t.Fatalf("List: %v, %v", ids, err)
			}
			check := func(label string, st *FilesStore) {
				t.Helper()
				for _, id := range ids {
					want, _, err := s.Load(id)
					if err != nil {
						t.Fatal(err)
					}
					got, err := st.LoadRecord(id)
					if err != nil {
						t.Fatalf("%s: LoadRecord(%s): %v", label, id, err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Errorf("%s: LoadRecord(%s):\n got %#v\nwant %#v", label, id, got, want)
					}
				}
			}
			check("first pass", s)
			check("second pass", s)
			FlushIndexCaches()
			check("after a flush", &FilesStore{Root: root})
			check("another store over the same root", &FilesStore{Root: root, Dir: "provenance"})
		})
	}
}

func TestFilesStoreLoadRecordErrors(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	s := scStore(t, root, true)

	// A file that does not parse: same error text as Load.
	badID := "prov-2026-0000bad1"
	if err := os.WriteFile(s.recordPath(badID), []byte("id: [broken\n  : :\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, s.recordPath(badID), icOld())
	_, _, wantErr := s.Load(badID)
	if wantErr == nil {
		t.Fatal("the fixture parses")
	}
	for i := 0; i < 2; i++ {
		got, err := s.LoadRecord(badID)
		if got != nil || err == nil || err.Error() != wantErr.Error() {
			t.Fatalf("attempt %d: %v, %v, want error text %q", i, got, err, wantErr)
		}
	}

	// A record that does not exist: same text as Load, and a not-exist error.
	_, _, wantMissing := s.Load("prov-2026-0000ffff")
	got, err := s.LoadRecord("prov-2026-0000ffff")
	if got != nil || err == nil || err.Error() != wantMissing.Error() {
		t.Fatalf("missing: %v, %v, want error text %q", got, err, wantMissing)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("missing: %v is not a not-exist error", err)
	}
}

func TestFilesStoreLoadRecordNeverWritesTheRecordFile(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	s := scStore(t, root, true)
	ids, _ := s.List()
	type state struct {
		data []byte
		mt   time.Time
	}
	before := map[string]state{}
	for _, id := range ids {
		data, _ := os.ReadFile(s.recordPath(id))
		st, _ := os.Stat(s.recordPath(id))
		before[id] = state{data, st.ModTime()}
	}
	for i := 0; i < 2; i++ {
		for _, id := range ids {
			if _, err := s.LoadRecord(id); err != nil {
				t.Fatal(err)
			}
		}
		FlushIndexCaches()
	}
	for _, id := range ids {
		data, _ := os.ReadFile(s.recordPath(id))
		st, _ := os.Stat(s.recordPath(id))
		if !bytes.Equal(data, before[id].data) || !st.ModTime().Equal(before[id].mt) {
			t.Errorf("%s was written", id)
		}
	}
	// And nothing else appeared in the repository.
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.Contains(d.Name(), ".idx") {
			t.Errorf("cache data inside the repository: %s", p)
		}
		return nil
	})
}

func TestFilesStoreLoadRecordReturnsACopyOfTheCachedRecord(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	s := scStore(t, root, true)
	id := "prov-2026-0000a02"
	want, _, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := s.LoadRecord(id)
	a.Title = "Mutated"
	a.Constraints[0] = "Mutated"
	if b, _ := s.LoadRecord(id); !reflect.DeepEqual(b, want) {
		t.Fatalf("a changed result leaked into the cache: %#v", b)
	}
}

func TestFilesStoreSnapshotThroughTheCacheEqualsAnUncachedRead(t *testing.T) {
	for _, old := range []bool{true, false} {
		name := "fresh files"
		if old {
			name = "aged files"
		}
		t.Run(name, func(t *testing.T) {
			icEnv(t)
			root := icRoot(t)
			s := scStore(t, root, old)
			ids, _ := s.List()
			n := 0
			pass := func(label string, st *FilesStore) {
				t.Helper()
				for _, id := range ids {
					files, err := s.snapshotFiles(id)
					if err != nil {
						t.Fatal(err)
					}
					versions := make([]int, 0, len(files))
					for v := range files {
						versions = append(versions, v)
					}
					sort.Ints(versions)
					for _, v := range versions {
						want := icFreshSnap(t, filepath.Join(s.versionsDir(id), files[v]))
						got, err := st.Snapshot(id, v)
						if err != nil {
							t.Fatalf("%s: Snapshot(%s, %d): %v", label, id, v, err)
						}
						if !reflect.DeepEqual(got, want) {
							t.Errorf("%s: Snapshot(%s, %d):\n got %#v\nwant %#v", label, id, v, got, want)
						}
						if err := got.Verify(); err != nil {
							t.Errorf("%s: %v", label, err)
						}
						n++
					}
				}
			}
			pass("first pass", s)
			pass("second pass", s)
			FlushIndexCaches()
			pass("another store over the same root", &FilesStore{Root: root})
			if n == 0 {
				t.Fatal("the fixture has no snapshots")
			}
		})
	}
}

func TestFilesStoreSnapshotReportsMissingVersionsAsBefore(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	s := scStore(t, root, true)
	if _, err := s.Snapshot("prov-2026-0000a01", 99); err == nil || !strings.Contains(err.Error(), "has no version 99") {
		t.Fatalf("err = %v", err)
	}
}

func TestFilesStoreSnapshotChecksEnvelopeOnCacheHitsToo(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	s := scStore(t, root, false)
	idA, idB := "prov-2026-0000a01", "prov-2026-0000a02"
	filesB, err := s.snapshotFiles(idB)
	if err != nil || len(filesB) == 0 {
		t.Fatalf("snapshots of %s: %v, %v", idB, filesB, err)
	}
	// Plant B's version 1 file in A's directory under its own name, and make
	// A's version 1 file a copy under a name that does not match its hash.
	b1 := filepath.Join(s.versionsDir(idB), filesB[1])
	data, _ := os.ReadFile(b1)
	foreign := filepath.Join(s.versionsDir(idA), filesB[1])
	filesA, _ := s.snapshotFiles(idA)
	if err := os.Remove(filepath.Join(s.versionsDir(idA), filesA[1])); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(foreign, data, 0o644); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, foreign, icOld())

	for round := 0; round < 3; round++ { // parsed, then cached, then reopened
		_, err := s.Snapshot(idA, 1)
		if err == nil || !strings.Contains(err.Error(), "does not match its file name") {
			t.Fatalf("round %d: err = %v, want the envelope mismatch", round, err)
		}
		FlushIndexCaches()
	}

	// A file name that disagrees with the content hash.
	renamed := filepath.Join(s.versionsDir(idA), "1-"+strings.Repeat("0", 64)+".yml")
	if err := os.Rename(foreign, renamed); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, renamed, icOld())
	for round := 0; round < 3; round++ {
		if _, err := s.Snapshot(idA, 1); err == nil || !strings.Contains(err.Error(), "does not match its file name") {
			t.Fatalf("rename round %d: err = %v", round, err)
		}
		FlushIndexCaches()
	}
}

func TestFilesStoreSnapshotErrorNamesTheFileAndWrapsTheCause(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	s := scStore(t, root, true)
	id := "prov-2026-0000a03"
	files, _ := s.snapshotFiles(id)
	name := files[1]
	path := filepath.Join(s.versionsDir(id), name)

	// A file that cannot be read.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "no", "such", "target"), path); err != nil {
		t.Skipf("no symlinks: %v", err)
	}
	_, err := s.Snapshot(id, 1)
	if err == nil || !strings.HasPrefix(err.Error(), name+": ") || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("unreadable: err = %v, want %q prefix and a wrapped not-exist error", err, name+": ")
	}
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Errorf("errors.As does not reach the *fs.PathError of %v", err)
	}

	// A file that does not parse: the text is the name, a colon, a space and
	// the parse error.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("id: [broken\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, path, icOld())
	_, perr := UnmarshalSnapshot([]byte("id: [broken\n"))
	if perr == nil {
		t.Fatal("the fixture parses")
	}
	for i := 0; i < 2; i++ {
		if _, err := s.Snapshot(id, 1); err == nil || err.Error() != name+": "+perr.Error() {
			t.Fatalf("attempt %d: err = %v, want %q", i, err, name+": "+perr.Error())
		}
	}
}

func TestFilesStoreCacheRoot(t *testing.T) {
	t.Run("empty CacheRoot means Root", func(t *testing.T) {
		dir := icEnv(t)
		root := icRoot(t)
		s := scStore(t, root, true)
		if _, err := s.LoadRecord("prov-2026-0000a01"); err != nil {
			t.Fatal(err)
		}
		FlushIndexCaches()
		idx := icReadIndex(t, dir, root)
		if _, ok := idx.Paths["provenance/prov-2026-0000a01.yml"]; !ok {
			t.Errorf("path keys %v do not name the record relative to Root", scKeys(idx.Paths))
		}
	})
	t.Run("CacheRoot names the cache", func(t *testing.T) {
		dir := icEnv(t)
		repo := icRoot(t)
		tree := icRoot(t) // a checkout elsewhere, as a staged tree is
		s := scStore(t, tree, true)
		s.CacheRoot = repo
		if _, err := s.LoadRecord("prov-2026-0000a01"); err != nil {
			t.Fatal(err)
		}
		if _, err := s.Snapshot("prov-2026-0000a01", 1); err != nil {
			t.Fatal(err)
		}
		FlushIndexCaches()
		if _, err := os.Stat(icCacheFile(t, dir, tree)); !os.IsNotExist(err) {
			t.Errorf("a cache file was made for Root (stat err %v)", err)
		}
		idx := icReadIndex(t, dir, repo)
		if len(idx.Values) == 0 {
			t.Error("the cache of CacheRoot holds no values")
		}
		for k := range idx.Paths {
			t.Errorf("path key %q for a file outside CacheRoot", k)
		}
	})
	t.Run("a tree inside CacheRoot gets path keys relative to it", func(t *testing.T) {
		dir := icEnv(t)
		repo := icRoot(t)
		tree := filepath.Join(repo, "sub")
		s := scStore(t, tree, true)
		s.CacheRoot = repo
		if _, err := s.LoadRecord("prov-2026-0000a01"); err != nil {
			t.Fatal(err)
		}
		FlushIndexCaches()
		idx := icReadIndex(t, dir, repo)
		if _, ok := idx.Paths["sub/provenance/prov-2026-0000a01.yml"]; !ok {
			t.Errorf("path keys %v, want one relative to CacheRoot", scKeys(idx.Paths))
		}
	})
	t.Run("Dir is honoured", func(t *testing.T) {
		icEnv(t)
		root := icRoot(t)
		s := &FilesStore{Root: root, Dir: "records"}
		if err := s.Save(icRecord("prov-2026-0000c0de", "In records"), nil); err != nil {
			t.Fatal(err)
		}
		got, err := s.LoadRecord("prov-2026-0000c0de")
		if err != nil || got.Title != "In records" {
			t.Fatalf("%v, %v", got, err)
		}
	})
}

func scKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestFilesStoreWithNoCacheEnvStillAnswersExactly(t *testing.T) {
	dir := icEnv(t)
	t.Setenv("PROVENANCE_NO_CACHE", "1")
	root := icRoot(t)
	s := scStore(t, root, true)
	ids, _ := s.List()
	for _, id := range ids {
		want, _, _ := s.Load(id)
		got, err := s.LoadRecord(id)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %v, %v", id, got, err)
		}
	}
	if _, err := s.Snapshot("prov-2026-0000a01", 1); err != nil {
		t.Error(err)
	}
	FlushIndexCaches()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("the cache directory exists (stat err %v)", err)
	}
}
