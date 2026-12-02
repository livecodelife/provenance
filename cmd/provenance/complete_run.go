package main

// sedum:anchor:imports
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-0fc863f2","gen":"sha256:ba154d0e81bd6c77e8d45b02506c2c3c1bd2a9b39696760f1c210d81a893abf2","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/complete_run.go","path":"github.com/livecodelife/provenance/record"},"kwargs":"sha256:221bca2f3e0d49a6885141f398c1c070b1622b3d6c611259e2066c480af704ea","body":"sha256:acbf8628061291d11aa39e9ea64ecc91095a117057cfe6f1958ef2c437fac003"}
import "github.com/livecodelife/provenance/record"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-4a77cd9f","gen":"sha256:1922553638fc6ac573b22a7c5668a05b14584c2b8263a28666fe841c6f1b0846","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/complete_run.go","path":"github.com/livecodelife/provenance/scope"},"kwargs":"sha256:46f14b460e60e0eee0f4d302b273787a536c0cb91820187e271a1479bec8ba64","body":"sha256:4ec0116f2b0d829a4ed0e1f2a40f17d465f6f981c35c8fd5427721c94a450e53"}
import "github.com/livecodelife/provenance/scope"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-8319b8da","gen":"sha256:53a0e3be2ddee01e956071b3af95d522c3f76b4c32aa357e2f3fe8c323d92644","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/complete_run.go","path":"errors"},"kwargs":"sha256:434f14537fdc9f65b6fa657d48eed9ad220f6270c04a9ef06a6fec3d58991014","body":"sha256:2b718237ba0a56467c8fd494cc131e942ef410e6228c03b644d70476c71862dc"}
import "errors"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-8319b8da","gen":"sha256:53a0e3be2ddee01e956071b3af95d522c3f76b4c32aa357e2f3fe8c323d92644","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/complete_run.go","path":"io"},"kwargs":"sha256:644008b3bf42a3295d538d1c73de014665d9d81ba65a272c741d373031d46c00","body":"sha256:ef8e8abf4ef5ee40a19dc85b49bf09c5df1fe32abfe834e0ab4c2175baf80ddf"}
import "io"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-8319b8da","gen":"sha256:53a0e3be2ddee01e956071b3af95d522c3f76b4c32aa357e2f3fe8c323d92644","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/complete_run.go","path":"github.com/spf13/cobra"},"kwargs":"sha256:0728149619db563a9f00b3f526c35ff08daa1e2ab486e6f0931f5ca2fe356913","body":"sha256:f361c02d0f8e1999cf3fb715393e16310eeec9debd5aaa13936af7617e2b46aa"}
import "github.com/spf13/cobra"

// /sedum:addImport

