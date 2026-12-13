package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/kmellon-p/gogo/tokenmeter"
)

type pixel struct {
	ch     byte
	fg, bg int
}
type canvas [][]pixel

func (c canvas) put(x, y int, ch byte, fg, bg int) {
	if y >= 0 && y < len(c) && x >= 0 && x < len(c[y]) {
		if bg < 0 {
			bg = c[y][x].bg
		}
		c[y][x] = pixel{ch, fg, bg}
	}
}
func (c canvas) label(x, y int, s string, color int) {
	for i, b := range []byte(s) {
		if b >= 32 && b <= 126 {
			c.put(x+i, y, b, color, -1)
		}
	}
}
func (c canvas) print() string {
	var out strings.Builder
	out.WriteString("\033[H")
	last := pixel{}
	for y, row := range c {
		if y != 0 {
			fmt.Fprintf(&out, "\033[%d;1H", y+1)
		}
		for _, p := range row {
			if p.fg != last.fg || p.bg != last.bg {
				fmt.Fprintf(&out, "\033[38;5;%d;48;5;%dm", p.fg, p.bg)
			}
			out.WriteByte(p.ch)
			last = p
		}
	}
	out.WriteString("\033[H")
	return out.String()
}
func paint(id int) int { return []int{203, 51, 226, 213, 118, 215, 147, 45}[uint(id-1)%8] }

type point struct{ x, y float64 }

var circuit = []point{{2, 6}, {10, 6}, {19, 6}, {21, 5}, {19, 4}, {9, 4}, {7, 3}, {9, 2}, {17, 2}, {19, 1}, {12, 0}, {5, 0}, {2, 1}, {1, 3}, {2, 6}}

func position(d float64) point {
	t := math.Mod(d/lapLength+10, 1) * float64(len(circuit)-1)
	i := int(t)
	a, b := circuit[i], circuit[i+1]
	return point{a.x + (b.x-a.x)*(t-float64(i)), a.y + (b.y-a.y)*(t-float64(i))}
}

// Smooth the signed change of heading across each corner. The road
// projection and tire forces share this same direction.
func corner(d float64) float64 {
	a, b, c := position(d-112), position(d), position(d+112)
	dx, dy := b.x-a.x, b.y-a.y
	ex, ey := c.x-b.x, c.y-b.y
	return math.Atan2(dx*ey-dy*ex, dx*ex+dy*ey) / 2
}

func roadAhead(d float64) float64 {
	return .52*corner(d) + .34*corner(d+55) + .14*corner(d+110)
}
func (c canvas) mountains(horizon int, curve float64, shake int) {
	w := len(c[0])
	for x := 0; x < w; x++ {
		u := float64(x-shake)/float64(w) + curve*.08
		far := .36 + .25*math.Abs(math.Sin(u*11)) + .07*math.Sin(44*u)
		near := .15 + .25*math.Abs(math.Cos(8*u)) + .05*math.Sin(61*u)
		for y := 2; y < horizon; y++ {
			alt := float64(horizon-y) / float64(horizon-2)
			bg := []int{173, 132, 96, 60, 54, 17}[min(5, int(alt*6))]
			ch := byte(' ')
			if (x*37+y*29)%107 == 0 {
				ch = '.'
			}
			if math.Hypot((u-.59)*float64(w)*.5, float64(y-3)) < 1.5 {
				bg = 230
			}
			if alt <= far {
				bg = 60
				ch = ' '
			}
			if alt <= near {
				bg = 17
			}
			if alt <= .2 && (x+shake)%4 == 0 {
				ch = '^'
				bg = 234
			}
			c.put(x, y, ch, 245, bg)
		}
	}
}

