package record

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestMain keeps the whole package's tests away from the user's real cache
// directory: unless a test sets its own, the cache lives in a temporary one.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "record-cache-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("PROVENANCE_CACHE_DIR", filepath.Join(dir, "default"))
	os.Unsetenv("PROVENANCE_NO_CACHE")
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// icSetup returns a store for building fixtures that leaves the parse cache
// alone: caching is off while it is used, and its cache root is a scratch
// directory, so no cache of the fixture's own root is opened or made dirty.
// The returned function turns caching back on.
func icSetup(t *testing.T, root string) (*FilesStore, func()) {
	t.Helper()
	prev, had := os.LookupEnv("PROVENANCE_NO_CACHE")
	os.Setenv("PROVENANCE_NO_CACHE", "1")
	return &FilesStore{Root: root, CacheRoot: t.TempDir()}, func() {
		if had {
			os.Setenv("PROVENANCE_NO_CACHE", prev)
		} else {
			os.Unsetenv("PROVENANCE_NO_CACHE")
		}
	}
}

// The tests below drive the parse cache of package record through its
// exported surface (OpenIndexCache, LoadRecord, LoadSnapshot, Flush,
// FlushIndexCaches). The cache keeps no counter, so a hit is observed by
// swapping a file's bytes behind the cache's back while its modification time
// and size are put back: a lookup that still answers with the old value did
// not read the file again. Files are aged with os.Chtimes well beyond the
// two-second window, so the path key is trusted for them.

// icEnv points the cache at a fresh directory (not yet created) and makes sure
// caching is on. It returns the directory.
func icEnv(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "cache")
	t.Setenv("PROVENANCE_CACHE_DIR", dir)
	t.Setenv("PROVENANCE_NO_CACHE", "")
	return dir
}

// icCacheFile is where the cache of root lives: the first 16 hex characters of
// the SHA-256 of the absolute root path, with the extension .idx.
func icCacheFile(t *testing.T, dir, root string) string {
	t.Helper()
	abs, err := filepath.Abs(root)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(dir, hex.EncodeToString(sum[:])[:16]+".idx")
}

func icRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func icOld() time.Time { return time.Now().Add(-72 * time.Hour).Truncate(time.Second) }

func icRecord(id, title string) *Record {
	return &Record{
		Schema: 2, ID: id, Title: title, Type: TypeImprint, Status: StatusOpen, Version: 1,
		CreatedAt: "2026-10-15", Author: "a@b", Intent: "Do the thing.",
		Constraints:     []string{"Keep it small", "Keep it fast"},
		AffectedScope:   []string{"src/a.go", "src/**"},
		AssociatedSpecs: []AssociatedSpec{{Path: "specs/a.sh", Type: "linespec", RunCommand: "sh specs/a.sh"}},
	}
}

// icWrite saves a record under root and returns its file path. The file is
// aged when old is true.
func icWrite(t *testing.T, root, id, title string, old bool) string {
	t.Helper()
	s := &FilesStore{Root: root}
	if err := s.Save(icRecord(id, title), nil); err != nil {
		t.Fatal(err)
	}
	p := s.recordPath(id)
	if old {
		icSetTime(t, p, icOld())
	}
	return p
}

func icSetTime(t *testing.T, path string, mt time.Time) {
	t.Helper()
	if err := os.Chtimes(path, mt, mt); err != nil {
		t.Fatal(err)
	}
}

// icSwap replaces the first from in the file by to and puts mtime back.
func icSwap(t *testing.T, path, from, to string, mtime time.Time) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(from)) {
		t.Fatalf("%s does not contain %q", path, from)
	}
	if err := os.Chmod(path, 0o644); err != nil { // snapshot files are read-only
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.Replace(data, []byte(from), []byte(to), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, path, mtime)
}

func icFresh(t *testing.T, path string) *Record {
	t.Helper()
	doc, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return doc.Record()
}

func icLoad(t *testing.T, c *IndexCache, path string) *Record {
	t.Helper()
	r, err := c.LoadRecord(path)
	if err != nil {
		t.Fatalf("LoadRecord(%s): %v", path, err)
	}
	return r
}

func icLoadSnap(t *testing.T, c *IndexCache, path string) *Snapshot {
	t.Helper()
	s, err := c.LoadSnapshot(path)
	if err != nil {
		t.Fatalf("LoadSnapshot(%s): %v", path, err)
	}
	return s
}

