package game

import (
	"math"
	"sort"
	"time"
)

const lapLength = 2400
const (
	reserve       = 1000
	tankCapacity  = 1500
	tokensPerFuel = 100
)

type car struct {
	ID                                  int
	Name                                string
	X, Distance, Speed, Fuel            float64
	Tokens                              int64
	Auto, Bot, Blocked                  bool
	Ready, Replay                       bool
	Laps                                int
	Drift, Impact, Steering             float64
	Block, Cooldown, Draft, Boost       float64
	Spark, Turbo                        int
	pulse                               float64
	start, draftGrace                   float64
	FuelAlert                           float64
	warned                              bool
	wheel, steerTime, lateral, kick     float64
	target, throttle, recoil, handbrake float64
}
type state struct {
	Cars     []car
	Left     int
	Lobby    bool
	Lights   int
	GoSignal bool
}
type input struct {
	Key    string
	Tokens int64
}

const slideTime = 1.16

type driftReward struct {
	name           string
	color          int
	seconds, power float64
}

func reward(level int) driftReward {
	if level < 0 || level >= len(driftRewards) {
		return driftRewards[0]
	}
	return driftRewards[level]
}

var driftRewards = [...]driftReward{
	{"BOOST", 39, 0, 23},
	{"WHITE", 231, .6, 12},
	{"ORANGE", 208, 1.2, 21},
	{"BLUE", 33, 2, 32},
}

func (c *car) cancelSlide() {
	c.handbrake = 0
	c.Spark = 0
	c.Turbo = 0
	c.Boost = 0
}

func (c *car) releaseSlide() {
	if c.Spark == 0 {
		return
	}
	c.Turbo = c.Spark
	c.Boost = driftRewards[c.Turbo].seconds
	c.Spark = 0
	c.handbrake = 0
	c.lateral *= .3
}

func (c *car) control(in input) {
	if in.Tokens > c.Tokens {
		added := float64(in.Tokens-c.Tokens) / tokensPerFuel
		c.Fuel = min(tankCapacity, c.Fuel+added)
		c.Tokens = in.Tokens
	}
	switch in.Key {
	case "b":
		c.block()
	case "d":
		if c.handbrake > 0 || c.Impact > 0 || c.Block > 0 || c.Speed < 3 {
			return
		}
		c.cancelSlide()
		c.handbrake = slideTime
		c.Spark = 1
		c.kick = c.wheel
		if c.steerTime <= 0 {
			c.kick = roadAhead(c.Distance)
			if math.Abs(c.kick) < .12 {
				c.kick = -1
			}
		}
		c.kick = math.Copysign(1, c.kick)
	case "a":
		c.Auto = !c.Auto
		c.target = c.X
		c.steerTime = 0
	case "left", "right":
		c.Auto = false
		direction := 1.
		if in.Key == "left" {
			direction = -1
		}
		c.wheel = direction
		c.steerTime = .38
		if c.handbrake > slideTime-.12 {
			c.kick = direction
		} else if c.Spark > 0 && direction != c.kick {
			c.releaseSlide()
		}
	case "up":
		c.Auto = false
		c.throttle = min(85., c.throttle+17)
	case "down":
		c.Auto = false
		c.throttle = max(0., c.throttle-25)
	case " ":
		c.Auto = false
		c.cancelSlide()
		c.throttle = 0
	}
}

func gap(a, b float64) float64 {
	return math.Remainder(b-a, lapLength)
}

const blockWidth = .74

func (c car) clearance() float64 {
	if c.Block > 0 {
		return blockWidth
	}
	return .36
}
func (c *car) block() {
	if c.Cooldown > 0 || c.Speed < 5 || c.Impact > 0 {
		return
	}
	c.cancelSlide()
	c.Block = 1.6
	c.Cooldown = 8
	c.Boost = 0
	c.Draft = 0
}

