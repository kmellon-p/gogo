package game

import (
	"testing"
	"time"

	"github.com/kmellon-p/gogo/tokenmeter"
)

func TestReplayTiming(t *testing.T) {
	start := time.Now()
	r := replay{events: []tokenmeter.Event{{At: start, Tokens: 30}, {At: start.Add(9 * time.Second), Tokens: 20}}}
	c := car{Bot: true, Replay: true}
	r.advance(&c, 0)
	r.advance(&c, 8*time.Second)
	if c.Fuel != .3 || c.pulse <= 0 {
		t.Fatal(c)
	}
	r.advance(&c, 9*time.Second)
	r.advance(&c, time.Hour)
	if c.Fuel != .5 {
		t.Fatal(c)
	}
}
