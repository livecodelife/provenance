package main

import (
	"os"
	"path/filepath"
	"testing"
)

// The pre-commit hook of this release must still work with a provenance that
// has no `run-specs --records`: it runs the sealed records one at a time.
func TestHooksOldBinaryFallback(t *testing.T) {
	ids := []string{"prov-2026-0000f001", "prov-2026-0000f002"}
	root, cfg, counter := hookedMultiRepo(t, sharedRecs(ids...))
	sealByHand(t, root, cfg, ids)
	// A wrapper that behaves like an older release: no --records in the help,
	// and the flag is rejected.
	real := os.Getenv("PROVENANCE")
	old := filepath.Join(t.TempDir(), "old-provenance")
	writeFile(t, old, "#!/bin/sh\n"+
		"for a in \"$@\"; do\n"+
		"  if [ \"$a\" = \"--records\" ]; then echo 'unknown flag: --records' >&2; exit 1; fi\n"+
		"done\n"+
		"for a in \"$@\"; do\n"+
		"  if [ \"$a\" = \"--help\" ]; then echo '      --record string   Record whose associated specs to run'; exit 0; fi\n"+
		"done\n"+
		"exec \""+real+"\" \"$@\"\n")
	if err := os.Chmod(old, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PROVENANCE", old)
	if err := os.Remove(counter); err != nil {
		t.Fatal(err)
	}
	if out, err := commitThroughHooks(t, root, "Seal ["+ids[0]+"@1] ["+ids[1]+"@1]"); err != nil {
		t.Fatalf("the hook refused the commit with an older provenance: %v\n%s", err, out)
	}
	if n := runCount(t, counter); n != 2 {
		t.Fatalf("an older provenance ran the shared spec %d times, want once per record (2)", n)
	}
}