func (c *car) tactics(dt float64, cars []car) {
	c.Block = max(0, c.Block-dt)
	c.Cooldown = max(0, c.Cooldown-dt)
	c.Boost = max(0, c.Boost-dt)
	if c.Boost == 0 {
		c.Turbo = 0
	}
	c.draftGrace = max(0, c.draftGrace-dt)
	if c.Speed < 3 || c.Impact > 0 {
		c.Draft = 0
		c.cancelSlide()
		return
	}
	drafting, passing := false, false
	for _, other := range cars {
		gapToCar := gap(c.Distance, other.Distance)
		offset := math.Abs(c.X - other.X)
		if c.Bot && gapToCar <= -7 && gapToCar >= -39 && offset < blockWidth && other.Speed > c.Speed {
			c.block()
		}
		if gapToCar <= 0 || gapToCar > 42 || other.Speed < 5 {
			continue
		}
		if offset < other.clearance() {
			drafting = true
		} else if offset < 1.5 {
			passing = true
		}
	}
	if c.Block > 0 || c.Boost > 0 || c.Spark > 0 {
		return
	}
	if drafting {
		c.Draft = min(1, c.Draft+dt/.55)
		c.draftGrace = .65
	} else if passing && c.Draft >= 1 && c.draftGrace > 0 {
		c.Boost = 1.4
		c.Draft = 0
	} else if c.draftGrace == 0 {
		c.Draft = 0
	}
}

func (c *car) hit(speed float64) {
	if c.Impact > 0 {
		return
	}
	c.Impact = .65
	c.Block, c.Boost, c.Draft = 0, 0, 0
	c.recoil = min(23, 4+speed*.32)
	c.Speed = 0
	c.Drift = 0
	c.lateral = 0
	c.cancelSlide()
}

func (c *car) autopilot(cars []car) {
	c.throttle = 72
	if c.Replay {
		c.throttle = 48 + c.pulse
	} else if c.Bot {
		c.throttle = 44 + float64(c.ID*5)
	}
	for _, other := range cars {
		d := gap(c.Distance, other.Distance)
		if d > 0 && d < 38 && math.Abs(c.X-other.X) < other.clearance()+.02 && c.Speed >= other.Speed {
			if d > 21 && c.Draft < 1 && other.Block == 0 {
				continue
			}
			space := other.clearance() + .18
			candidate := other.X + space
			if other.X > 0 {
				candidate = other.X - space
			}
			// Leave the passing lane to a car already alongside.
			alternate := 2*other.X - candidate
			if math.Abs(alternate) < 1 {
				for _, nearby := range cars {
					if nearby.ID != c.ID && nearby.ID != other.ID && math.Abs(gap(c.Distance, nearby.Distance)) < 25 && math.Abs(nearby.X-candidate) < .45 {
						candidate = alternate
						break
					}
				}
			}
			c.target = candidate
			break
		}
	}
}

func (c *car) steer(dt float64, cars []car) {
	turn := corner(c.Distance)
	if c.Spark > 0 {
		c.handbrake = max(0, c.handbrake-dt)
		switch {
		case c.handbrake <= 0:
			c.releaseSlide()
		case slideTime-c.handbrake >= .8:
			c.Spark = 3
		case slideTime-c.handbrake >= .4:
			c.Spark = 2
		}
	}
	c.steerTime = max(0, c.steerTime-dt)
	wheel := 0.
	if c.Auto {
		c.autopilot(cars)
		wheel = turn
	} else if c.steerTime > 0 {
		wheel = c.wheel
	}
	c.Steering += (wheel - c.Steering) * min(1., dt*14)
	slide := 0.
	if c.Auto && c.Speed > 32 {
		slide = turn * .65
	}
	if c.Spark > 0 {
		slide = c.kick
	}
	c.Drift += (slide - c.Drift) * min(1., dt*12)
	// Outside force grows with speed. Sliding rotates the car sooner but
	// gives the tires less lateral grip until the driver straightens out.
	pace := min(1.4, c.Speed/58)
	push := turn * pace * pace
	desired := 1.5*c.Steering - push + .42*c.Drift
	if c.Auto {
		desired = (c.target-c.X)*3 - .24*c.Drift
	}
	response := 10 - 5*math.Abs(c.Drift)
	c.lateral += (desired - c.lateral) * min(1., dt*response)
	if c.Spark > 0 {
		// Lock the slide to the chosen side even against corner force or autopilot.
		c.lateral = c.kick * (.48 + .14*pace)
	}
	x := c.X + dt*min(1.8, max(-1.8, c.lateral))
	if math.Abs(x) > 1.09 {
		c.hit(c.Speed)
		c.target = math.Copysign(.55, x)
		c.steerTime = 0
		c.Steering = 0
		c.lateral = -math.Copysign(1.4, x)
		x = math.Copysign(1.04, x)
	}
	for i := range cars {
		other := &cars[i]
		if c.ID == other.ID || math.Abs(gap(c.Distance, other.Distance)) >= 7 || math.Abs(x-other.X) >= .36 {
			continue
		}
		if math.Abs(x-c.X) > .005 && c.Impact <= 0 {
			c.hit(c.Speed * .5)
			other.cancelSlide()
			other.Impact = max(other.Impact, .35)
			other.Speed *= .65
			c.target = c.X
		}
		return
	}
	c.X = x
}

