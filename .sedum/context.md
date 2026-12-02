# Context for sedum grow (the cmd/provenance CLI and the record package)

Pass with: sedum-haiku grow --generators generators --records provenance --prompt-file .sedum/context.md --only <id>
Advisory only: behaviour belongs in the record. Editing this file does not regenerate anything.

Conventions: cmd/provenance (package main)
- Package main, cmd/provenance. Every run function is func run<Cmd>(out io.Writer, cmd *cobra.Command, args []string) error and prints through out, never os.Stdout. User-facing errors go through r.fail(format, args...), then return an error.
- Each import is its own addImport. Write exactly `_, skip := ...` when a binding would otherwise be unused.
- Generated Go is gofmt-clean and calls only helpers listed here or in the record.

Helpers that exist in package main (call, do not redefine)
- openRepo(cmd *cobra.Command) (*repo, error); repo has Root string, Config config, Store *record.FilesStore.
- (r *repo) resolve(id string) (*record.Record, *record.Document, error) prints its own message.
- (r *repo) recordPath(id) string and versionsDir(id) string (relative to r.Root); const manifestPath; (r *repo) writeManifest() error; author() string; fail(format string, args ...any).
- (r *repo) git(args ...string) (string, error); commit(message string, paths ...string) error; unstage(paths ...string).
- snapshotFiles(paths ...string) []fileState; restoreFiles(states []fileState); tag(id string, version int) string gives "[<id>@<version>]".
- recordArg(cmd, args) (string, error) takes the id from --record or the first argument.

Record library (github.com/livecodelife/provenance/record)
- Record fields ID, Schema, Status, Version, Title, Intent, Constraints, AffectedScope, ForbiddenScope, Reason, ReasonKind, SealedAtSHA, AssociatedSpecs, Implements, ImplementsVersion.
- (*Record).ContentHash(specs SpecResolver) (string, []string); (*FilesStore).Specs(), .Versions(id), .Snapshot(id, v), .Save(r, doc), .Load(id), .List().
- record.Commit(s Store, r *Record, doc *Document, b Bump{Reason, ReasonKind, Author string}) (*Snapshot, error).

Conventions: record package
- Package record (module github.com/livecodelife/provenance). Generated Go is gofmt-clean and calls only helpers listed here or in the record.
- Canonical encoding is docs/HASHING.md section 5: bytes are written to a *bytes.Buffer; no encoding/json.
- Each import is its own addImport. Write exactly `_, skip := ...` when a binding would otherwise be unused.

Helpers that exist in package record (call, do not redefine)
- writeCanonical(b *bytes.Buffer, v any): the encoder switch in hash.go. Its default case panics "record: non-canonical value type".
- writeString(b *bytes.Buffer, s string): a JSON string with only the section 5 escapes.
- Canonical(v any) string; hashBytes(data []byte) string.

Imports (complete_multi_run.go and every file shared by several records)
- Exactly one record in a file owns its imports and selects addImport for them. Every other record in that file says it adds no imports: select NO addImport action for it, even if its function uses a package. Select only the one setFunction (or declaration) the record describes.
- A record that owns a type selects only that type's declaration; a record for a function selects only that function.

Command wiring records (cmd/provenance/*_cmd.go)
- A wiring record selects ALL of: describeCommand (use and short), setRun (the RunE that calls the run function with the command's output writer, the command and args), setArgs, and one addFlag per flag. Omitting describeCommand or setRun removes the command's name or behaviour.

Spec-runner types (run_specs_run.go)
- type specResults map[string]bool: always passed BY VALUE (parameter type specResults, never *specResults); nil is allowed; read with v, ok := cache[key]; write with cache[key] = result only when cache != nil.
- type specOutcome struct { Path string; Status string } and nothing else: outcomes are specOutcome{Path: spec.Path, Status: "passed"}.
- record.AssociatedSpec has string fields Path, Type, RunCommand.