func icFreshSnap(t *testing.T, path string) *Snapshot {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := UnmarshalSnapshot(data)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// icSnapshots commits two versions of one record under root and returns the
// snapshot files, aged when old is true.
func icSnapshots(t *testing.T, root string, old bool) []string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(root, "specs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "specs", "a.sh"), []byte("true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, done := icSetup(t, root)
	defer done()
	r := icRecord("prov-2026-0000a1a1", "Snapshots")
	if err := s.Save(r, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := Commit(s, r, nil, Bump{Author: "a@b", Now: time.Date(2026, 10, 15, 12, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	r2, doc, err := s.Load(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	r2.Constraints = append(r2.Constraints, "Keep it correct")
	if _, err := Commit(s, r2, doc, Bump{Reason: "Aaaa", Author: "a@b", Now: time.Date(2026, 10, 16, 12, 0, 0, 0, time.UTC)}); err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(s.versionsDir(r.ID), "*.yml"))
	if err != nil || len(files) != 2 {
		t.Fatalf("snapshot files %v: %v", files, err)
	}
	sort.Strings(files)
	if old {
		for _, f := range files {
			icSetTime(t, f, icOld())
		}
	}
	return files
}

func icReadIndex(t *testing.T, dir, root string) *indexFile {
	t.Helper()
	idx, ok := readIndexFile(icCacheFile(t, dir, root))
	if !ok {
		t.Fatalf("no readable cache file at %s", icCacheFile(t, dir, root))
	}
	return idx
}

func icGobBytes(t *testing.T, v any) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(v); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func icFileKey(t *testing.T, path string, snapshot bool) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return contentKey(data, snapshot)
}

// icRoundTrips reports whether the cache can store the record: the gob form
// decodes to a value deeply equal to it.
func icRoundTrips(t *testing.T, r *Record) bool {
	t.Helper()
	var out Record
	if err := gob.NewDecoder(bytes.NewReader(icGobBytes(t, r))).Decode(&out); err != nil {
		return false
	}
	return reflect.DeepEqual(r, &out)
}

func TestIndexCacheRecordEqualsFreshParse(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	var paths []string
	for i, id := range []string{"prov-2026-0000b001", "prov-2026-0000b002", "prov-2026-0000b003"} {
		paths = append(paths, icWrite(t, root, id, "Title "+string(rune('A'+i)), i != 2))
	}
	// A record with no associated specs, and a locked, implemented one.
	s := &FilesStore{Root: root}
	plain := icRecord("prov-2026-0000b004", "Plain")
	plain.AssociatedSpecs, plain.Locked, plain.Status, plain.SealedAtSHA = nil, true, StatusImplemented, "abc123"
	if err := s.Save(plain, nil); err != nil {
		t.Fatal(err)
	}
	paths = append(paths, s.recordPath(plain.ID))
	icSetTime(t, s.recordPath(plain.ID), icOld())

	c := OpenIndexCache(root)
	for _, p := range paths {
		if got, want := icLoad(t, c, p), icFresh(t, p); !reflect.DeepEqual(got, want) {
			t.Errorf("first load of %s:\n got %#v\nwant %#v", p, got, want)
		}
	}
	for _, p := range paths { // the same cache, now warm
		if got, want := icLoad(t, c, p), icFresh(t, p); !reflect.DeepEqual(got, want) {
			t.Errorf("warm load of %s differs from a fresh parse", p)
		}
	}
	c.Flush()
	c2 := OpenIndexCache(root)
	for _, p := range paths { // a later process
		if got, want := icLoad(t, c2, p), icFresh(t, p); !reflect.DeepEqual(got, want) {
			t.Errorf("reopened load of %s differs from a fresh parse", p)
		}
	}
	if _, err := os.Stat(icCacheFile(t, dir, root)); err != nil {
		t.Fatalf("the cache file was not written: %v", err)
	}
}

func TestIndexCacheSnapshotEqualsFreshParse(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	files := icSnapshots(t, root, true)
	c := OpenIndexCache(root)
	for _, f := range files {
		if got, want := icLoadSnap(t, c, f), icFreshSnap(t, f); !reflect.DeepEqual(got, want) {
			t.Errorf("first load of %s:\n got %#v\nwant %#v", f, got, want)
		}
	}
	c.Flush()
	if idx := icReadIndex(t, dir, root); len(idx.Values) == 0 {
		t.Fatal("no snapshot was stored although both round-trip")
	}
	c2 := OpenIndexCache(root)
	for _, f := range files {
		if got, want := icLoadSnap(t, c2, f), icFreshSnap(t, f); !reflect.DeepEqual(got, want) {
			t.Errorf("reopened load of %s differs from a fresh parse", f)
		}
	}
}

func TestIndexCacheReopenHitsWithoutReparsing(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c001", "Aaaa", true)
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	c := OpenIndexCache(root)
	if got := icLoad(t, c, p); got.Title != "Aaaa" {
		t.Fatalf("title %q", got.Title)
	}
	c.Flush()

	// Same size, same modification time, other bytes: only a cache that did
	// not read the file can still answer with the old title.
	icSwap(t, p, "Aaaa", "Bbbb", st.ModTime())
	if got := icLoad(t, OpenIndexCache(root), p); got.Title != "Aaaa" {
		t.Fatalf("title %q: the reopened cache read the file instead of hitting by path key", got.Title)
	}
}

func TestIndexCacheReopenHitsForSnapshots(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	files := icSnapshots(t, root, true)
	v2 := files[1]
	st, err := os.Stat(v2)
	if err != nil {
		t.Fatal(err)
	}
	c := OpenIndexCache(root)
	if got := icLoadSnap(t, c, v2); got.Reason != "Aaaa" {
		t.Fatalf("reason %q", got.Reason)
	}
	c.Flush()
	icSwap(t, v2, "Aaaa", "Bbbb", st.ModTime())
	if got := icLoadSnap(t, OpenIndexCache(root), v2); got.Reason != "Aaaa" {
		t.Fatalf("reason %q: the reopened cache read the snapshot instead of hitting by path key", got.Reason)
	}
}

func TestIndexCacheSeesChangedContentInsideTheRacyWindow(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c002", "Aaaa", false) // modified just now
	st, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	c := OpenIndexCache(root)
	if got := icLoad(t, c, p); got.Title != "Aaaa" {
		t.Fatalf("title %q", got.Title)
	}
	c.Flush()

	// A same-size edit that restores the modification time, within two
	// seconds of the last parse: no path key may have been trusted.
	icSwap(t, p, "Aaaa", "Bbbb", st.ModTime())
	if got := icLoad(t, c, p); got.Title != "Bbbb" {
		t.Errorf("same cache: title %q, want Bbbb", got.Title)
	}
	if got := icLoad(t, OpenIndexCache(root), p); got.Title != "Bbbb" {
		t.Errorf("reopened cache: title %q, want Bbbb", got.Title)
	}
}

func TestIndexCacheSeesChangedSize(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c003", "Aaaa", true)
	st, _ := os.Stat(p)
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()

	icSwap(t, p, "Aaaa", "Bbbbbbbb", st.ModTime()) // longer, same modification time
	for name, cache := range map[string]*IndexCache{"same cache": c, "reopened cache": OpenIndexCache(root)} {
		if got := icLoad(t, cache, p); got.Title != "Bbbbbbbb" {
			t.Errorf("%s: title %q, want Bbbbbbbb", name, got.Title)
		}
	}
}

func TestIndexCacheSeesChangedModificationTime(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c004", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()

	icSwap(t, p, "Aaaa", "Bbbb", icOld().Add(-time.Hour)) // same size, another old time
	for name, cache := range map[string]*IndexCache{"same cache": c, "reopened cache": OpenIndexCache(root)} {
		if got := icLoad(t, cache, p); got.Title != "Bbbb" {
			t.Errorf("%s: title %q, want Bbbb", name, got.Title)
		}
	}
}

func TestIndexCacheSeesChangedSnapshotBytes(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	v2 := icSnapshots(t, root, true)[1]
	st, _ := os.Stat(v2)
	c := OpenIndexCache(root)
	icLoadSnap(t, c, v2)
	c.Flush()

	icSwap(t, v2, "Aaaa", "Bbbbbbbb", st.ModTime())
	if got := icLoadSnap(t, OpenIndexCache(root), v2); got.Reason != "Bbbbbbbb" {
		t.Errorf("reason %q, want Bbbbbbbb", got.Reason)
	}
}

func TestIndexCacheContentKeyHitForACopyAtAnotherPath(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	a := icWrite(t, root, "prov-2026-0000c005", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, a)
	c.Flush()

	// The same bytes at another path with another modification time: the path
	// key misses and the content key answers. Black box first: the answer is
	// the fresh parse.
	b := filepath.Join(root, "copies", "b.yml")
	data, _ := os.ReadFile(a)
	if err := os.MkdirAll(filepath.Dir(b), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(b, data, 0o644); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, b, icOld().Add(-5*time.Hour))
	if got, want := icLoad(t, OpenIndexCache(root), b), icFresh(t, b); !reflect.DeepEqual(got, want) {
		t.Fatalf("copy: got %#v, want %#v", got, want)
	}

	// Then the hit itself: replace the stored value under the content key by
	// one nobody could parse from the file, and read the copy again.
	idx := icReadIndex(t, dir, root)
	key := icFileKey(t, a, false)
	if _, ok := idx.Values[key]; !ok {
		t.Skip("the record is not cacheable here")
	}
	marked := icFresh(t, a)
	marked.Title = "From the cache"
	idx.Values[key] = icGobBytes(t, marked)
	if err := writeIndexFile(icCacheFile(t, dir, root), idx); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, b, icOld().Add(-9*time.Hour)) // a path key that never matches
	c2 := OpenIndexCache(root)
	if got := icLoad(t, c2, b); got.Title != "From the cache" {
		t.Fatalf("title %q: a content key hit must not parse the file", got.Title)
	}
	c2.Flush()
	rel := "copies/b.yml"
	if e, ok := icReadIndex(t, dir, root).Paths[rel]; !ok || e.Key != key {
		t.Errorf("the path entry of the copy is %+v (present %v), want the content key %s", e, ok, key)
	}
}

func TestIndexCacheNoCacheEnvDisablesDiskAccess(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c006", "Aaaa", true)
	st, _ := os.Stat(p)

	// A valid cache file made while caching is on...
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	file := icCacheFile(t, dir, root)
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	// ...is neither read nor written once PROVENANCE_NO_CACHE is non-empty.
	t.Setenv("PROVENANCE_NO_CACHE", "1")
	icSwap(t, p, "Aaaa", "Bbbb", st.ModTime())
	off := OpenIndexCache(root)
	if off == nil {
		t.Fatal("OpenIndexCache returned nil")
	}
	if got, want := icLoad(t, off, p), icFresh(t, p); got.Title != "Bbbb" || !reflect.DeepEqual(got, want) {
		t.Fatalf("title %q: with PROVENANCE_NO_CACHE every file is parsed afresh", got.Title)
	}
	other := icWrite(t, root, "prov-2026-0000c007", "Cccc", true)
	icLoad(t, off, other)
	off.Flush()
	after, err := os.ReadFile(file)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("the cache file changed with PROVENANCE_NO_CACHE set (err %v)", err)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Name() != filepath.Base(file) {
			t.Errorf("unexpected file %s in the cache directory", e.Name())
		}
	}
}

func TestIndexCacheNoCacheEnvWritesNothingAtAll(t *testing.T) {
	dir := icEnv(t)
	t.Setenv("PROVENANCE_NO_CACHE", "1")
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c008", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	FlushIndexCaches()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("the cache directory exists (stat err %v)", err)
	}
}

func TestIndexCacheCorruptCacheFileIsIgnored(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c009", "Aaaa", true)
	file := icCacheFile(t, dir, root)

	// Build a valid file to cut and to relabel.
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	valid, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}

	otherFormat := &indexFile{Format: indexFormat + 1, Paths: map[string]pathEntry{}, Values: map[string][]byte{}}
	marked := icFresh(t, p)
	marked.Title = "Poisoned"
	key := icFileKey(t, p, false)
	st, _ := os.Stat(p)
	otherFormat.Values[key] = icGobBytes(t, marked)
	otherFormat.Paths[filepath.ToSlash(strings.TrimPrefix(p, root+string(filepath.Separator)))] = pathEntry{MTime: st.ModTime().UnixNano(), Size: st.Size(), Key: key}
	if err := writeIndexFile(file, otherFormat); err != nil {
		t.Fatal(err)
	}
	otherFormatBytes, _ := os.ReadFile(file)

	for name, content := range map[string][]byte{
		"garbage":          []byte("this is not a gob stream\n"),
		"empty":            {},
		"truncated":        valid[:len(valid)/2],
		"another format":   otherFormatBytes,
		"binary noise":     bytes.Repeat([]byte{0xff, 0x00, 0x7f}, 100),
		"valid gob of 0":   icGobBytes(t, 0),
		"a directory-like": []byte("/"),
	} {
		t.Run(name, func(t *testing.T) {
			if err := os.WriteFile(file, content, 0o644); err != nil {
				t.Fatal(err)
			}
			c := OpenIndexCache(root)
			if c == nil {
				t.Fatal("OpenIndexCache returned nil")
			}
			if got, want := icLoad(t, c, p), icFresh(t, p); !reflect.DeepEqual(got, want) || got.Title == "Poisoned" {
				t.Fatalf("got %#v, want the fresh parse", got)
			}
			c.Flush() // must not panic; may replace the bad file
		})
	}
	// After a flush that had entries to write, the file is a good cache again.
	if err := os.WriteFile(file, []byte("garbage"), 0o644); err != nil {
		t.Fatal(err)
	}
	c = OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	if idx, ok := readIndexFile(file); !ok || len(idx.Values) == 0 {
		t.Fatalf("the corrupt cache file was not replaced by a good one (ok %v)", ok)
	}
}

