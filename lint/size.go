package lint

// sedum:anchor:imports
// sedum:addImport {"v":2,"tier":"owned","record":"prov-2026-8933a3df","gen":"sha256:eab45dbe7a42caecf7831adfdde7bf81007937eca93790d2c1cd0045ab79c794","pkg":"sha256:d6a9443c14d82b7bdf19bb96637f957fd44ad9bfbe8f167c97e6f7699c8b830f","id":{"file":"lint/size.go","path":"github.com/livecodelife/provenance/record"},"kwargs":"sha256:23ac9c2d6a6c74ba04bd0a8b53c5cd8b45e53e427f5a2b8013a72ce4891a1a85","body":"sha256:acbf8628061291d11aa39e9ea64ecc91095a117057cfe6f1958ef2c437fac003"}
import "github.com/livecodelife/provenance/record"

// /sedum:addImport

// sedum:anchor:decls
// sedum:setMethod {"v":2,"tier":"owned","record":"prov-2026-4165209f","gen":"sha256:29c0ff6c569832eff00730cea86211d58c4c55ea8104f6aade12dcc0cdde74d2","pkg":"sha256:8ea07fc52bbc260836983438ef08ad02746b86a1028c8b1a51b60eeb7b83cc2b","id":{"file":"lint/size.go","name":"bodyRules","receiver":"linter"},"kwargs":"sha256:ea86f4b09342c0c5ed8278d505ddde5728c419b810081546cf450e9ba50d41db","body":"sha256:7f46b23f3f14422112f75ade3e8240c30b6e8e543b65181bc555b026d80971e4"}
func (l *linter) bodyRules(r *record.Record) {
	size := recordBodySize(r)
	l.bodyLimit(r, size)
	l.bodyGrowth(r, size)
}

// /sedum:setMethod
// sedum:setFunction {"v":2,"tier":"owned","record":"prov-2026-8933a3df","gen":"sha256:eab45dbe7a42caecf7831adfdde7bf81007937eca93790d2c1cd0045ab79c794","pkg":"sha256:6589611adfb6618a7920e43f951a79901428192ea95c1084fde9f222aecd9537","id":{"file":"lint/size.go","name":"recordBodySize"},"kwargs":"sha256:8dca7e8a236257b7a805147abd748989a9fc775499dc3b40ef64553e2bc53dbf","body":"sha256:ea770463e49e80764856e78ce8c7a7fd56d5770e9d17edfe10821ef8e856dac8"}
func recordBodySize(r *record.Record) int {
	return len(record.GenCanonical(r.GenInput()))
}

// /sedum:setFunction
// sedum:setMethod {"v":2,"tier":"owned","record":"prov-2026-895aea34","gen":"sha256:df849e85e186e3ffc237e3c1566a9096e5f7967a18f8a63931c27d0f8f894aa6","pkg":"sha256:8ea07fc52bbc260836983438ef08ad02746b86a1028c8b1a51b60eeb7b83cc2b","id":{"file":"lint/size.go","name":"bodyGrowth","receiver":"linter"},"kwargs":"sha256:066385ffab64737c96ff2f5ebd8cb71b12a0893cd1d178e8e3ed131f11763d0c","body":"sha256:1c0f8a98434e2815486bdd4c25fc22a13fd49f264fd03775628794b47db944de"}
func (l *linter) bodyGrowth(r *record.Record, size int) {
	pct := l.opts.GrowthWarnPercent
	if pct <= 0 {
		return
	}
	if l.remote[r.ID] {
		return
	}
	if r.Schema != 2 {
		return
	}
	if r.Status != record.StatusDraft && r.Status != record.StatusOpen {
		return
	}
	if r.Version <= 1 {
		return
	}
	snap, err := l.store.Snapshot(r.ID, r.Version-1)
	if err != nil {
		return
	}
	if snap.Content == nil {
		return
	}
	prev := recordBodySize(snap.Content)
	if size*100 <= prev*(100+pct) {
		return
	}
	l.add(RuleBodyGrowth, r, "body", SeverityWarning, "Record %s body grew from %d bytes at version %d to %d bytes, more than %d%%. Consider splitting it into smaller records.", r.ID, prev, r.Version-1, size, pct)
}

// /sedum:setMethod
// sedum:setMethod {"v":2,"tier":"owned","record":"prov-2026-8e5bbfc2","gen":"sha256:072fcfe1a11d6c8a0eeecf9e1dc1b00d44b5d673c314e2d4e1140dd9e2117d29","pkg":"sha256:8ea07fc52bbc260836983438ef08ad02746b86a1028c8b1a51b60eeb7b83cc2b","id":{"file":"lint/size.go","name":"bodyLimit","receiver":"linter"},"kwargs":"sha256:2955bd6b21a7e1fca08f7a040a45610be986cb3e0f09ca9de3f5923cc347e148","body":"sha256:c8a682917976d64bb8659b599b62bed0f6e5431ec08bf72bac2b1b52142dbd27"}
func (l *linter) bodyLimit(r *record.Record, size int) {
	limit := l.opts.MaxBodyBytes
	if limit == 0 {
		limit = DefaultMaxBodyBytes
	}
	if limit < 0 {
		return
	}
	if l.remote[r.ID] {
		return
	}
	if size <= limit {
		return
	}
	var sev Severity
	switch r.Status {
	case record.StatusDraft, record.StatusOpen:
		sev = SeverityError
	case record.StatusImplemented, record.StatusSuperseded:
		sev = SeverityWarning
	default:
		return
	}
	l.add(RuleBodySize, r, "body", sev, "Record %s body is %d bytes, over the limit of %d bytes. Split it into smaller records.", r.ID, size, limit)
}

// /sedum:setMethod
// sedum:setConst {"v":2,"tier":"owned","record":"prov-2026-a69fab85","gen":"sha256:dfaef6eb02a3997965033c9ed8980ce71ad3aabab05eac983d769a77fcf03caf","pkg":"sha256:51be1c18998d63cc558c253e211a6bd188d96cb251dad68c6ea88e03c2d5cc4c","id":{"file":"lint/size.go","name":"RuleBodySize"},"kwargs":"sha256:5f98f889ed00d7b1f356ab68db8a0bf22d3a80235d80d917465faa214a83ba3a","body":"sha256:791138e1056c60f9a04bf47211045e2c896a98657b15fc95c73d6b32d651582b"}
const (
	RuleBodySize        = "PROV035"
	RuleBodyGrowth      = "PROV036"
	DefaultMaxBodyBytes = 16384
)

// /sedum:setConst
