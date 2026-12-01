package version

// sedum:anchor:imports
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-663c5fd8","gen":"sha256:daba186f74e64812a0b96fb1873d984fa568ce10c78c2f84c0e9788e65bc55ac","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"version/build.go","path":"runtime/debug"},"kwargs":"sha256:c4ed9069801df7c31c557fc5e37f7184f01c74b38c527282b6a43d451b742ced","body":"sha256:5a6c5867ad8f454474eb1762fee676a079872dea227d64156a8d659ac0eb939a"}
import "runtime/debug"

// /sedum:addImport

// sedum:anchor:decls
// sedum:setVar {"v":2,"tier":"owned","record":"prov-2026-01a9953e","gen":"sha256:95b4378d2fe697af235ee9494be81ab732af3384b29044013ee35d37435cde06","pkg":"sha256:c7b9d9ac1655e8211b8b2ca8c49cf34b8d510d8d823d4f5eb60ec7e1018aa2eb","id":{"file":"version/build.go","name":"Commit"},"kwargs":"sha256:a098c3ed970a64f441868167ffa3c7cdcb553e18352c518dfd8a9956efd639ef","body":"sha256:d2f834f994083112ff95d475394b25f87220f9ea57ac974872f12b8e4a9fd6c9"}
var (
	// Commit holds the build's commit hash and is empty by default.
	Commit string = ""

	// Date holds the build's date and is empty by default.
	Date string = ""
)

// /sedum:setVar
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-663c5fd8","gen":"sha256:daba186f74e64812a0b96fb1873d984fa568ce10c78c2f84c0e9788e65bc55ac","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"version/build.go","name":"BuildID"},"kwargs":"sha256:77b4212479bedca3b8a7d26e571350321300ea7de5c1753cc2f03a0bb6903281","body":"sha256:283bbea7b8a2ada91d4a614d2af07c4b0d092d2df60cf085486c271c644a3708"}
func BuildID() (string, string) {
	commit, date := "unknown", "unknown"
	if Commit != "" {
		commit = Commit
	}
	if Date != "" {
		date = Date
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return commit, date
	}
	var revision, modified, buildTime string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value
		case "vcs.time":
			buildTime = s.Value
		}
	}
	if Commit == "" && revision != "" {
		commit = revision
		if modified == "true" {
			commit += "-dirty"
		}
	}
	if Date == "" && buildTime != "" {
		date = buildTime
	}
	return commit, date
}

// /sedum:setFunction
