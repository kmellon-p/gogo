package tokenmeter

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCLIFuel(t *testing.T) {
	root := t.TempDir()
	t.Setenv("CODEX_HOME", root)
	t.Setenv("CLAUDE_CONFIG_DIR", root)
	m := New()
	m.start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	write := func(dir, name, data string) {
		t.Helper()
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".jsonl"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	codex := `{"type":"session_meta","payload":{"source":"cli"}}
{"timestamp":"2025-12-31T23:59:00Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"total_tokens":90}}}}
{"timestamp":"2026-01-01T00:01:00Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"total_tokens":120}}}}
`
	claude := `{"timestamp":"2026-01-01T00:01:00Z","type":"assistant","entrypoint":"cli","requestId":"req","message":{"id":"msg","usage":{"input_tokens":4,"output_tokens":3,"cache_creation_input_tokens":5,"cache_read_input_tokens":9}}}`
	write(m.codexRoot, "cli", codex)
	write(m.codexRoot, "desktop", strings.Replace(codex, `"source":"cli"`, `"source":"vscode","originator":"Codex Desktop"`, 1))
	write(m.codexRoot, "tui", strings.Replace(codex, `"source":"cli"`, `"source":"vscode","originator":"codex-tui"`, 1))
	write(m.claudeRoot, "cli", claude+"\n"+claude+"\n")
	write(m.claudeRoot, "sdk", strings.NewReplacer("cli", "sdk-cli", "msg", "sdk").Replace(claude)+"\n")
	write(m.claudeRoot, "prior", strings.NewReplacer("2026", "2025", "msg", "prior").Replace(claude)+"\n")
	next := strings.Replace(claude, "msg", "next", 1)
	write(m.claudeRoot, "partial", next)
	for range 2 {
		if got := m.Poll(); got != (Usage{60, 21}) {
			t.Fatal(got)
		}
	}
	write(m.claudeRoot, "partial", next+"\n")
	if got := m.Poll(); got != (Usage{60, 42}) {
		t.Fatal(got)
	}
}

func TestHistoryReplay(t *testing.T) {
	root := t.TempDir()
	log := `{"type":"session_meta","payload":{"originator":"codex-tui","source":"vscode"}}
{"timestamp":"2026-01-01T00:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"total_tokens":10}}}}
{"timestamp":"2026-01-01T03:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"total_tokens":40}}}}
{"timestamp":"2026-01-01T03:00:09Z","type":"event_msg","payload":{"type":"token_count","info":{"total_token_usage":{"total_tokens":60}}}}
`
	if err := os.WriteFile(filepath.Join(root, "cli.jsonl"), []byte(log), 0600); err != nil {
		t.Fatal(err)
	}
	events := history(root, true, time.Date(2026, 1, 1, 4, 0, 0, 0, time.UTC))
	if len(events) != 2 || events[0].Tokens != 30 || events[1].Tokens != 20 || events[1].At.Sub(events[0].At) != 9*time.Second {
		t.Fatal(events)
	}
}
