package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Claude Code on Windows runs the plugin hooks in Git Bash but hands them
// Windows paths (C:\...). The PreToolUse hook must still ask provenance about
// the repository-relative, "/"-separated path, and keep one flat dedup marker
// per file.
func TestPluginPreEditHookTakesWindowsPaths(t *testing.T) {
	if _, err := exec.LookPath("jq"); err != nil {
		t.Skip("jq not installed")
	}
	root, cfg := v2Repo(t, false, nil)
	mustRun(t, "-c", cfg, "install-plugin")

	args := filepath.Join(root, "next-args")
	doc, _ := json.Marshal(map[string]any{"actions": []map[string]string{{"kind": "create", "reason": "no record", "command": "provenance create"}}})
	writeFile(t, filepath.Join(root, "next.json"), string(doc))
	fake := filepath.Join(root, "fake-provenance")
	writeFile(t, fake, "#!/bin/sh\necho \"$@\" > \""+args+"\"\ncat \""+filepath.Join(root, "next.json")+"\"\n")
	if err := os.Chmod(fake, 0o755); err != nil {
		t.Fatal(err)
	}
	data := t.TempDir()
	in, _ := json.Marshal(map[string]any{
		"session_id": "s1",
		// The hook cannot cd to C:\work\repo here; it stays in root, which
		// holds the config, as Git Bash would after cd "C:/work/repo".
		"cwd":        `C:\work\repo`,
		"tool_input": map[string]string{"file_path": `C:\work\repo\src\a.go`},
	})
	hook := filepath.Join(root, ".claude", "plugins", "provenance", "hooks", "pre-edit.sh")
	runHook := func() string {
		// Windows cannot start a .sh file itself; Claude Code runs these bash hooks with bash.
		c := exec.Command("bash", hook)
		c.Dir = root
		c.Env = append(os.Environ(), "PROVENANCE="+fake, "CLAUDE_PLUGIN_DATA="+data)
		c.Stdin = strings.NewReader(string(in))
		out, err := c.Output()
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}

	out := runHook()
	got, _ := os.ReadFile(args)
	if strings.TrimSpace(string(got)) != "next --files src/a.go --json" {
		t.Fatalf("provenance was asked %q, want the relative path src/a.go", got)
	}
	if !strings.Contains(out, "before editing src/a.go") {
		t.Fatalf("hook output %q does not name src/a.go", out)
	}
	markers, _ := filepath.Glob(filepath.Join(data, "provenance-plugin", "s1", "*"))
	if len(markers) != 1 || filepath.Base(markers[0]) != "C__work_repo_src_a.go" {
		t.Fatalf("dedup markers = %q, want one flat C__work_repo_src_a.go", markers)
	}
	if again := runHook(); again != "" {
		t.Fatalf("second edit of the same file spoke again: %q", again)
	}
}

// The plugin's own .gitattributes keeps its shell hooks LF in a Windows
// checkout (core.autocrlf), where bash cannot run a CRLF script.
func TestPluginKeepsHookScriptsLF(t *testing.T) {
	root, cfg := v2Repo(t, false, nil)
	mustRun(t, "-c", cfg, "install-plugin")
	attrs, err := os.ReadFile(filepath.Join(root, ".claude", "plugins", "provenance", ".gitattributes"))
	if err != nil || !strings.Contains(string(attrs), "*.sh text eol=lf") {
		t.Fatalf("installed plugin has no .gitattributes keeping *.sh LF (%v): %q", err, attrs)
	}
	hooks, _ := filepath.Glob(filepath.Join(root, ".claude", "plugins", "provenance", "hooks", "*.sh"))
	if len(hooks) == 0 {
		t.Fatal("no hook scripts installed")
	}
	for _, h := range hooks {
		b, _ := os.ReadFile(h)
		if strings.Contains(string(b), "\r") {
			t.Errorf("%s holds a carriage return", h)
		}
	}
}