func TestIndexCacheUnreadableCacheFileIsIgnored(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions do not bind root")
	}
	dir := icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c010", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	file := icCacheFile(t, dir, root)
	if err := os.Chmod(file, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(file, 0o644) })
	if got, want := icLoad(t, OpenIndexCache(root), p), icFresh(t, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want the fresh parse", got)
	}
}

func TestIndexCacheUnwritableCacheDirectoryDegradesSilently(t *testing.T) {
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c011", "Aaaa", true)
	files := icSnapshots(t, root, true)

	// The cache directory would have to live below a regular file.
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PROVENANCE_CACHE_DIR", filepath.Join(blocker, "cache"))
	t.Setenv("PROVENANCE_NO_CACHE", "")
	c := OpenIndexCache(root)
	if c == nil {
		t.Fatal("OpenIndexCache returned nil")
	}
	if got, want := icLoad(t, c, p), icFresh(t, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want the fresh parse", got)
	}
	if got, want := icLoadSnap(t, c, files[0]), icFreshSnap(t, files[0]); !reflect.DeepEqual(got, want) {
		t.Fatalf("snapshot: got %#v, want the fresh parse", got)
	}
	c.Flush()
	FlushIndexCaches()
	if st, err := os.Stat(blocker); err != nil || st.IsDir() {
		t.Fatalf("the blocking file was disturbed (%v)", err)
	}
}