// sedum:anchor:decls
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-0fc863f2","gen":"sha256:ba154d0e81bd6c77e8d45b02506c2c3c1bd2a9b39696760f1c210d81a893abf2","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/complete_run.go","name":"commitsForRecord"},"kwargs":"sha256:73df3b75e99844f295cb220d05b1733626031c66e42296bde82ea204556dea92","body":"sha256:c436c0df1c768f1531be611b13e2d80cd4edb0db0899fa81d61df8bb611a51e5"}
func commitsForRecord(r *repo, rec *record.Record) []string {
	trim := func(s string) string {
		for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\r' || s[0] == '\n') {
			s = s[1:]
		}
		for len(s) > 0 {
			c := s[len(s)-1]
			if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
				s = s[:len(s)-1]
			} else {
				break
			}
		}
		return s
	}

	var hashes []string
	seen := map[string]bool{}
	ids := append([]string{rec.ID}, rec.Aliases...)
	for _, id := range ids {
		pattern := "\\[" + id + "(@[0-9]+)?\\]"
		text, err := r.git("log", "--all", "--extended-regexp", "--grep="+pattern, "--format=%H")
		if err != nil {
			continue
		}
		line := ""
		for i := 0; i <= len(text); i++ {
			if i == len(text) || text[i] == '\n' {
				h := trim(line)
				line = ""
				if h != "" && !seen[h] {
					seen[h] = true
					hashes = append(hashes, h)
				}
			} else {
				line += text[i : i+1]
			}
		}
	}
	return hashes
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-4a77cd9f","gen":"sha256:1922553638fc6ac573b22a7c5668a05b14584c2b8263a28666fe841c6f1b0846","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/complete_run.go","name":"overlappingSealed"},"kwargs":"sha256:6115dad34336bbd97a8d447b2ff6b19fb928b74b97e6cfaf77081fd8c8484f21","body":"sha256:d7f1f5be13638542759bff130613eb8d7286758d0ddb1eb4db441fad73b8d5c1"}
func overlappingSealed(self *record.Record, all []*record.Record, paths []string) []*record.Record {
	var out []*record.Record
	for _, r := range all {
		if r == self || r.Status != "implemented" || r.SealedAtSHA == "" {
			continue
		}
		for _, p := range paths {
			ok, err := scope.InScope(r, p)
			if err == nil && ok {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-78885493","gen":"sha256:934f062048ab6606fc9d4f1ebcd3c98003ddc94c7da5ef9a0cc2af5ce29909b3","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/complete_run.go","name":"overlapMode"},"kwargs":"sha256:d174aec88e34fc54516e0c0135574d4cbddab34ad97c5095dc0f780f22e1523f","body":"sha256:09a58070365ffc9e283294b3ffded025799c67c39a09397492a17c60c3028ddc"}
func overlapMode(mode string) string {
	switch mode {
	case "warn":
		return "warn"
	case "off":
		return "off"
	default:
		return "block"
	}
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-8319b8da","gen":"sha256:53a0e3be2ddee01e956071b3af95d522c3f76b4c32aa357e2f3fe8c323d92644","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/complete_run.go","name":"runComplete"},"kwargs":"sha256:661d1d5db60affb49e666b6a2407b9fd322ac384bcc9343570aba2ff97f87c55","body":"sha256:45bc29059d611b213c085576e169eb9d80f68b944d3128b33083332dc22454d5"}
func runComplete(out io.Writer, cmd *cobra.Command, args []string) error {
	r, err := openRepo(cmd)
	if err != nil {
		return err
	}
	recordID, _ := cmd.Flags().GetString("record")
	withChildren, _ := cmd.Flags().GetString("with-children")
	force, _ := cmd.Flags().GetBool("force")

	ids := make([]string, 0, len(args)+1)
	ids = append(ids, args...)
	if recordID != "" {
		ids = append(ids, recordID)
	}
	if len(ids) == 0 && withChildren == "" {
		return errors.New("required flag(s) \"record\" not set")
	}

	return runCompleteBatch(out, r, ids, withChildren, force)
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-c193317d","gen":"sha256:8882427faa15ca9de0494d48a7e90cbf7eea990413cbb9472946d8404f243813","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/complete_run.go","name":"recordList"},"kwargs":"sha256:e74f8eabe12d60b69de2ea5da8649f3a49ba47a3e037bac284f9d0e785d46e63","body":"sha256:d55700c77ae0415a9904e408bff0cc0b3601307a2c73998d38c4fef2ea2038d8"}
func recordList(records []*record.Record) string {
	s := ""
	for _, r := range records {
		s += "    \u00b7 " + r.ID + " \u2014 " + r.Title + "\n"
	}
	return s
}

// /sedum:setFunction
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-ecfaee96","gen":"sha256:60bd7ba6a31ce393cf9afe05650060ee7cb7d601daaea7e0456ae47e0b042c0f","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/complete_run.go","name":"filesInCommits"},"kwargs":"sha256:44a7f8b00b265a098a49460652843858ddd18d9cac50d61e9a5151634cd4269a","body":"sha256:ade36c997a377b6ad549fb80676be5a61452bb763365d711f4ed03ccb22e75e3"}
func filesInCommits(r *repo, commits []string) []string {
	seen := map[string]bool{}
	var paths []string
	for _, c := range commits {
		out, err := r.git("show", "--name-only", "--format=", c)
		if err != nil {
			continue
		}
		start := 0
		for i := 0; i <= len(out); i++ {
			if i == len(out) || out[i] == '\n' {
				p := out[start:i]
				start = i + 1
				lo, hi := 0, len(p)
				for lo < hi && (p[lo] == ' ' || p[lo] == '\t' || p[lo] == '\r') {
					lo++
				}
				for hi > lo && (p[hi-1] == ' ' || p[hi-1] == '\t' || p[hi-1] == '\r') {
					hi--
				}
				p = p[lo:hi]
				if p == "" || seen[p] {
					continue
				}
				seen[p] = true
				paths = append(paths, p)
			}
		}
	}
	for i := 1; i < len(paths); i++ {
		for j := i; j > 0 && paths[j] < paths[j-1]; j-- {
			paths[j], paths[j-1] = paths[j-1], paths[j]
		}
	}
	return paths
}

// /sedum:setFunction
