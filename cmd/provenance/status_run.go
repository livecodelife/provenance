package main

// sedum:anchor:imports
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/status_run.go","path":"encoding/json"},"kwargs":"sha256:74a0a342507b7d2133976aa161af2fffadcd3d5ff78c2bdda1d2f2be51eabf06","body":"sha256:872d7c3e9dee608e79a7f8ef57930d24b5e30f2a57d891a52549179ace45946a"}
import "encoding/json"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/status_run.go","path":"fmt"},"kwargs":"sha256:937182fefd86fa3f95ce93ac86d03dae0e229c2bf177fb630ca077402df3f334","body":"sha256:bcbac51883cbf8064e9196b371cb880cee429866652447ad557533d817857609"}
import "fmt"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/status_run.go","path":"io"},"kwargs":"sha256:4581fe515f5272ca7db8d639e5a67b5ce438ef7f2ce21804c5aa091f15d33315","body":"sha256:ef8e8abf4ef5ee40a19dc85b49bf09c5df1fe32abfe834e0ab4c2175baf80ddf"}
import "io"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/status_run.go","path":"sort"},"kwargs":"sha256:76089311753472bfcb5f3e0a50d902a8141d2a5171a640d9f9b897410604948a","body":"sha256:f197172617ae21ef23b1855b09aafb14571020ae81bff877d63d3ff81f4bf63c"}
import "sort"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/status_run.go","path":"strings"},"kwargs":"sha256:28fd8ac86b11531ff021b87f13ef40a81c8572034d13921f57b0113904776350","body":"sha256:a9af3c0bc4bf9342df9d7e89a324523fdba7941a9ca4190270e68ff3c4a25ea6"}
import "strings"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/status_run.go","path":"github.com/spf13/cobra"},"kwargs":"sha256:3d4dbedefc9bae00efac244125cec258757599b893d58d0aae93560811ac7f44","body":"sha256:f361c02d0f8e1999cf3fb715393e16310eeec9debd5aaa13936af7617e2b46aa"}
import "github.com/spf13/cobra"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/status_run.go","path":"github.com/livecodelife/provenance/record"},"kwargs":"sha256:ddd7f2659fd59242091696795f830b0fe07215cd35f882cf6bb02519408e9b42","body":"sha256:acbf8628061291d11aa39e9ea64ecc91095a117057cfe6f1958ef2c437fac003"}
import "github.com/livecodelife/provenance/record"

// /sedum:addImport

// sedum:anchor:decls
// sedum:setType {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:ebb283283a745fdc09f0294b6e79bd879a830829cb964550ec6b4432fee5bb72","id":{"file":"cmd/provenance/status_run.go","name":"statusSpec"},"kwargs":"sha256:908cf6a9470073e6473b9075332610852465d48a433d42e99bd9abbccca0dc19","body":"sha256:488e18bf625c6f16808e13eb8313ee74e2045a89563086e22d78fc7828f29dd6"}
type statusSpec struct {
	Path       string `json:"path"`
	Type       string `json:"type,omitempty"`
	RunCommand string `json:"run_command,omitempty"`
}

// /sedum:setType
// sedum:setType {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:ebb283283a745fdc09f0294b6e79bd879a830829cb964550ec6b4432fee5bb72","id":{"file":"cmd/provenance/status_run.go","name":"statusRecord"},"kwargs":"sha256:c78570674461e3c4e72b655e029f6f27a6d17d8be4e062ec95509fbf3a21f3ca","body":"sha256:8632fea58fe99744d958f5537eeb18894f1569aed0d962b602528d851e2b6192"}
type statusRecord struct {
	ID                string       `json:"id"`
	Title             string       `json:"title"`
	Type              string       `json:"type"`
	Status            string       `json:"status"`
	Version           int          `json:"version"`
	Reason            string       `json:"reason"`
	ReasonKind        string       `json:"reason_kind,omitempty"`
	CreatedAt         string       `json:"created_at"`
	Author            string       `json:"author"`
	Aliases           []string     `json:"aliases,omitempty"`
	Intent            string       `json:"intent"`
	Constraints       []string     `json:"constraints"`
	AffectedScope     []string     `json:"affected_scope"`
	ForbiddenScope    []string     `json:"forbidden_scope"`
	Implements        string       `json:"implements,omitempty"`
	ImplementsVersion int          `json:"implements_version,omitempty"`
	Related           []string     `json:"related"`
	Tags              []string     `json:"tags"`
	AssociatedSpecs   []statusSpec `json:"associated_specs"`
	SealedAtSHA       string       `json:"sealed_at_sha,omitempty"`
}