func TestIndexCacheReadOnlyCacheDirectoryDegradesSilently(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("permissions do not bind root")
	}
	dir := filepath.Join(t.TempDir(), "ro")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(dir, 0o755) })
	t.Setenv("PROVENANCE_CACHE_DIR", dir)
	t.Setenv("PROVENANCE_NO_CACHE", "")
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c012", "Aaaa", true)
	c := OpenIndexCache(root)
	if got, want := icLoad(t, c, p), icFresh(t, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want the fresh parse", got)
	}
	c.Flush()
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("something was written to a read-only directory: %v", entries)
	}
}

func TestIndexCacheMissingCacheDirectoryIsCreatedOnFlush(t *testing.T) {
	dir := icEnv(t) // not created yet
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c013", "Aaaa", true)
	c := OpenIndexCache(root)
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("OpenIndexCache created the cache directory (stat err %v)", err)
	}
	if got, want := icLoad(t, c, p), icFresh(t, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want the fresh parse", got)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("a lookup created the cache directory (stat err %v)", err)
	}
	c.Flush()
	if _, err := os.Stat(icCacheFile(t, dir, root)); err != nil {
		t.Fatalf("Flush did not write the cache file: %v", err)
	}
}

func TestIndexCacheFileNameAndLocation(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c014", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	want := icCacheFile(t, dir, root)
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("expected the cache file at %s: %v", want, err)
	}
	name := filepath.Base(want)
	if len(name) != 16+len(".idx") || !strings.HasSuffix(name, ".idx") {
		t.Fatalf("bad cache file name %q", name)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("the cache directory holds %d entries, want only the cache file: %v", len(entries), entries)
	}
	// Never inside the repository.
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && (strings.HasSuffix(path, ".idx") || strings.Contains(d.Name(), ".idx-")) {
			t.Errorf("cache data inside the repository: %s", path)
		}
		return nil
	})
}

