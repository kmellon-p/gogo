// Package tokenmeter reads local Codex CLI and Claude Code token counts.
package tokenmeter

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

type logCursor struct {
	eventTime time.Time
	offset    int64
	ignored   bool
	last      int64
}

// Usage holds cumulative token counts since the meter started.
type Usage struct {
	Codex, Claude int64
}

// Meter tracks one local session window. Call Poll from a single goroutine.
type Meter struct {
	start                 time.Time
	codexRoot, claudeRoot string
	files                 map[string]*logCursor
	responses             map[[2]string]int64
	totals                Usage
}

// New starts a meter at the current time using CODEX_HOME and CLAUDE_CONFIG_DIR.
// The defaults are ~/.codex and ~/.claude.
func New() *Meter {
	user, _ := os.UserHomeDir()
	codex := os.Getenv("CODEX_HOME")
	if codex == "" {
		codex = filepath.Join(user, ".codex")
	}
	claude := os.Getenv("CLAUDE_CONFIG_DIR")
	if claude == "" {
		claude = filepath.Join(user, ".claude")
	}
	return &Meter{
		start:      time.Now(),
		codexRoot:  filepath.Join(codex, "sessions"),
		claudeRoot: filepath.Join(claude, "projects"),
		files:      make(map[string]*logCursor),
		responses:  make(map[[2]string]int64),
	}
}

// Poll reads new complete JSONL records and returns cumulative counts.
// Missing or unreadable logs are skipped.
func (m *Meter) Poll() Usage {
	m.scan(m.codexRoot, m.codexEvent)
	m.scan(m.claudeRoot, m.claudeEvent)
	return m.totals
}

func (m *Meter) scan(root string, consume func(*logCursor, []byte)) {
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".jsonl" {
			return nil
		}
		info, err := d.Info()
		if err != nil || info.ModTime().Before(m.start) {
			return nil
		}
		c := m.files[path]
		if c == nil {
			c = &logCursor{}
			m.files[path] = c
		}
		if c.ignored || info.Size() <= c.offset {
			return nil
		}
		readEvents(path, c, consume)
		return nil
	})
}

func readEvents(path string, c *logCursor, consume func(*logCursor, []byte)) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	if _, err = f.Seek(c.offset, 0); err != nil {
		return
	}
	reader := bufio.NewReader(f)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			break
		}
		consume(c, line)
		c.offset += int64(len(line))
		if c.ignored {
			break
		}
	}
}
func (m *Meter) codexEvent(c *logCursor, line []byte) {
	first := c.offset == 0
	if !first && !bytes.Contains(line, []byte("token_count")) {
		return
	}
	var event struct {
		Timestamp time.Time
		Type      string
		Payload   struct {
			Originator string
			Source     json.RawMessage
			Type       string
			Info       struct {
				Usage struct {
					Total int64 `json:"total_tokens"`
				} `json:"total_token_usage"`
			}
		}
	}
	if json.Unmarshal(line, &event) != nil {
		if first {
			c.ignored = true
		}
		return
	}
	p := event.Payload
	// Codex TUI can report "vscode" when using the shared app server.
	if first {
		cli := p.Originator == "codex-tui" || string(p.Source) == `"cli"` || string(p.Source) == `"exec"`
		c.ignored = event.Type != "session_meta" || !cli
		return
	}

	if event.Type != "event_msg" || p.Type != "token_count" || p.Info.Usage.Total <= 0 {
		return
	}
	current := p.Info.Usage.Total
	if !event.Timestamp.Before(m.start) && current > c.last {
		c.eventTime = event.Timestamp
		m.totals.Codex += current - c.last
	}
	c.last = current
}

func (m *Meter) claudeEvent(c *logCursor, line []byte) {
	if !bytes.Contains(line, []byte(`"usage"`)) {
		return
	}
	var event struct {
		Timestamp                   time.Time
		Type, Entrypoint, RequestID string
		Message                     struct {
			ID    string
			Usage struct {
				Input  int64 `json:"input_tokens"`
				Output int64 `json:"output_tokens"`
				Write  int64 `json:"cache_creation_input_tokens"`
				Read   int64 `json:"cache_read_input_tokens"`
			}
		}
	}
	if json.Unmarshal(line, &event) != nil || event.Type != "assistant" || event.Entrypoint != "cli" || event.Message.ID == "" || event.Timestamp.IsZero() {
		return
	}
	u := event.Message.Usage
	total := u.Input + u.Output + u.Write + u.Read
	// Multiple content blocks and sidechain copies can share one API response.
	key := [2]string{event.Message.ID, event.RequestID}
	previous := m.responses[key]
	if total <= previous {
		return
	}
	m.responses[key] = total
	if !event.Timestamp.Before(m.start) {
		c.eventTime = event.Timestamp
		m.totals.Claude += total - previous
	}
}
