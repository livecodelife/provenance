package main

// sedum:anchor:imports
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-13029e5c","gen":"sha256:15c63bfaa023736bc32c5dff5b8e67e2f83b69f5fa1351fe5a0aa3163446e23a","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"sort"},"kwargs":"sha256:a479cd8a60915209dbaa5da210fcbd004406f0a53a4016a69a5417f427affac5","body":"sha256:f197172617ae21ef23b1855b09aafb14571020ae81bff877d63d3ff81f4bf63c"}
import "sort"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-183122cb","gen":"sha256:84a1c08460900040303ce16925f9471f2077dd5263debc6cd288ec08cd1c12e6","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"github.com/livecodelife/provenance/scope"},"kwargs":"sha256:60812024426a1dd2b7f1be59158b7b06b56a1157d02dc1e8b1c154dabe807a0e","body":"sha256:4ec0116f2b0d829a4ed0e1f2a40f17d465f6f981c35c8fd5427721c94a450e53"}
import "github.com/livecodelife/provenance/scope"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-1b8648e8","gen":"sha256:ee44481db9fd8a34279519e3101498927ff1f7845dc440a71240b0d1a4429090","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"errors"},"kwargs":"sha256:366bf9916b151e8701912e6a1493fb5c323b0832a77f8cf12f0be720a83e2d1c","body":"sha256:2b718237ba0a56467c8fd494cc131e942ef410e6228c03b644d70476c71862dc"}
import "errors"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-1b8648e8","gen":"sha256:ee44481db9fd8a34279519e3101498927ff1f7845dc440a71240b0d1a4429090","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"os/exec"},"kwargs":"sha256:920362640dd78e62731bb6222a501260194d5a305900a1f63615e1b77179f1a6","body":"sha256:5970e9ca793f55e2beb08de623e98bdbc0ced178860fedd953eef7e15026ee19"}
import "os/exec"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-1b8648e8","gen":"sha256:ee44481db9fd8a34279519e3101498927ff1f7845dc440a71240b0d1a4429090","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"strings"},"kwargs":"sha256:c092a5a4d60e63967b3e3ecfca4b992a2c84adecc2cdfd9b3ebff95b922a447c","body":"sha256:a9af3c0bc4bf9342df9d7e89a324523fdba7941a9ca4190270e68ff3c4a25ea6"}
import "strings"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-312f88ec","gen":"sha256:f60d479cde12482926d3b0f944fe66c5113fd9314da96cdafe764f60482ccf89","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"os"},"kwargs":"sha256:3b2924a6e856c1682071b97ace8fa06775ce31bf3e0d1b1af802069f10f20aae","body":"sha256:7c6e309eb2575d4aa451ec2ab83161d13e9ae03bbca3a4d2ecf30ce12adf0905"}
import "os"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-61618792","gen":"sha256:a2c93ab38f0ee28e01d9ce9739cde4f19fdefc8cc0a2f809c6a5952a1aad5305","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"path"},"kwargs":"sha256:a9be50448dcd22decccbec803309263ae869c94c077f7890fc08c5243814a21b","body":"sha256:c8c46e2b4136d27afcfddd73e765db239e056b6cba04d989689431e735645f13"}
import "path"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-90a2f51c","gen":"sha256:9fa989c570ee655cb26cc9ee42d354d7ac1e3bd5ed01a614c26da65da1e1d0ba","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"fmt"},"kwargs":"sha256:8b350d2adf775f418944643b89f27b7375d69037be61899c32d595cc84718e88","body":"sha256:bcbac51883cbf8064e9196b371cb880cee429866652447ad557533d817857609"}
import "fmt"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-90a2f51c","gen":"sha256:9fa989c570ee655cb26cc9ee42d354d7ac1e3bd5ed01a614c26da65da1e1d0ba","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"github.com/livecodelife/provenance/lint"},"kwargs":"sha256:7d7b8fdba14a8ae576ba6ed72c2e64332430625de43eaa1f6e2face22e148f11","body":"sha256:9abff5a2d82dd8a4177704699227186fed48d7e0d093d2d2d5c565b09ff787d7"}
import "github.com/livecodelife/provenance/lint"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-d20fa4bc","gen":"sha256:773ac58733e32207f57e17c8cb6f5446a7a31c43a1c5e89b6b260ee07086ff1d","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"github.com/livecodelife/provenance/record"},"kwargs":"sha256:77e4f450c7e1c269f1e0095ce73b168611c50f4be70f77aa9496557d9a6bd545","body":"sha256:acbf8628061291d11aa39e9ea64ecc91095a117057cfe6f1958ef2c437fac003"}
import "github.com/livecodelife/provenance/record"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-fcf1821e","gen":"sha256:ba400525f746c85cd27b769143b8d40ad9289791dfc437e865e2c053a5860663","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/check_sparse_run.go","path":"path/filepath"},"kwargs":"sha256:ec1fefcace6a8117917e995c878aa752d321b6428e973f3b818f2185268ffd8a","body":"sha256:a6d196b558491e646be93f56a321f339068c64c76aa9d49bb18046e7f9c777a1"}
import "path/filepath"

