package tokenmeter

import (
	"io/fs"
	"path/filepath"
	"sort"
	"time"
)

// Event is one observed token increase at a specific time.
type Event struct {
	At     time.Time
	Tokens int64
}

// History reads Claude and Codex events before this meter started, in that order.
// Each slice covers the last hour of the most recently modified usable log.
func (m *Meter) History() (claude, codex []Event) {
	return history(m.claudeRoot, false, m.start), history(m.codexRoot, true, m.start)
}

// Use the latest hour of one CLI log, preserving the gaps between responses.
func history(root string, codex bool, before time.Time) []Event {
	type logFile struct {
		path     string
		modified time.Time
	}
	var files []logFile
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() && filepath.Ext(path) == ".jsonl" {
			if info, err := d.Info(); err == nil {
				files = append(files, logFile{path, info.ModTime()})
			}
		}
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].modified.After(files[j].modified) })
	for _, file := range files {
		m := New()
		m.start = time.Time{}
		consume := m.claudeEvent
		if codex {
			consume = m.codexEvent
		}
		var events []Event
		readEvents(file.path, &logCursor{}, func(c *logCursor, line []byte) {
			prev := m.totals
			consume(c, line)
			if prev == m.totals || c.eventTime.IsZero() || !c.eventTime.Before(before) {
				return
			}
			delta := m.totals.Codex - prev.Codex + m.totals.Claude - prev.Claude
			events = append(events, Event{c.eventTime, delta})
		})
		if len(events) == 0 {
			continue
		}
		sort.SliceStable(events, func(i, j int) bool { return events[i].At.Before(events[j].At) })
		cutoff := events[len(events)-1].At.Add(-time.Hour)
		for events[0].At.Before(cutoff) {
			events = events[1:]
		}
		return events
	}
	return nil
}
