package game

import (
	"strings"
	"testing"

	"github.com/kmellon-p/gogo/tokenmeter"
)

func TestFuelBanner(t *testing.T) {
	for _, size := range [][2]int{{56, 20}, {90, 50}} {
		msg := packet{ID: 1, Race: state{Left: 300, Cars: []car{{ID: 1, Fuel: 200}}}}
		check := func(expected string) {
			out := draw(msg, size[0], size[1], 0, "SOLO", tokenmeter.Usage{})
			if !strings.Contains(out, expected) || (expected == "" && strings.Contains(out, "GO VIBE")) {
				t.Fatal(size, expected)
			}
		}
		msg.Race.step(frame.Seconds())
		check("LOW FUEL   >>   GO VIBE!")
		msg.Race.Cars[0].Fuel = 0
		for range 101 {
			msg.Race.step(frame.Seconds())
		}
		check("")
		msg.ID = 0
		check("")
		msg.ID = 1
		msg.Race.Cars[0].control(input{Tokens: 50000})
		msg.Race.step(frame.Seconds())
		check("")
		msg.Race.Cars[0].Fuel = 150
		msg.Race.step(frame.Seconds())
		check("")
	}
}
