package game

import (
	"math"
	"time"

	"github.com/kmellon-p/gogo/tokenmeter"
)

type replay struct {
	events []tokenmeter.Event
	start  time.Time
}

func (r *replay) advance(c *car, elapsed time.Duration) {
	c.pulse *= math.Exp(-frame.Seconds() / 12)
	if len(r.events) == 0 {
		return
	}
	if r.start.IsZero() {
		r.start = r.events[0].At
	}
	for len(r.events) > 0 && r.events[0].At.Sub(r.start) <= elapsed {
		// Bursts raise the pace briefly, even when the tank is already full.
		c.pulse = min(32, c.pulse+5*math.Log10(1+float64(r.events[0].Tokens)))
		c.control(input{Tokens: c.Tokens + r.events[0].Tokens})
		r.events = r.events[1:]
	}
}