func TestIndexCacheDefaultLocationIsTheUserCacheDir(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("XDG_CACHE_HOME decides os.UserCacheDir on linux")
	}
	xdg := t.TempDir()
	t.Setenv("PROVENANCE_CACHE_DIR", "")
	t.Setenv("PROVENANCE_NO_CACHE", "")
	t.Setenv("XDG_CACHE_HOME", xdg)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c015", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	want := icCacheFile(t, filepath.Join(xdg, "provenance"), root)
	if _, err := os.Stat(want); err != nil {
		t.Fatalf("expected the cache file at %s: %v", want, err)
	}
}

func TestIndexCacheOpenCreatesNothingAndNeverReturnsNil(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	if OpenIndexCache(root) == nil {
		t.Fatal("OpenIndexCache returned nil")
	}
	if OpenIndexCache(filepath.Join(root, "does", "not", "exist")) == nil {
		t.Fatal("OpenIndexCache returned nil for a missing root")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("OpenIndexCache created %s", dir)
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatalf("OpenIndexCache wrote into the repository: %v", entries)
	}
}

func TestIndexCacheFlushWritesOnlyWhenEntriesChanged(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000c016", "Aaaa", true)
	file := icCacheFile(t, dir, root)

	c := OpenIndexCache(root)
	icLoad(t, c, p)
	c.Flush()
	stamp := time.Now().Add(-240 * time.Hour).Truncate(time.Second)
	icSetTime(t, file, stamp)

	c.Flush() // nothing changed since the last write
	if st, _ := os.Stat(file); !st.ModTime().Equal(stamp) {
		t.Error("a second Flush with nothing new rewrote the cache file")
	}
	c2 := OpenIndexCache(root)
	icLoad(t, c2, p) // a pure hit
	c2.Flush()
	if st, _ := os.Stat(file); !st.ModTime().Equal(stamp) {
		t.Error("a Flush after hits only rewrote the cache file")
	}

	q := icWrite(t, root, "prov-2026-0000c017", "Cccc", true)
	icLoad(t, c2, q) // a new entry
	c2.Flush()
	if st, _ := os.Stat(file); st.ModTime().Equal(stamp) {
		t.Error("a Flush with a new entry did not write")
	}
}

func TestIndexCacheFlushPrunesDeletedFiles(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	a := icWrite(t, root, "prov-2026-0000c018", "Aaaa", true)
	b := icWrite(t, root, "prov-2026-0000c019", "Bbbb", true)
	c := OpenIndexCache(root)
	icLoad(t, c, a)
	icLoad(t, c, b)
	c.Flush()
	idx := icReadIndex(t, dir, root)
	if len(idx.Paths) != 2 || len(idx.Values) != 2 {
		t.Skipf("the records are not cacheable here (%d paths, %d values)", len(idx.Paths), len(idx.Values))
	}

	if err := os.Remove(b); err != nil {
		t.Fatal(err)
	}
	c2 := OpenIndexCache(root)
	icLoad(t, c2, a)
	c2.Flush()
	idx = icReadIndex(t, dir, root)
	if len(idx.Paths) != 1 {
		t.Errorf("paths after the deletion: %v, want only the surviving record", idx.Paths)
	}
	if _, ok := idx.Values[icFileKey(t, a, false)]; !ok || len(idx.Values) != 1 {
		t.Errorf("values after the deletion: %d entries, want only the surviving record's", len(idx.Values))
	}
}

