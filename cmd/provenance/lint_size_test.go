package main

import (
	"path/filepath"
	"strings"
	"testing"
)

const bigID = "prov-2026-0000d035"

// bigRepo holds one draft record whose intent is n bytes, with config added to
// .provenance.yml.
func bigRepo(t *testing.T, n int, config string) (root, cfg string) {
	t.Helper()
	rec := strings.Replace(v2Draft(bigID, "draft"), "intent: Do the thing\n", "intent: "+strings.Repeat("x", n)+"\n", 1)
	root, cfg = v2Repo(t, false, map[string]string{bigID: rec})
	writeFile(t, cfg, "dir: provenance\n"+config)
	return root, cfg
}

func TestLintBodySizeDefault(t *testing.T) {
	_, cfg := bigRepo(t, 17000, "")
	out, err := run(t, "-c", cfg, "lint")
	if err == nil || !strings.Contains(out, "Record "+bigID+" body is ") || !strings.Contains(out, "over the limit of 16384 bytes. Split it into smaller records.") {
		t.Fatalf("oversize record passed lint: %v\n%s", err, out)
	}
}

func TestLintBodySizeConfigOverrides(t *testing.T) {
	_, cfg := bigRepo(t, 17000, "max_record_bytes: 40000\n")
	mustRun(t, "-c", cfg, "lint")
	_, cfg = bigRepo(t, 17000, "max_record_bytes: -1\n")
	mustRun(t, "-c", cfg, "lint")
	_, cfg = bigRepo(t, 500, "max_record_bytes: 100\n")
	if out, err := run(t, "-c", cfg, "lint"); err == nil || !strings.Contains(out, "over the limit of 100 bytes") {
		t.Fatalf("lowered limit ignored: %v\n%s", err, out)
	}
}

func TestLintBodySizeLegacyConfig(t *testing.T) {
	root, _ := bigRepo(t, 500, "")
	legacy := filepath.Join(root, ".linespec.yml")
	writeFile(t, legacy, "provenance:\n  dir: provenance\n  max_record_bytes: 100\n")
	if out, err := run(t, "-c", legacy, "lint"); err == nil || !strings.Contains(out, "over the limit of 100 bytes") {
		t.Fatalf("legacy config limit ignored: %v\n%s", err, out)
	}
}

func TestLintBodySizeSarif(t *testing.T) {
	_, cfg := bigRepo(t, 500, "max_record_bytes: 100\n")
	out, _ := run(t, "-c", cfg, "lint", "--format", "sarif")
	for _, want := range []string{"PROV035", "RecordSize", "PROV036", "RecordGrowth"} {
		if !strings.Contains(out, want) {
			t.Errorf("sarif lacks %s:\n%s", want, out)
		}
	}
}

func TestLintBodyGrowthConfig(t *testing.T) {
	root, cfg := openedRepo(t, bigID)
	mustRun(t, "-c", cfg, "edit", bigID, "--intent", "Do the thing "+strings.Repeat("and more ", 40), "--reason", "grow")
	if out := mustRun(t, "-c", cfg, "lint", "--warn"); strings.Contains(out, "body grew") {
		t.Fatalf("growth warned without configuration:\n%s", out)
	}
	writeFile(t, filepath.Join(root, ".provenance.yml"), "dir: provenance\nrecord_growth_warn_percent: 50\n")
	if out := mustRun(t, "-c", cfg, "lint", "--warn"); !strings.Contains(out, "body grew from") {
		t.Fatalf("no growth warning:\n%s", out)
	}
}

func TestCheckStagedBodySize(t *testing.T) {
	root, cfg := checkRepo(t)
	stage(t, root, map[string]string{"a.go": "package a // changed\n"})
	if out, ok := check(t, cfg, "Change a ["+chkID+"]"); !ok {
		t.Fatalf("refused under the default limit:\n%s", out)
	}
	writeFile(t, cfg, "dir: provenance\ncommit_tag_required: true\nexclude_paths: ['README.md']\nmax_record_bytes: 20\n")
	if out, ok := check(t, cfg, "Change a ["+chkID+"]"); ok || !strings.Contains(out, "PROV035") {
		t.Fatalf("check --staged ignored the configured limit:\n%s", out)
	}
}