func draw(msg packet, w, h, cam int, banner string, local tokenmeter.Usage) string {
	if w < 56 || h < 20 {
		return "\033[H\033[2JGOGO  /  Resize to 56 x 20  /  Q quit"
	}
	w = min(w, 200)
	h = min(h, 70)
	c := make(canvas, h)
	for y := range c {
		c[y] = make([]pixel, w)
		for x := range c[y] {
			c.put(x, y, ' ', 255, 233)
		}
	}
	s := msg.Race
	if len(s.Cars) == 0 {
		return c.print()
	}
	driver := s.Cars[cam%len(s.Cars)]
	for _, v := range s.Cars {
		if v.ID == msg.ID {
			driver = v
		}
	}
	color := paint(driver.ID)
	c.label(2, 0, "GOGO  //  RIDGE PASS", 203)
	c.label(24, 0, banner, 251)
	c.label(w-10, 0, fmt.Sprintf("%02d:%02d:%02d", s.Left/3600, s.Left/60%60, s.Left%60), 226)
	if s.Lobby && s.Lights == 0 {
		c.lobby(msg)
		return c.print()
	}
	if s.Left == 0 {
		c.label(w/2-10, 4, "# # # FINISH # # #", 226)
		rank := 0
		previous := -1
		for i, v := range s.results() {
			if v.Laps != previous {
				rank = i + 1
				previous = v.Laps
			}
			c.label(w/2-17, 6+i, fmt.Sprintf("%d   %-12s  %8d LAPS", rank, v.Name, v.Laps), paint(v.ID))
		}
		c.label(w/2-16, h-4, "Most completed laps wins.", 245)
		c.label(2, h-1, "Q  EXIT", 255)
		return c.print()
	}
	horizon := max(7, h/3)
	if len(s.Cars) > 5 {
		horizon = max(horizon, 10)
	}
	bottom := h - 4
	warnFuel := msg.ID != 0 && driver.FuelAlert > 0
	if warnFuel {
		bottom--
	}
	roadH := float64(bottom - horizon)
	curve := corner(driver.Distance)
	look := roadAhead(driver.Distance)
	camera := .075*driver.X - .045*driver.Drift
	shake := 0
	if driver.Impact > 0 {
		shake = int(6 * driver.Impact * math.Sin(driver.Impact*62))
	}
	c.mountains(horizon, look, shake)
	center := func(t float64) int {
		arc := (1 - t) * (1 - t) * (.38*look + .12*t*curve)
		return shake + int(float64(w)*(.5+arc+(camera-.25*driver.X)*t))
	}
	for y := horizon; y <= bottom; y++ {
		t := float64(y-horizon) / roadH
		z := 14/(t+.065) - 14/1.065
		d := driver.Distance + z
		stripe := int(math.Floor(d/5)) & 1
		half := int(float64(w) * (.035 + .42*t))
		mid := center(t)
		for x := 0; x < w; x++ {
			dx := int(math.Abs(float64(x - mid)))
			bg := 234 + stripe
			ch := byte(' ')
			switch {
			case dx < half:
				bg = 235 + int(2*t)
				if math.Abs(gap(d, 0)) < 2.5 {
					bg = []int{232, 255}[(x/2+int(d+lapLength))&1]
				}
				if dx == half-1 {
					bg = 252
					ch = '/'
					if x > mid {
						ch = '\\'
					}
				}
				if dx == half-2 && stripe == 1 && t > .3 {
					bg = 244
				}
				if dx == 0 && stripe == 1 {
					ch = '|'
				}
			case dx <= half+int(t*3):
				bg = []int{214, 239}[stripe]
			case dx == half+3+int(t*6):
				bg = 246
			case dx > half+5 && stripe == 1 && dx%7 == 0:
				ch = '^'
			}
			fg := 245
			if bg == 252 {
				fg = 238
			}
			c.put(x, y, ch, fg, bg)
		}
	}
	// Reflectors follow the outside guardrail and sweep past the camera.
	for z := 10 - math.Mod(driver.Distance, 10); z < 90; z += 10 {
		t := 14/(z+14/1.065) - .065
		y := horizon + int(t*roadH)
		edge := int(float64(w)*(.035+.42*t)) + 3 + int(t*6)
		for _, side := range []int{-1, 1} {
			x := center(t) + edge*side
			c.put(x, y, ' ', 231, 253)
			c.put(x, y-1, ' ', 231, 208)
			if math.Abs(look) > .17 && float64(side)*look < 0 && t > .15 {
				sign := "<<"
				if look > 0 {
					sign = ">>"
				}
				for i := range sign {
					c.put(x+i, y-2, sign[i], 232, 220)
				}
			}
		}
	}
	cars := append([]car(nil), s.Cars...)
	sort.Slice(cars, func(i, j int) bool {
		return gap(driver.Distance, cars[i].Distance) > gap(driver.Distance, cars[j].Distance)
	})
	rear := 43.
	for _, v := range cars {
		d := gap(driver.Distance, v.Distance)
		if d <= -7 && math.Abs(driver.X-v.X) < blockWidth {
			rear = min(rear, -d)
		}
		if v.ID == driver.ID || d < -1 || d > 190 {
			continue
		}
		t := min(1., 14/(max(0., d)+14/1.065)-.065)
		x := center(t) + int(v.X*float64(w)*.25*t)
		y := horizon + int(t*roadH)
		c.vehicle(x, y, int(t*float64(w)*.25), v)
		name := v.Name
		if v.Block > 0 {
			name += " [BLOCK]"
		}
		c.label(x-len(name)/2, y-1-int(t*7), name, paint(v.ID))
	}
	carX := w/2 - shake + int(float64(w)*camera)
	c.vehicle(carX, bottom, min(w/3, int(roadH*2.4)), driver)
	if w >= 76 && horizon >= 9 {
		for y := 2; y < 10; y++ {
			for x := w - 25; x < w-1; x++ {
				c.put(x, y, ' ', 250, 234)
			}
		}
		for d := 0; d < lapLength; d += 12 {
			p := position(float64(d))
			c.put(w-25+int(p.x+.5), 2+int(p.y+.5), '.', 247, -1)
		}
		for _, v := range s.Cars {
			p := position(v.Distance)
			c.put(w-25+int(p.x+.5), 2+int(p.y+.5), 'o', paint(v.ID), -1)
		}
		p := position(driver.Distance)
		c.put(w-25+int(p.x+.5), 2+int(p.y+.5), '@', color, -1)
	}
	for i, v := range s.results() {
		name := v.Name
		if v.Bot {
			if v.Replay {
				name += " /LOG"
			} else {
				name += " /BOT"
			}
		}
		label := fmt.Sprintf(" %-12s %3d LAPS ", name, v.Laps)
		for j := range label {
			c.put(j+1, i+2, ' ', 255, 234)
		}
		c.label(1, i+2, label, paint(v.ID))
	}
	if driver.Impact > 0 {
		for y := 2; y <= bottom; y++ {
			for x := 0; x < 2; x++ {
				c.put(x, y, '!', 231, 160)
				c.put(w-1-x, y, '!', 231, 160)
			}
		}
		c.label(w/2-7, horizon-2, "* ! IMPACT ! *", 231)
		for i := -10; i <= 10; i += 2 {
			c.put(w/2+i+shake, bottom-6-(i+12)%3, '*', 226, 160)
		}
	} else if driver.Block > 0 {
		c.label(w/2-5, horizon-2, "<< BLOCK >>", 220)
	} else if driver.Spark > 0 {
		tier := reward(driver.Spark)
		text := "<<< " + tier.name + " DRIFT"
		if driver.Drift > 0 {
			text = tier.name + " DRIFT >>>"
		}
		c.label(w/2-len(text)/2, horizon-2, text, tier.color)
	} else if driver.Boost > 0 {
		tier := reward(driver.Turbo)
		text := ">> BOOST >>"
		if driver.Turbo == 3 {
			text = ">> PERFECT DRIFT <<"
		}
		c.label(w/2-len(text)/2, horizon-2, text, tier.color)
	} else if math.Abs(driver.Drift) > .22 {
		text := "<<< DRIFT"
		if driver.Drift > 0 {
			text = "DRIFT >>>"
		}
		c.label(w/2-4, horizon-2, text, 226)
	} else if math.Abs(look) > .14 {
		text := "<<< LEFT"
		if look > 0 {
			text = "RIGHT >>>"
		}
		c.label(w/2-4, horizon-2, text, 231)
	}
	mode := "MANUAL"
	if driver.Auto {
		mode = "AUTO"
	}
	if msg.ID == 0 {
		mode = "WATCH"
	}
	c.label(2, 1, fmt.Sprintf("%s  /  %s  /  %d LAPS", driver.Name, mode, driver.Laps), color)
	c.label(w-21, 1, fmt.Sprintf("%14d TK", driver.Tokens), 255)
	c.label(2, h-3, fmt.Sprintf("%3.0f KM/H   FUEL %d/%d", driver.Speed*3.6, int(driver.Fuel), tankCapacity), 226)
	status := "B BLOCK READY"
	statusColor := 203
	if driver.Cooldown > 0 {
		status = fmt.Sprintf("B BLOCK %.1fs", driver.Cooldown)
	}
	if rear <= 42 && driver.Cooldown == 0 {
		status = fmt.Sprintf("REAR %.0fm / B BLOCK", rear)
	}
	if driver.Draft > 0 {
		status = fmt.Sprintf("DRAFT %3.0f%%", driver.Draft*100)
	}
	if driver.Draft >= 1 {
		status = "PULL OUT TO BOOST"
	}
	if driver.Boost > 0 {
		tier := reward(driver.Turbo)
		status = fmt.Sprintf("%s +%.1fs", tier.name, driver.Boost)
		statusColor = tier.color
	}
	if driver.Spark > 0 {
		tier := reward(driver.Spark)
		status = fmt.Sprintf("%s BOOST +%.1fs", tier.name, tier.seconds)
		statusColor = tier.color
	}
	if driver.Block > 0 {
		status = fmt.Sprintf("BLOCK %.1fs", driver.Block)
	}
	if driver.Impact > 0 {
		status = "IMPACT / SPEED LOSS"
	} else if driver.Blocked {
		status = "BLOCKED!"
	} else if driver.Fuel <= 0 {
		status = "PIT STOP"
		statusColor = 203
	}
	if warnFuel {
		text := "!  LOW FUEL   >>   GO VIBE!"
		fg, bg := 232, 220
		for x := 0; x < w; x++ {
			c.put(x, h-4, ' ', fg, bg)
		}
		c.label((w-len(text))/2, h-4, text, fg)
	}
	c.label(w-len(status)-2, h-3, status, statusColor)
	help := "Arrows  B Block  D Drift  Space Brake  A Auto  Q Quit"
	if msg.ID == 0 {
		help = "TAB Next driver    Q Quit"
	}
	c.label(2, h-1, help, 250)
	for x := 2; x < w-2; x++ {
		fg := 238
		if float64(x-2) < driver.Speed/85*float64(w-4) {
			fg = color
		}
		c.put(x, h-2, '=', fg, 233)
	}
	if msg.ID != 0 {
		label := fmt.Sprintf(" CODEX %d   CLAUDE %d ", local.Codex, local.Claude)
		c.label((w-len(label))/2, h-2, label, 255)
	}
	if s.Lights > 0 || s.GoSignal {
		c.startBoard(horizon, s.Lights)
	}
	return c.print()
}