func TestIndexCacheFlushDropsPathEntriesOfDeletedFilesOnlyWhenWriting(t *testing.T) {
	// Deleting a file and flushing with nothing else to do still prunes it.
	dir := icEnv(t)
	root := icRoot(t)
	a := icWrite(t, root, "prov-2026-0000c020", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, a)
	c.Flush()
	if len(icReadIndex(t, dir, root).Paths) == 0 {
		t.Skip("the record is not cacheable here")
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	c2 := OpenIndexCache(root)
	c2.Flush()
	if idx := icReadIndex(t, dir, root); len(idx.Paths) != 0 || len(idx.Values) != 0 {
		t.Errorf("a deleted file's entries survived: %d paths, %d values", len(idx.Paths), len(idx.Values))
	}
}

func TestIndexCacheFlushKeepsValuesUsedSinceOpening(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	a := icWrite(t, root, "prov-2026-0000c021", "Aaaa", true)
	c := OpenIndexCache(root)
	icLoad(t, c, a)
	c.Flush()
	if len(icReadIndex(t, dir, root).Values) == 0 {
		t.Skip("the record is not cacheable here")
	}
	// A copy at a path with a recent mtime: the value is used by content key
	// but no path entry will point to it (inside the racy window).
	cp := filepath.Join(root, "copy.yml")
	data, _ := os.ReadFile(a)
	if err := os.WriteFile(cp, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	c2 := OpenIndexCache(root)
	got := icLoad(t, c2, cp)
	if got.Title != "Aaaa" {
		t.Fatalf("title %q", got.Title)
	}
	c2.Flush()
	if _, ok := icReadIndex(t, dir, root).Values[contentKey(data, false)]; !ok {
		t.Error("a value used since the cache was opened was dropped")
	}
}

func TestIndexCacheFlushLeavesNoTemporaryFileAndNeverExposesAPartialFile(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	file := icCacheFile(t, dir, root)
	c := OpenIndexCache(root)

	stop := make(chan struct{})
	var readers sync.WaitGroup
	var bad int
	var badMu sync.Mutex
	for i := 0; i < 4; i++ {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				data, err := os.ReadFile(file)
				if err != nil {
					continue // not there yet
				}
				if _, ok := icDecodeIndex(data); !ok {
					badMu.Lock()
					bad++
					badMu.Unlock()
				}
			}
		}()
	}
	for i := 0; i < 60; i++ {
		id := "prov-2026-0001" + strings.Repeat("0", 3) + string(rune('a'+i%26)) + string(rune('a'+i/26))
		p := icWrite(t, root, id, "T"+id, true)
		icLoad(t, c, p)
		c.Flush()
	}
	close(stop)
	readers.Wait()
	if bad != 0 {
		t.Fatalf("a reader saw a partly written cache file %d times", bad)
	}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.Name() != filepath.Base(file) {
			t.Errorf("a leftover file %s in the cache directory", e.Name())
		}
	}
}

// icDecodeIndex decodes cache file bytes the way the cache does.
func icDecodeIndex(data []byte) (*indexFile, bool) {
	var f indexFile
	if err := gob.NewDecoder(bytes.NewReader(data)).Decode(&f); err != nil {
		return nil, false
	}
	return &f, f.Format == indexFormat
}

func TestIndexCacheParseErrorsAreNotCached(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	bad := filepath.Join(root, "provenance", "prov-2026-0000d001.yml")
	if err := os.MkdirAll(filepath.Dir(bad), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("id: [unclosed\n  title: x: y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, bad, icOld())
	data, _ := os.ReadFile(bad)
	_, perr := Parse(data)
	if perr == nil {
		t.Fatal("the fixture parses")
	}
	want := bad + ": " + perr.Error()

	c := OpenIndexCache(root)
	for i := 0; i < 3; i++ {
		r, err := c.LoadRecord(bad)
		if r != nil || err == nil || err.Error() != want {
			t.Fatalf("attempt %d: record %v, err %v, want the error %q", i, r, err, want)
		}
	}
	c.Flush()
	for i := 0; i < 2; i++ { // a later process gets the same error
		_, err := OpenIndexCache(root).LoadRecord(bad)
		if err == nil || err.Error() != want {
			t.Fatalf("reopened: err %v, want %q", err, want)
		}
	}
	if idx, ok := readIndexFile(icCacheFile(t, dir, root)); ok && (len(idx.Paths) != 0 || len(idx.Values) != 0) {
		t.Errorf("a parse failure was cached: %+v", idx)
	}

	// Once the file is fixed, the fix is seen (nothing stale was kept).
	if err := os.WriteFile(bad, []byte(strings.Replace(icReadGood(t, root), "prov-2026-0000d002", "prov-2026-0000d001", -1)), 0o644); err != nil {
		t.Fatal(err)
	}
	icSetTime(t, bad, icOld())
	if r, err := OpenIndexCache(root).LoadRecord(bad); err != nil || r.ID != "prov-2026-0000d001" {
		t.Fatalf("after the fix: %v, %v", r, err)
	}
}

func icReadGood(t *testing.T, root string) string {
	t.Helper()
	p := icWrite(t, root, "prov-2026-0000d002", "Good", false)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	os.Remove(p)
	return string(data)
}

func TestIndexCacheSnapshotParseErrorsAreNotCached(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	files := icSnapshots(t, root, true)
	// Break the content hash: the file still parses as YAML but does not verify.
	icSwap(t, files[0], "Keep it small", "Keep it smaLL", icOld())
	data, _ := os.ReadFile(files[0])
	_, perr := UnmarshalSnapshot(data)
	if perr == nil {
		t.Fatal("the tampered snapshot still verifies")
	}
	for i := 0; i < 2; i++ {
		c := OpenIndexCache(root)
		s, err := c.LoadSnapshot(files[0])
		if s != nil || err == nil || err.Error() != perr.Error() {
			t.Fatalf("attempt %d: %v, %v, want the error %q", i, s, err, perr)
		}
		c.Flush()
	}
	if idx, ok := readIndexFile(icCacheFile(t, dir, root)); ok && len(idx.Paths) != 0 {
		t.Errorf("a snapshot parse failure was cached: %+v", idx.Paths)
	}
}

func TestIndexCacheMissingFileIsAReadError(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	c := OpenIndexCache(root)
	if r, err := c.LoadRecord(filepath.Join(root, "nope.yml")); r != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("record: %v, %v", r, err)
	}
	if s, err := c.LoadSnapshot(filepath.Join(root, "nope.yml")); s != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("snapshot: %v, %v", s, err)
	}
	c.Flush()
}