// /sedum:addImport

// sedum:anchor:decls
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-13029e5c","gen":"sha256:15c63bfaa023736bc32c5dff5b8e67e2f83b69f5fa1351fe5a0aa3163446e23a","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedNeededFiles"},"kwargs":"sha256:fc67019e5c1d591ab85615aa8b4d46262e5ab003e187216f3c062dda03ec7e4e","body":"sha256:bc9da78731013ce1923a8fea5d9796cb748c7b9ad47c39575bdb778955c531cf"}
func stagedNeededFiles(r *repo, ids []string) ([]string, error) {
	indexed, err := stagedIndexFiles(r)
	if err != nil {
		return nil, err
	}
	var files []string
	files = append(files, stagedBaseFiles(r, indexed)...)
	files = append(files, stagedRecordFiles(r, ids, indexed)...)
	scoped, err := stagedScopeFiles(r, ids, indexed)
	if err != nil {
		return nil, err
	}
	files = append(files, scoped...)
	seen := make(map[string]bool, len(files))
	out := make([]string, 0, len(files))
	for _, f := range files {
		if seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	sort.Strings(out)
	return out, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-183122cb","gen":"sha256:84a1c08460900040303ce16925f9471f2077dd5263debc6cd288ec08cd1c12e6","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedScopeFiles"},"kwargs":"sha256:89eaa71f3fcf34e09312f431f3ac6772a8cd55dc8be89fb59fda8eff89ef4e1c","body":"sha256:80f7ed46260fcbf56a337a14760e1e33e43e57a6dfe0b48eddc9aaa6663a8b5f"}
func stagedScopeFiles(r *repo, ids []string, indexed map[string]bool) ([]string, error) {
	prefix, err := r.git("rev-parse", "--show-prefix")
	if err != nil {
		return nil, err
	}
	var out []string
	add := func(p string) {
		clean := path.Clean(p)
		if clean == ".." || strings.HasPrefix(clean, "../") {
			if ext := stagedExternalFile(r, prefix, p); ext != "" {
				out = append(out, ext)
			}
			return
		}
		if indexed[p] {
			out = append(out, p)
		}
	}
	for _, id := range ids {
		rec, found := stagedRecord(r, id)
		if !found {
			continue
		}
		entries := append(append([]string{}, rec.AffectedScope...), rec.ForbiddenScope...)
		for _, s := range entries {
			if scope.IsPattern(s) {
				for key, keep := range indexed {
					if !keep {
						continue
					}
					m, merr := scope.Match(key, s)
					if merr != nil {
						return nil, merr
					}
					if m {
						out = append(out, key)
					}
				}
			} else {
				add(s)
			}
		}
		for _, sp := range rec.AssociatedSpecs {
			add(sp.Path)
		}
	}
	return out, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-1b8648e8","gen":"sha256:ee44481db9fd8a34279519e3101498927ff1f7845dc440a71240b0d1a4429090","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedGrepIDs"},"kwargs":"sha256:c193087c5d777007250fe0f204028bb6538f18c38178b62a02a693e45f04243d","body":"sha256:77485e4da991b6ca50a87ffcee033c642abab2c85bd158ca90daa057a3ad8a43"}
func stagedGrepIDs(r *repo, args []string) ([]string, error) {
	grepArgs := append([]string{"grep", "--cached", "-l"}, args...)
	grepArgs = append(grepArgs, "--", r.Config.Dir)
	out, err := r.git(grepArgs...)
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
			return []string{}, nil
		}
		return nil, err
	}
	var ids []string
	for _, line := range strings.Split(out, "\n") {
		id := recordFileID(r, line)
		if id == "" {
			continue
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-312f88ec","gen":"sha256:f60d479cde12482926d3b0f944fe66c5113fd9314da96cdafe764f60482ccf89","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedSparseTree"},"kwargs":"sha256:4e9c4b5c07419bd272a67be2535e1aed53d77cf193c48dc16fc12bc7a017bc25","body":"sha256:c7c2352263e6b1c75fa39d6f3810c7bc07206c5c270e18d0909fe05105d6e033"}
func stagedSparseTree(r *repo, files []string) (string, func(), error) {
	dir, err := os.MkdirTemp("", "provenance-staged-")
	if err != nil {
		return "", nil, err
	}
	cleanup := func() { os.RemoveAll(dir) }
	top, err := r.git("rev-parse", "--show-toplevel")
	if err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	prefix, err := r.git("rev-parse", "--show-prefix")
	if err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	if err := stagedCheckout(r, top, dir, prefix, files); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	path := dir
	if prefix != "" {
		path = dir + string(os.PathSeparator) + strings.ReplaceAll(prefix, "/", string(os.PathSeparator))
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		os.RemoveAll(dir)
		return "", nil, err
	}
	return path, cleanup, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-5263a3c5","gen":"sha256:ba1a945a4935b0264531e99ae156bb2c9efe72e6256d885b079eb2ba3fce18c9","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedCheckout"},"kwargs":"sha256:40ca757cf46800f4ca0990c615910d591cc13fa55ccd7ef4f68dcfcd8fae1ff4","body":"sha256:e283c21ba9989957e6406a16b7d6236a949875915f24fa64f528216272fdde64"}
func stagedCheckout(r *repo, top, dest, prefix string, files []string) error {
	if len(files) == 0 {
		return nil
	}
	const chunkSize = 200
	for start := 0; start < len(files); start += chunkSize {
		end := start + chunkSize
		if end > len(files) {
			end = len(files)
		}
		args := []string{"-C", top, "checkout-index", "--prefix=" + dest + "/", "--"}
		for _, f := range files[start:end] {
			args = append(args, path.Clean(prefix+f))
		}
		if _, err := r.git(args...); err != nil {
			return err
		}
	}
	return nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-61618792","gen":"sha256:a2c93ab38f0ee28e01d9ce9739cde4f19fdefc8cc0a2f809c6a5952a1aad5305","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedExternalFile"},"kwargs":"sha256:3c2e37a86abb584f3ca7b30112ded2c8ee191b69747194889b2fa2ef7bd8cfc8","body":"sha256:2fbfbf639afca0eb29366c9a00a5c09a47e08e319b25110ec2f5de8b10957b6c"}
func stagedExternalFile(r *repo, prefix, rel string) string {
	joined := path.Join(prefix, rel)
	if joined == ".." || strings.HasPrefix(joined, "../") {
		return ""
	}
	out, err := r.git("ls-files", "-z", "--cached", "--", ":(top,literal)"+joined)
	if err != nil || out == "" {
		return ""
	}
	first, _, _ := strings.Cut(out, "\x00")
	return first
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-88120e11","gen":"sha256:1de1e3d9bdcaffed2168beaddc10e6210e5e5db402084ee73a11bc6ffdc051bf","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedRecordFiles"},"kwargs":"sha256:c20bc6e39543e7321d1a0e9975b1a0c5c48a3d87a31136478a201430ed5e2f99","body":"sha256:c9f2c32521aaa17607ae8fbf14c76e4bab04ea4d45cf850dfe79b3a9b6b0c411"}
func stagedRecordFiles(r *repo, ids []string, indexed map[string]bool) []string {
	sorted := append([]string(nil), ids...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j] < sorted[j-1]; j-- {
			sorted[j], sorted[j-1] = sorted[j-1], sorted[j]
		}
	}
	var out []string
	for _, id := range sorted {
		var group []string
		rec := r.Config.Dir + "/" + id + ".yml"
		if indexed[rec] {
			group = append(group, rec)
		}
		prefix := r.Config.Dir + "/.versions/" + id + "/"
		for p := range indexed {
			if strings.HasPrefix(p, prefix) {
				group = append(group, p)
			}
		}
		for i := 1; i < len(group); i++ {
			for j := i; j > 0 && group[j] < group[j-1]; j-- {
				group[j], group[j-1] = group[j-1], group[j]
			}
		}
		out = append(out, group...)
	}
	return out
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-8e180500","gen":"sha256:0fbc0e8b334a935e9eb645009837a554a10b3020a031f103d17f6439ed92bc86","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedChildren"},"kwargs":"sha256:ed4a5bc42acfb9b073b85cb826ec2292d9f6ff3b22ccf92ab515a3119e836fc5","body":"sha256:6eaf4ce56c9cd3a1ae68a0d4925e0cec74be4af45b1ab323edfa7aaace41dcd6"}
func stagedChildren(r *repo, id string) ([]string, error) {
	cands, err := stagedGrepIDs(r, []string{"-F", "-e", id})
	if err != nil {
		return nil, err
	}
	var kids []string
	for _, c := range cands {
		rec, ok := stagedRecord(r, c)
		if !ok {
			continue
		}
		if rec.Implements == id {
			kids = append(kids, c)
		}
	}
	return kids, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-90a2f51c","gen":"sha256:9fa989c570ee655cb26cc9ee42d354d7ac1e3bd5ed01a614c26da65da1e1d0ba","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedRecordIDs"},"kwargs":"sha256:1b3b5109dfca1019708d7a1b5d6765d41aa3a600d9e6713d1be7115408005a3b","body":"sha256:53ae08a021194ef6af2a25d59b4315f2657f2a7330d82cc16a881fb30438c4ee"}
func stagedRecordIDs(r *repo, paths []string, message string) ([]string, error) {
	ids := map[string]bool{}
	for _, p := range paths {
		if id := recordFileID(r, p); id != "" {
			ids[id] = true
		}
		if owner := snapshotOwner(r, p); owner != "" {
			ids[owner] = true
		}
	}
	var tagIDs []string
	for _, tag := range lint.ParseCommitTags(message) {
		tagIDs = append(tagIDs, tag.ID)
		ids[tag.ID] = true
	}
	for _, id := range tagIDs {
		if _, ok := stagedRecord(r, id); !ok {
			return nil, fmt.Errorf("tag %s has no record file in the staged index", id)
		}
	}
	var base []string
	for id := range ids {
		base = append(base, id)
	}
	for _, id := range base {
		children, err := stagedChildren(r, id)
		if err != nil {
			return nil, err
		}
		for _, c := range children {
			ids[c] = true
		}
	}
	locked, err := stagedLocked(r)
	if err != nil {
		return nil, err
	}
	for _, id := range locked {
		ids[id] = true
	}
	var considered []string
	for id := range ids {
		considered = append(considered, id)
	}
	for _, id := range considered {
		rec, ok := stagedRecord(r, id)
		if !ok {
			continue
		}
		if rec.Schema == 1 {
			return nil, fmt.Errorf("record %s uses schema 1", id)
		}
		if rec.Implements != "" && rec.ImplementsRepo == "" && rec.ImplementsURI == "" {
			if _, ok := stagedRecord(r, rec.Implements); !ok {
				return nil, fmt.Errorf("parent %s of %s has no record file in the staged index", rec.Implements, id)
			}
			ids[rec.Implements] = true
		}
		for _, rel := range rec.Related {
			if _, ok := stagedRecord(r, rel); ok {
				ids[rel] = true
			}
		}
	}
	out := make([]string, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Strings(out)
	return out, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-ba8163a6","gen":"sha256:08e88cc427326ba7bdd439305887af0cb1fd5120f5d7825d43ddcf967a36c998","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedIndexFiles"},"kwargs":"sha256:18f251065eb5d748d90dfb18b5835238a84505961b20e390295bef297f08dcf3","body":"sha256:e889dcf1a6d3555bb5ec533a5ec49b2995713cd7ea2587093970c32a6488e0d5"}
func stagedIndexFiles(r *repo) (map[string]bool, error) {
	out, err := r.git("ls-files", "-z", "--cached")
	if err != nil {
		return nil, err
	}
	files := make(map[string]bool)
	for _, p := range strings.Split(out, "\x00") {
		if p == "" {
			continue
		}
		files[p] = true
	}
	return files, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-c245b2f1","gen":"sha256:5ab39d515ab740d11814886baa4f5f1dc33a944a9bbcb3c816fdb95f0dceec9b","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedLocked"},"kwargs":"sha256:d60eba7c0574e2b2b612771439183e5bf7f90eb7207c881a0118da1da889ac50","body":"sha256:2cd47360d90e59c9c114a6567e327edb0260776c6bda4a1b42452a64fe1b8c7f"}
func stagedLocked(r *repo) ([]string, error) {
	ids, err := stagedGrepIDs(r, []string{"-F", "-e", "locked:"})
	if err != nil {
		return nil, err
	}
	var locked []string
	for _, id := range ids {
		rec, ok := stagedRecord(r, id)
		if !ok {
			continue
		}
		if rec.Locked {
			locked = append(locked, id)
		}
	}
	return locked, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-d20fa4bc","gen":"sha256:773ac58733e32207f57e17c8cb6f5446a7a31c43a1c5e89b6b260ee07086ff1d","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedRecord"},"kwargs":"sha256:5c3977162e16c22b48702f018fe9403587b0efeef53473fe59e65b38bd945f6c","body":"sha256:8245862775c8cf0cad6351103c7ef62b866985de8c3b1c10104d945a5b18fca8"}
func stagedRecord(r *repo, id string) (*record.Record, bool) {
	out, err := r.git("show", ":./"+r.Config.Dir+"/"+id+".yml")
	if err != nil {
		return nil, false
	}
	doc, err := record.Parse([]byte(out + "\n"))
	if err != nil {
		return nil, false
	}
	return doc.Record(), true
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-e287d112","gen":"sha256:2dad68814ae53b8b6b1fe8dadd350f7f1ddad21893e11b02a7bf884c9cbb2683","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedSparseFiles"},"kwargs":"sha256:ed19b055dfbf4bf9f18321d3622e9d16c2a27331edd8cb916a7485754ab57dd2","body":"sha256:754b669a4c18f3a0c4b36be48d729b0b41a2f8e9e56ee8ae3667ec2266b7421e"}
func stagedSparseFiles(r *repo, needed []string, staged []string) ([]string, error) {
	indexed, err := stagedIndexFiles(r)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool, len(needed)+len(staged))
	var out []string
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, p := range needed {
		add(p)
	}
	for _, p := range staged {
		if indexed[p] {
			add(p)
		}
	}
	sort.Strings(out)
	return out, nil
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-fcf1821e","gen":"sha256:ba400525f746c85cd27b769143b8d40ad9289791dfc437e865e2c053a5860663","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/check_sparse_run.go","name":"stagedBaseFiles"},"kwargs":"sha256:cdfb1e0c0cf5d5e94fc2d7f273da81d0637beaac42c540f5f322ff3d9514899b","body":"sha256:1a330eb199b7ea5331fa4d92fbcba15179dcccddb646135d337b367cf903c42f"}
func stagedBaseFiles(r *repo, indexed map[string]bool) []string {
	var candidates []string
	if r.ConfigPath != "" {
		candidates = append(candidates, filepath.Base(r.ConfigPath))
	}
	candidates = append(candidates, ".provenance.yml", ".linespec.yml", manifestPath)
	seen := map[string]bool{}
	var out []string
	for _, c := range candidates {
		if seen[c] || !indexed[c] {
			continue
		}
		seen[c] = true
		out = append(out, c)
	}
	return out
}

// /sedum:setFunction