func (c canvas) lobby(msg packet) {
	s := msg.Race
	w, h := len(c[0]), len(c)
	x := (w - 46) / 2
	y := max(2, (h-16)/2)
	c.label(x, y, "G R I D   /   DRIVER LOBBY", 231)
	c.label(x+35, y, fmt.Sprintf("%d / 8", len(s.Cars)), 220)
	c.label(x, y+1, strings.Repeat("-", 46), 240)
	for i, v := range s.Cars {
		row := y + 3 + i
		role := "WAITING"
		if v.ID == 1 {
			role = "HOST"
		} else if v.Ready {
			role = "READY"
		}
		mode := "MANUAL"
		if v.Auto {
			mode = "AUTO"
		}
		if v.ID == msg.ID {
			c.label(x, row, ">", 231)
		}
		c.label(x+2, row, fmt.Sprintf("%02d  %-12s  %-6s", v.ID, v.Name, mode), paint(v.ID))
		ink := 244
		if v.ID == 1 || v.Ready {
			ink = 119
		}
		c.label(x+34, row, role, ink)
	}
	status := "Waiting for drivers to ready up"
	if len(s.Cars) < 2 {
		status = "Waiting for another driver"
	} else if s.canStart() {
		status = "Grid ready / waiting for host"
	}
	help := "R Ready / Unready     Q Leave"
	if msg.ID == 1 {
		help = "S Start when ready     Q Close room"
	}
	if msg.ID == 0 {
		help = "Spectating     Q Leave"
	}
	c.label(x, y+11, strings.Repeat("-", 46), 240)
	c.label(x, y+12, status, 220)
	c.label(x, y+14, help, 231)
}

func (c canvas) startBoard(horizon, lit int) {
	mid := len(c[0]) / 2
	y := max(2, horizon-5)
	for row := 0; row < 5; row++ {
		for x := mid - 17; x <= mid+17; x++ {
			c.put(x, y+row, ' ', 255, 232)
		}
	}
	for i := 0; i < 5; i++ {
		x := mid + (i-2)*6
		glass, core := 235, 239
		if i < lit {
			glass, core = 124, 196
		}
		for row := -1; row <= 1; row++ {
			width := 1
			if row == 0 {
				width = 2
			}
			for dx := -width; dx <= width; dx++ {
				bg := glass
				if row == 0 && dx >= -1 && dx <= 1 {
					bg = core
				}
				c.put(x+dx, y+2+row, ' ', 255, bg)
			}
		}
	}
	if lit == 0 {
		for x := mid - 8; x <= mid+8; x++ {
			c.put(x, y+5, ' ', 232, 118)
		}
		c.label(mid-5, y+5, ">>> GO! <<<", 232)
	} else {
		c.label(mid-7, y+4, "STARTING IN "+fmt.Sprint(3-(lit-1)/2), 255)
	}
}
