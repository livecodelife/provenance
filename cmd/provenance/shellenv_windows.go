package main

import "github.com/livecodelife/provenance/shellenv"

// On Windows, spec commands, the pre_push_command and shared-repo syncs run
// through `sh -c`. Put Git for Windows' sh on PATH before any command runs, so
// they behave as they do inside a git hook (see package shellenv).
func init() {
	shellenv.Ensure()
}
