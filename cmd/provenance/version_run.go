package main

// sedum:anchor:imports
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-63832a8f","gen":"sha256:5c416ddc0cf27c422fe5d51850a71d3ec4c32c0dc4ea5742619fd1d3d7961014","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/version_run.go","path":"encoding/json"},"kwargs":"sha256:0197d4085b57179e0740555c2275a2ee249ac599684a138ae8ef9c98c49ac92c","body":"sha256:872d7c3e9dee608e79a7f8ef57930d24b5e30f2a57d891a52549179ace45946a"}
import "encoding/json"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-63832a8f","gen":"sha256:5c416ddc0cf27c422fe5d51850a71d3ec4c32c0dc4ea5742619fd1d3d7961014","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/version_run.go","path":"fmt"},"kwargs":"sha256:94fd049e07c446ed6f6630b760f417bbd7172111502a1bea744dc199202e0abc","body":"sha256:bcbac51883cbf8064e9196b371cb880cee429866652447ad557533d817857609"}
import "fmt"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-63832a8f","gen":"sha256:5c416ddc0cf27c422fe5d51850a71d3ec4c32c0dc4ea5742619fd1d3d7961014","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/version_run.go","path":"io"},"kwargs":"sha256:062d68a39042102834fdc6381e5619befe2565bdb1bd2daf8e0fdd13d21cf8ec","body":"sha256:ef8e8abf4ef5ee40a19dc85b49bf09c5df1fe32abfe834e0ab4c2175baf80ddf"}
import "io"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-63832a8f","gen":"sha256:5c416ddc0cf27c422fe5d51850a71d3ec4c32c0dc4ea5742619fd1d3d7961014","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/version_run.go","path":"strings"},"kwargs":"sha256:537a088e41c2c542c509afa60c952ed68958a245abc97d817f6a03ebb2ed4c78","body":"sha256:a9af3c0bc4bf9342df9d7e89a324523fdba7941a9ca4190270e68ff3c4a25ea6"}
import "strings"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-63832a8f","gen":"sha256:5c416ddc0cf27c422fe5d51850a71d3ec4c32c0dc4ea5742619fd1d3d7961014","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/version_run.go","path":"github.com/spf13/cobra"},"kwargs":"sha256:ea20b171c56342d942c58dd5f27810186e802979b0f2453489a0bb0bd962fbc9","body":"sha256:f361c02d0f8e1999cf3fb715393e16310eeec9debd5aaa13936af7617e2b46aa"}
import "github.com/spf13/cobra"

// /sedum:addImport
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-63832a8f","gen":"sha256:5c416ddc0cf27c422fe5d51850a71d3ec4c32c0dc4ea5742619fd1d3d7961014","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"cmd/provenance/version_run.go","path":"github.com/livecodelife/provenance/version"},"kwargs":"sha256:179f2e0ab05d406f5f245870033b8ced33455222644f1d6ffc39aba45b93fe37","body":"sha256:4e7c63ee372e1974951764cd1d475c3b4a32cabd87143982ff3cc1812195ce5e"}
import "github.com/livecodelife/provenance/version"

// /sedum:addImport

// sedum:anchor:decls
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-63832a8f","gen":"sha256:5c416ddc0cf27c422fe5d51850a71d3ec4c32c0dc4ea5742619fd1d3d7961014","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"cmd/provenance/version_run.go","name":"runVersion"},"kwargs":"sha256:413f7174965b248e8cc7ac29dd07bfff967709931cffcb35691a57b370d73364","body":"sha256:f72f01474a646e3bed65b42a4f991904b2cf10620f63d6c257eab0887c9cb02f"}
func runVersion(out io.Writer, cmd *cobra.Command, args []string) error {
	build, err := cmd.Flags().GetBool("build")
	if err != nil {
		return err
	}
	asJSON, err := cmd.Flags().GetBool("json")
	if err != nil {
		return err
	}
	if !build && !asJSON {
		_, err := fmt.Fprintln(out, version.Version)
		return err
	}
	commit, date := version.BuildID()
	if asJSON {
		data, err := json.Marshal(struct {
			Version string `json:"version"`
			Commit  string `json:"commit"`
			Date    string `json:"date"`
		}{version.Version, commit, date})
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s\n", data)
		return err
	}
	base := strings.TrimSuffix(commit, "-dirty")
	abbrev := commit
	if len(base) > 12 {
		base = base[:12]
	}
	if strings.HasSuffix(commit, "-dirty") {
		abbrev = base + "-dirty"
	} else {
		abbrev = base
	}
	_, err = fmt.Fprintf(out, "%s\nbuild %s %s\n", version.Version, abbrev, date)
	return err
}

// /sedum:setFunction