// /sedum:setType
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/status_run.go","name":"toStatusRecord"},"kwargs":"sha256:7f66ab21c38efe45b3f742a58433fd87b9b9ae7eaf884c4330131579ccb9939c","body":"sha256:996755dd94652dc7ef796bbc599ac5a73031678909173300d3b3f4e0c9753d13"}
func toStatusRecord(r *record.Record) statusRecord {
	strs := func(s []string) []string {
		if s == nil {
			return []string{}
		}
		return s
	}
	specs := []statusSpec{}
	for _, s := range r.AssociatedSpecs {
		specs = append(specs, statusSpec{Path: s.Path, Type: s.Type, RunCommand: s.RunCommand})
	}
	return statusRecord{
		ID:                r.ID,
		Title:             r.Title,
		Type:              string(r.EffectiveType()),
		Status:            string(r.Status),
		Version:           r.Version,
		Reason:            r.Reason,
		ReasonKind:        r.ReasonKind,
		CreatedAt:         r.CreatedAt,
		Author:            r.Author,
		Aliases:           strs(r.Aliases),
		Intent:            r.Intent,
		Constraints:       strs(r.Constraints),
		AffectedScope:     strs(r.AffectedScope),
		ForbiddenScope:    strs(r.ForbiddenScope),
		Implements:        r.Implements,
		ImplementsVersion: r.ImplementsVersion,
		Related:           strs(r.Related),
		Tags:              strs(r.Tags),
		AssociatedSpecs:   specs,
		SealedAtSHA:       r.SealedAtSHA,
	}
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/status_run.go","name":"printTable"},"kwargs":"sha256:4e53ad382d7675f0a8190ae0253358ddc0ca006bada341f3c6eed8f972e9b6dd","body":"sha256:4165ea2bd2cff3be3ee577273dcc8fb7e4ed69e372b8fe9bbd1a55e6ad4a796a"}
func printTable(out io.Writer, enforcement string, recs []*record.Record) {
	fmt.Fprint(out, "\nPROVENANCE RECORDS\n\n")
	if enforcement == "" {
		enforcement = "none"
	}
	fmt.Fprintf(out, "  Enforcement: %s\n\n", enforcement)
	fmt.Fprintf(out, "  %-26s %-14s %-45s %s\n", "ID", "STATUS", "TITLE", "LINESPECS")
	fmt.Fprint(out, "  "+strings.Repeat("-", 96)+"\n")
	open := 0
	for _, rec := range recs {
		status := string(rec.Status)
		if rec.Status == record.StatusOpen && len(rec.AssociatedSpecs) == 0 {
			status = "open ⚠"
			open++
		}
		title := rec.Title
		if len(title) > 42 {
			title = title[:39] + "..."
		}
		fmt.Fprintf(out, "  %-26s %-14s %-45s %d\n", fmt.Sprintf("%s@%d", rec.ID, rec.Version), status, title, len(rec.AssociatedSpecs))
	}
	if open > 0 {
		fmt.Fprintf(out, "\n⚠ %d open records have no associated LineSpecs\n", open)
	}
	fmt.Fprint(out, "\n")
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/status_run.go","name":"printDetail"},"kwargs":"sha256:1107a3aef4919ea443a4e3882b02bab0a429dd8f11d6fe60a92e64d1366e5ae4","body":"sha256:a8fc5e6a9d49a91794276d3190b795d06dc5bc45e47022a68da565e5240ce6f2"}
func printDetail(out io.Writer, rec *record.Record, all []*record.Record) {
	status := string(rec.Status)
	if rec.Status == record.StatusOpen && len(rec.AssociatedSpecs) == 0 {
		status = "open ⚠"
	}
	fmt.Fprintf(out, "\n%s@%d  ·  %s\n", rec.ID, rec.Version, status)
	fmt.Fprint(out, strings.Repeat("─", 60)+"\n\n")
	fmt.Fprintf(out, "Title:        %s\n", rec.Title)
	fmt.Fprintf(out, "Author:       %s\n", rec.Author)
	fmt.Fprintf(out, "Created:      %s\n", rec.CreatedAt)
	fmt.Fprintf(out, "Version:      %d", rec.Version)
	if rec.ReasonKind == record.ReasonKindFix {
		fmt.Fprintf(out, " (fix: %s)", rec.Reason)
	} else if rec.Reason != "" {
		fmt.Fprintf(out, " (%s)", rec.Reason)
	}
	fmt.Fprintln(out)
	if len(rec.Aliases) > 0 {
		fmt.Fprintf(out, "Aliases:      %s\n", strings.Join(rec.Aliases, ", "))
	}
	if rec.Status == record.StatusImplemented && rec.SealedAtSHA != "" {
		sha := rec.SealedAtSHA
		if len(sha) > 7 {
			sha = sha[:7]
		}
		fmt.Fprintf(out, "Sealed at:    %s\n", sha)
	}
	if rec.Implements != "" {
		line := rec.Implements
		if rec.ImplementsVersion != 0 {
			line = fmt.Sprintf("%s@%d", rec.Implements, rec.ImplementsVersion)
		}
		for _, p := range all {
			if p.ID == rec.Implements {
				line += "  " + p.Title
				break
			}
		}
		fmt.Fprintf(out, "Implements:   %s\n", line)
	} else {
		fmt.Fprintln(out, "Implements:   —")
	}
	var impl []*record.Record
	for _, c := range all {
		if c.Implements == rec.ID {
			impl = append(impl, c)
		}
	}
	if len(impl) == 0 {
		fmt.Fprintln(out, "Implemented by: —")
	} else {
		fmt.Fprintln(out, "Implemented by:")
		for _, c := range impl {
			fmt.Fprintf(out, "  · %s  [%s] %s\n", c.ID, c.EffectiveType(), c.Title)
		}
	}
	if len(rec.Tags) > 0 {
		fmt.Fprintf(out, "Tags:         %s\n", strings.Join(rec.Tags, ", "))
	}
	fmt.Fprintln(out)
	if rec.Intent != "" {
		fmt.Fprintln(out, "Intent:")
		for _, line := range strings.Split(rec.Intent, "\n") {
			fmt.Fprintf(out, "  %s\n", line)
		}
		fmt.Fprintln(out)
	}
	writeList := func(title string, items []string) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintln(out, title)
		for _, item := range items {
			fmt.Fprintf(out, "  · %s\n", item)
		}
		fmt.Fprintln(out)
	}
	writeList("Constraints:", rec.Constraints)
	writeList("Allowed Scope:", rec.AffectedScope)
	writeList("Forbidden Scope (explicit):", rec.ForbiddenScope)
	var paths []string
	for _, s := range rec.AssociatedSpecs {
		paths = append(paths, s.Path)
	}
	writeList("Associated Specs:", paths)
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-12b1ca97","gen":"sha256:908618dc75438241792dc48ed6eb25612a6d1c09ed3842ff64a3c1a474d357a8","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/status_run.go","name":"runStatus"},"kwargs":"sha256:8f92c59ececc0dbc6fc455b2ad885be5933c654c5db8d36e53b1e97370ec78e2","body":"sha256:aaf419d4c883613d4519237445ae83403782d3fb962ef74d2083af58a121e9ab"}
func runStatus(out io.Writer, cmd *cobra.Command, args []string) error {
	r, err := openRepo(cmd)
	if err != nil {
		return err
	}
	recordID, _ := cmd.Flags().GetString("record")
	filter, _ := cmd.Flags().GetString("filter")
	format, _ := cmd.Flags().GetString("format")
	if format != "" && format != "human" && format != "json" {
		return fmt.Errorf("unknown format %q (human|json)", format)
	}
	ids, err := r.Store.List()
	if err != nil {
		return err
	}
	sort.Strings(ids)
	var all []*record.Record
	var loadErr error
	for _, id := range ids {
		rec, err := r.Store.LoadRecord(id)
		if err != nil {
			loadErr = err
			break
		}
		all = append(all, rec)
	}
	record.FlushIndexCaches()
	if loadErr != nil {
		return loadErr
	}
	if recordID != "" {
		rec, _, err := r.resolve(recordID)
		if err != nil {
			return err
		}
		if format == "json" {
			enc := json.NewEncoder(out)
			enc.SetIndent("", "  ")
			return enc.Encode(map[string]statusRecord{"record": toStatusRecord(rec)})
		}
		printDetail(out, rec, all)
		return nil
	}
	filtered := []*record.Record{}
	switch {
	case filter == "":
		filtered = append(filtered, all...)
	case strings.HasPrefix(filter, "tag:"):
		name := strings.TrimPrefix(filter, "tag:")
		for _, rec := range all {
			for _, t := range rec.Tags {
				if t == name {
					filtered = append(filtered, rec)
					break
				}
			}
		}
	case filter == "draft" || filter == "open" || filter == "implemented" || filter == "deprecated":
		for _, rec := range all {
			if string(rec.Status) == filter {
				filtered = append(filtered, rec)
			}
		}
	default:
		return fmt.Errorf("unknown filter %q (draft|open|implemented|deprecated or tag:name)", filter)
	}
	if format == "json" {
		recs := make([]statusRecord, 0, len(filtered))
		for _, rec := range filtered {
			recs = append(recs, toStatusRecord(rec))
		}
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		return enc.Encode(map[string][]statusRecord{"records": recs})
	}
	printTable(out, r.Config.Enforcement, filtered)
	return nil
}

// /sedum:setFunction
