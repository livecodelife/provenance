package lint

import (
	"fmt"
	"strings"
	"testing"

	"github.com/livecodelife/provenance/record"
)

// sized is a record of the given status whose intent holds n bytes.
func sized(id string, status record.Status, n int) *record.Record {
	r := newRecord(id, status)
	r.Intent = strings.Repeat("x", n)
	return r
}

func bodyBytes(r *record.Record) int { return len(record.GenCanonical(r.GenInput())) }

// sizeIssues saves r and returns its issues of the given rule under opts.
func sizeIssues(t *testing.T, rule string, opts Options, s *record.FilesStore, id string) []Issue {
	t.Helper()
	opts.Root = s.Root
	res, err := Lint(s, opts)
	if err != nil {
		t.Fatal(err)
	}
	var out []Issue
	for _, i := range res.Issues {
		if i.Rule == rule && i.RecordID == id {
			out = append(out, i)
		}
	}
	return out
}

func savedSize(t *testing.T, r *record.Record) *record.FilesStore {
	t.Helper()
	s := &record.FilesStore{Root: t.TempDir()}
	if err := s.Save(r, nil); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestBodySizeDefaultLimit(t *testing.T) {
	if DefaultMaxBodyBytes != 16384 {
		t.Fatalf("default limit %d", DefaultMaxBodyBytes)
	}
	over := sized("prov-2026-0000e001", record.StatusDraft, 17000)
	got := sizeIssues(t, RuleBodySize, Options{}, savedSize(t, over), over.ID)
	if len(got) != 1 {
		t.Fatalf("issues %+v", got)
	}
	want := fmt.Sprintf("Record %s body is %d bytes, over the limit of 16384 bytes. Split it into smaller records.", over.ID, bodyBytes(over))
	if got[0].Severity != SeverityError || got[0].Field != "body" || got[0].Message != want {
		t.Fatalf("issue %+v\nwant message %q", got[0], want)
	}
	under := sized("prov-2026-0000e002", record.StatusDraft, 15000)
	if got := sizeIssues(t, RuleBodySize, Options{}, savedSize(t, under), under.ID); len(got) != 0 {
		t.Fatalf("under the limit flagged: %+v", got)
	}
}

func TestBodySizeConfiguredLimit(t *testing.T) {
	r := sized("prov-2026-0000e003", record.StatusDraft, 300)
	s := savedSize(t, r)
	n := bodyBytes(r)
	if got := sizeIssues(t, RuleBodySize, Options{MaxBodyBytes: n}, s, r.ID); len(got) != 0 {
		t.Fatalf("a body exactly at the limit is flagged: %+v", got)
	}
	if got := sizeIssues(t, RuleBodySize, Options{MaxBodyBytes: n - 1}, s, r.ID); len(got) != 1 {
		t.Fatalf("one byte over the limit: %+v", got)
	}
	big := sized("prov-2026-0000e004", record.StatusDraft, 20000)
	bs := savedSize(t, big)
	if got := sizeIssues(t, RuleBodySize, Options{MaxBodyBytes: 40000}, bs, big.ID); len(got) != 0 {
		t.Fatalf("raised limit ignored: %+v", got)
	}
	if got := sizeIssues(t, RuleBodySize, Options{MaxBodyBytes: -1}, bs, big.ID); len(got) != 0 {
		t.Fatalf("negative limit does not turn the rule off: %+v", got)
	}
}

func TestBodySizeSeverityByStatus(t *testing.T) {
	for status, want := range map[record.Status]Severity{
		record.StatusDraft:       SeverityError,
		record.StatusOpen:        SeverityError,
		record.StatusImplemented: SeverityWarning,
		record.StatusDeprecated:  "",
	} {
		r := sized("prov-2026-0000e005", status, 200)
		got := sizeIssues(t, RuleBodySize, Options{MaxBodyBytes: 100}, savedSize(t, r), r.ID)
		switch {
		case want == "" && len(got) != 0:
			t.Errorf("%s: flagged %+v", status, got)
		case want != "" && (len(got) != 1 || got[0].Severity != want):
			t.Errorf("%s: want one %s, got %+v", status, want, got)
		}
	}
}

func TestBodySizeSkipsSharedRecords(t *testing.T) {
	local := sized("prov-2026-0000e006", record.StatusDraft, 10)
	remote := sized("prov-2026-0000e007", record.StatusOpen, 500)
	opts := Options{MaxBodyBytes: 200, Shared: map[string]*record.Record{remote.ID: remote}}
	if got := sizeIssues(t, RuleBodySize, opts, savedSize(t, local), remote.ID); len(got) != 0 {
		t.Fatalf("shared record flagged: %+v", got)
	}
}

// grown is a store holding a record at version 2: version 1 has an intent of
// before bytes and version 2 of after bytes.
func grown(t *testing.T, before, after int) (*record.FilesStore, *record.Record, int, int) {
	t.Helper()
	r := sized("prov-2026-0000e008", record.StatusOpen, before)
	s := savedSize(t, r)
	if _, err := record.Commit(s, r, nil, record.Bump{Author: "a@b"}); err != nil {
		t.Fatal(err)
	}
	prev := bodyBytes(r)
	r.Intent = strings.Repeat("x", after)
	if _, err := record.Commit(s, r, nil, record.Bump{Author: "a@b", Reason: "grow"}); err != nil {
		t.Fatal(err)
	}
	return s, r, prev, bodyBytes(r)
}

func TestBodyGrowthOnlyWhenConfigured(t *testing.T) {
	s, r, prev, size := grown(t, 100, 600)
	for _, off := range []int{0, -1} {
		if got := sizeIssues(t, RuleBodyGrowth, Options{GrowthWarnPercent: off}, s, r.ID); len(got) != 0 {
			t.Fatalf("percent %d: %+v", off, got)
		}
	}
	got := sizeIssues(t, RuleBodyGrowth, Options{GrowthWarnPercent: 50}, s, r.ID)
	want := fmt.Sprintf("Record %s body grew from %d bytes at version 1 to %d bytes, more than 50%%. Consider splitting it into smaller records.", r.ID, prev, size)
	if len(got) != 1 || got[0].Severity != SeverityWarning || got[0].Field != "body" || got[0].Message != want {
		t.Fatalf("issues %+v\nwant message %q", got, want)
	}
	// The warning does not depend on the size limit being on.
	if got := sizeIssues(t, RuleBodyGrowth, Options{GrowthWarnPercent: 50, MaxBodyBytes: -1}, s, r.ID); len(got) != 1 {
		t.Fatalf("with the limit off: %+v", got)
	}
	if got := sizeIssues(t, RuleBodyGrowth, Options{GrowthWarnPercent: 1000}, s, r.ID); len(got) != 0 {
		t.Fatalf("growth under the percentage warned: %+v", got)
	}
}

func TestBodyGrowthSkipsSealedRecords(t *testing.T) {
	s, r, _, _ := grown(t, 100, 600)
	r.Status = record.StatusImplemented
	_, doc, err := s.Load(r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(r, doc); err != nil {
		t.Fatal(err)
	}
	if got := sizeIssues(t, RuleBodyGrowth, Options{GrowthWarnPercent: 50}, s, r.ID); len(got) != 0 {
		t.Fatalf("implemented record warned: %+v", got)
	}
}