func TestIndexCacheFilesOutsideTheRootStillParse(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	elsewhere := icRoot(t)
	p := icWrite(t, elsewhere, "prov-2026-0000d003", "Aaaa", true)
	c := OpenIndexCache(root)
	if got, want := icLoad(t, c, p), icFresh(t, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want the fresh parse", got)
	}
	c.Flush()
	if idx, ok := readIndexFile(icCacheFile(t, dir, root)); ok {
		for k := range idx.Paths {
			if strings.HasPrefix(k, "..") {
				t.Errorf("a path key outside the root: %s", k)
			}
		}
	}
}

func TestIndexCacheReturnedRecordsAreIndependentCopies(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	p := icWrite(t, root, "prov-2026-0000e001", "Aaaa", true)
	want := icFresh(t, p)

	mutate := func(r *Record) {
		r.Title = "Mutated"
		r.Constraints[0] = "Mutated"
		r.Constraints = append(r.Constraints, "More")
		r.AffectedScope[0] = "mutated"
		r.AssociatedSpecs[0].Path = "mutated"
		r.Status = StatusDeprecated
	}
	c := OpenIndexCache(root)
	first := icLoad(t, c, p) // from a parse
	mutate(first)
	if got := icLoad(t, c, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("a load after changing a parsed result differs from a fresh parse: %#v", got)
	}
	second := icLoad(t, c, p) // from the cache
	mutate(second)
	if got := icLoad(t, c, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("a load after changing a cached result differs from a fresh parse: %#v", got)
	}
	c.Flush()
	reopened := OpenIndexCache(root)
	mutate(icLoad(t, reopened, p))
	if got := icLoad(t, reopened, p); !reflect.DeepEqual(got, want) {
		t.Fatalf("reopened: a load after changing a result differs from a fresh parse: %#v", got)
	}
	a, b := icLoad(t, reopened, p), icLoad(t, reopened, p)
	if a == b {
		t.Error("two loads returned the same pointer")
	}
}

func TestIndexCacheReturnedSnapshotsAreIndependentCopies(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	f := icSnapshots(t, root, true)[1]
	want := icFreshSnap(t, f)
	mutate := func(s *Snapshot) {
		s.Reason = "Mutated"
		s.Content.Title = "Mutated"
		s.Content.Constraints[0] = "Mutated"
		if len(s.SpecHashes) > 0 && s.SpecHashes[0] != nil {
			*s.SpecHashes[0] = "sha256:mutated"
		}
	}
	c := OpenIndexCache(root)
	mutate(icLoadSnap(t, c, f))
	if got := icLoadSnap(t, c, f); !reflect.DeepEqual(got, want) {
		t.Fatalf("after changing a parsed result: %#v", got)
	}
	mutate(icLoadSnap(t, c, f))
	if got := icLoadSnap(t, c, f); !reflect.DeepEqual(got, want) {
		t.Fatalf("after changing a cached result: %#v", got)
	}
	c.Flush()
	reopened := OpenIndexCache(root)
	mutate(icLoadSnap(t, reopened, f))
	if got := icLoadSnap(t, reopened, f); !reflect.DeepEqual(got, want) {
		t.Fatalf("reopened, after changing a result: %#v", got)
	}
}