func (s *state) step(dt float64) {
	for i := range s.Cars {
		s.Cars[i].tactics(dt, s.Cars)
	}
	for i := range s.Cars {
		c := &s.Cars[i]
		c.Blocked = false
		c.Impact = max(0, c.Impact-dt)
		c.steer(dt, s.Cars)
		if c.recoil > .5 {
			back := c.recoil * dt
			for _, other := range s.Cars {
				d := gap(other.Distance, c.Distance)
				if d > 0 && math.Abs(c.X-other.X) < .36 {
					back = min(back, max(0, d-7))
				}
			}
			c.Distance -= back
			c.recoil *= math.Exp(-9 * dt)
			c.Speed = 0
			continue
		}
		limit := c.throttle
		acceleration := 22.
		if c.Block > 0 {
			limit = min(limit, 45)
		}
		if c.Boost > 0 && limit > 0 {
			power := driftRewards[c.Turbo].power
			limit = min(100, limit+power)
			acceleration = 29 + power
		}
		if math.Abs(c.Drift) > .15 && c.Turbo == 0 {
			limit = min(limit, 73-17*math.Abs(c.Drift))
		}
		c.Speed += min(acceleration*dt, max(-55*dt, limit-c.Speed))
		travel := min(c.Speed*dt, c.Fuel*4)
		var blocker *car
		for j := range s.Cars {
			other := &s.Cars[j]
			d := gap(c.Distance, other.Distance)
			if d > 0 && d < travel+7 && math.Abs(c.X-other.X) < other.clearance() {
				travel = max(0., d-7)
				blocker = other
			}
		}
		c.Distance += travel
		if !c.Bot || c.Replay {
			c.Fuel = max(0., c.Fuel-travel/4)
		}
		if !c.Bot {
			c.FuelAlert = max(0, c.FuelAlert-dt)
			if c.Fuel > reserve/5 {
				c.FuelAlert = 0
			} else if !c.warned {
				c.warned = true
				c.FuelAlert = 4
			}
		}
		c.Laps = max(c.Laps, int((c.Distance-c.start)/lapLength))
		if blocker != nil {
			c.Blocked = true
			closing := c.Speed - blocker.Speed
			if closing > 3 && c.Impact == 0 {
				c.hit(closing)
				blocker.cancelSlide()
				blocker.Impact = max(blocker.Impact, .4)
				blocker.Speed *= .75
				continue
			}
		}
		c.Speed = travel / dt
	}
}
func (s *state) results() []car {
	drivers := append([]car(nil), s.Cars...)
	sort.SliceStable(drivers, func(i, j int) bool { return drivers[i].Laps > drivers[j].Laps })
	return drivers
}
func (s *state) add(id int, name string, auto, bot bool) {
	x := []float64{0, -.65, .65}[len(s.Cars)%3]
	dist := 0.
	if bot && id == 2 {
		dist = 40
		x = 0
	}

	for {
		free := true
		for _, c := range s.Cars {
			if math.Abs(gap(dist, c.Distance)) < 8 && math.Abs(c.X-x) < .38 {
				free = false
				break
			}
		}
		if free {
			break
		}
		dist -= 10
	}
	s.Cars = append(s.Cars, car{ID: id, Name: name, Auto: auto, Bot: bot, Fuel: reserve, X: x, target: x, Distance: dist, start: dist})
}

const frame = time.Second / 25