func TestIndexCacheValueThatDoesNotRoundTripIsNotCached(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	// A record with no associated specs is saved with an empty list, which
	// parses to an empty, non-nil slice that gob gives back as nil: the stored
	// form would not equal the parse, so nothing may be stored for it.
	s := &FilesStore{Root: root}
	r := icRecord("prov-2026-0000e002", "Aaaa")
	r.AssociatedSpecs = nil
	if err := s.Save(r, nil); err != nil {
		t.Fatal(err)
	}
	p := s.recordPath(r.ID)
	icSetTime(t, p, icOld())
	fresh := icFresh(t, p)
	if icRoundTrips(t, fresh) {
		t.Skip("this record round-trips through gob; nothing to refuse")
	}
	st, _ := os.Stat(p)
	c := OpenIndexCache(root)
	if got := icLoad(t, c, p); !reflect.DeepEqual(got, fresh) {
		t.Fatalf("got %#v, want the fresh parse", got)
	}
	c.Flush()
	if idx, ok := readIndexFile(icCacheFile(t, dir, root)); ok && (len(idx.Values) != 0 || len(idx.Paths) != 0) {
		t.Errorf("a value that does not decode equal was stored: %d values, %d paths", len(idx.Values), len(idx.Paths))
	}
	// Nothing was stored, so a same-size swap behind the cache is seen.
	icSwap(t, p, "Aaaa", "Bbbb", st.ModTime())
	if got := icLoad(t, OpenIndexCache(root), p); got.Title != "Bbbb" {
		t.Errorf("title %q, want Bbbb", got.Title)
	}
}

func TestIndexCacheRecordWithoutSpecsStillLoadsExactly(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	s := &FilesStore{Root: root}
	r := icRecord("prov-2026-0000e003", "No specs")
	r.AssociatedSpecs = nil
	if err := s.Save(r, nil); err != nil {
		t.Fatal(err)
	}
	p := s.recordPath(r.ID)
	icSetTime(t, p, icOld())
	want := icFresh(t, p)
	c := OpenIndexCache(root)
	for i := 0; i < 2; i++ {
		if got := icLoad(t, c, p); !reflect.DeepEqual(got, want) {
			t.Fatalf("load %d: got %#v, want %#v", i, got, want)
		}
		c.Flush()
	}
	if got := icLoad(t, OpenIndexCache(root), p); !reflect.DeepEqual(got, want) {
		t.Fatalf("reopened: got %#v, want %#v", got, want)
	}
}

func TestIndexCacheConcurrentLoads(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	var recs []string
	want := map[string]*Record{}
	for i := 0; i < 10; i++ {
		id := "prov-2026-0000f0" + string(rune('a'+i)) + "0"
		p := icWrite(t, root, id, "Title "+id, i%2 == 0)
		recs = append(recs, p)
		want[p] = icFresh(t, p)
	}
	snaps := icSnapshots(t, root, true)
	wantSnap := map[string]*Snapshot{}
	for _, f := range snaps {
		wantSnap[f] = icFreshSnap(t, f)
	}

	for round := 0; round < 2; round++ { // the second round starts from a written cache
		c := OpenIndexCache(root)
		var wg sync.WaitGroup
		errs := make(chan string, 1000)
		for g := 0; g < 24; g++ {
			wg.Add(1)
			go func(g int) {
				defer wg.Done()
				for i := 0; i < 40; i++ {
					p := recs[(g+i)%len(recs)]
					got, err := c.LoadRecord(p)
					if err != nil || !reflect.DeepEqual(got, want[p]) {
						errs <- "record " + p
					}
					if i%5 == 0 {
						f := snaps[(g+i)%len(snaps)]
						s, err := c.LoadSnapshot(f)
						if err != nil || !reflect.DeepEqual(s, wantSnap[f]) {
							errs <- "snapshot " + f
						}
					}
					if g%8 == 0 && i%10 == 0 {
						c.Flush()
					}
					got.Title = "scribble" // results are private to the caller
				}
			}(g)
		}
		wg.Wait()
		close(errs)
		for e := range errs {
			t.Error("wrong or failed load of " + e)
		}
		c.Flush()
	}
}

func TestIndexCacheConcurrentDistinctCachesOverOneFile(t *testing.T) {
	icEnv(t)
	root := icRoot(t)
	var recs []string
	for i := 0; i < 6; i++ {
		recs = append(recs, icWrite(t, root, "prov-2026-0000f1"+string(rune('a'+i))+"0", "T", true))
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := OpenIndexCache(root)
			for _, p := range recs {
				if got, err := c.LoadRecord(p); err != nil || got == nil {
					t.Errorf("load %s: %v", p, err)
				}
			}
			c.Flush()
		}()
	}
	wg.Wait()
	for _, p := range recs {
		if got, want := icLoad(t, OpenIndexCache(root), p), icFresh(t, p); !reflect.DeepEqual(got, want) {
			t.Errorf("%s differs from a fresh parse after concurrent flushes", p)
		}
	}
}

func TestSharedIndexCacheIsOnePerRoot(t *testing.T) {
	dir := icEnv(t)
	root := icRoot(t)
	a, b := sharedIndexCache(root), sharedIndexCache(root)
	if a == nil || a != b {
		t.Fatalf("two calls for one root gave %p and %p", a, b)
	}
	if other := sharedIndexCache(icRoot(t)); other == a {
		t.Fatal("two roots share a cache")
	}
	p := icWrite(t, root, "prov-2026-0000f200", "Aaaa", true)
	icLoad(t, a, p)
	FlushIndexCaches()
	if _, err := os.Stat(icCacheFile(t, dir, root)); err != nil {
		t.Fatalf("FlushIndexCaches did not write the shared cache: %v", err)
	}
	FlushIndexCaches() // again: nothing to do, no panic
}
