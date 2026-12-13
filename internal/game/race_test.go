package game

import "testing"

func TestBlockingAcrossFinish(t *testing.T) {
	s := state{Cars: []car{{ID: 1, Distance: 3}, {ID: 2, Distance: lapLength - 6, Fuel: 100, Speed: 85, throttle: 85}}}
	s.step(frame.Seconds())
	follower := &s.Cars[1]
	if !follower.Blocked || follower.Distance != lapLength-4 {
		t.Fatal("car passed through blocker")
	}
	follower.control(input{Key: "right"})
	follower.control(input{Key: "right"})
	for range 40 {
		s.step(frame.Seconds())
	}
	if follower.Distance <= lapLength+3 {
		t.Fatal("could not overtake")
	}
}

func TestFuel(t *testing.T) {
	s := state{Cars: []car{{ID: 1, Auto: true}}}
	c := &s.Cars[0]
	for range 10 {
		s.step(frame.Seconds())
	}
	if c.Distance != 0 {
		t.Fatal("drove without fuel")
	}
	c.control(input{Tokens: 1000})
	c.control(input{Tokens: 1000})
	for range 100 {
		s.step(frame.Seconds())
	}
	if c.Distance < 39.99 || c.Distance > 40.01 || c.Fuel != 0 {
		t.Fatal(c)
	}
}

func TestImpactAndLapCredit(t *testing.T) {
	s := state{Cars: []car{{ID: 1, Distance: lapLength + 8}, {ID: 2, Distance: lapLength - 1, Fuel: 100, Speed: 80, throttle: 80}}}
	s.step(frame.Seconds())
	c := &s.Cars[1]
	if c.Impact <= 0 || c.Speed != 0 || c.Laps != 1 {
		t.Fatal(c)
	}
	for range 10 {
		s.step(frame.Seconds())
	}
	if c.Distance >= lapLength || c.Laps != 1 {
		t.Fatal(c)
	}
	c.control(input{Key: "right"})
	c.control(input{Key: "right"})
	for range 50 {
		s.step(frame.Seconds())
	}
	if c.Distance <= lapLength || c.Laps != 1 {
		t.Fatal(c)
	}
}

func TestMountainHour(t *testing.T) {
	var s state
	for id := 1; id <= 3; id++ {
		s.add(id, "driver", true, id > 1)
	}
	s.Cars[0].Fuel = 100000
	drifted := false
	for range int(3600 / frame.Seconds()) {
		s.step(frame.Seconds())
		if s.Cars[0].Drift > .22 {
			drifted = true
		}
	}
	if !drifted {
		t.Fatal("no drift")
	}
	for _, v := range s.Cars {
		t.Log(v.ID, v.Laps)
		if v.Laps < 1 {
			t.Fatal("stalled", v)
		}
	}
	s.Cars[2].Tokens = 0
	s.Cars[2].Laps = 500
	if s.results()[0].ID != 3 {
		t.Fatal("lap leader should win")
	}
}

func TestCornerSteering(t *testing.T) {
	for _, tc := range []struct {
		distance, sign float64
		key            string
	}{
		{lapLength * 3. / 14, -1, "left"},
		{lapLength * 6. / 14, 1, "right"},
	} {
		v := car{Speed: 60, Distance: tc.distance}
		coast := v
		v.control(input{Key: tc.key})
		for range 8 {
			v.steer(frame.Seconds(), nil)
			coast.steer(frame.Seconds(), nil)
		}
		if coast.X*tc.sign >= 0 || v.X*tc.sign <= 0 {
			t.Fatalf("%s corner: coast %.2f steering %.2f", tc.key, coast.X, v.X)
		}
	}
}
func TestDriftAndRecovery(t *testing.T) {
	for _, key := range []string{"left", "right"} {
		v := car{Speed: 50, Distance: 165}
		v.control(input{Key: key})
		v.control(input{Key: "d"})
		for range 6 {
			v.steer(frame.Seconds(), nil)
		}
		if v.Drift*v.wheel < .9 {
			t.Fatal("drift did not follow steering", v)
		}
		for range 36 {
			v.steer(frame.Seconds(), nil)
		}
		if v.Drift*v.wheel > .01 || v.Impact > 0 {
			t.Fatal("failed to straighten", v)
		}
	}
}

func TestBlockAndCooldown(t *testing.T) {
	s := state{Cars: []car{
		{ID: 1, Speed: 40, Fuel: 50, throttle: 40, Distance: 8},
		{ID: 2, Speed: 85, Fuel: 50, throttle: 85, X: .6},
	}}
	leader := &s.Cars[0]
	leader.control(input{Key: "b"})
	s.step(frame.Seconds())
	if !s.Cars[1].Blocked {
		t.Fatal("wide block missed")
	}
	for range 42 {
		leader.tactics(frame.Seconds(), nil)
	}
	leader.control(input{Key: "b"})
	if leader.clearance() != .36 || leader.Cooldown <= 0 {
		t.Fatal("block was refreshed during cooldown")
	}
}

func TestDraftAndPass(t *testing.T) {
	c := car{ID: 1, Speed: 65}
	other := car{ID: 2, Speed: 50, Distance: 20, Block: 1}
	for range 15 {
		c.tactics(frame.Seconds(), []car{other})
	}
	c.X = .5
	c.tactics(frame.Seconds(), []car{other})
	if c.Draft < 1 || c.Boost > 0 {
		t.Fatal("boost before clearing blocker")
	}
	c.X = .85
	c.tactics(frame.Seconds(), []car{other})
	if c.Boost <= 0 || c.Draft != 0 {
		t.Fatal("no boost on pass")
	}
}

func TestSoloOvertake(t *testing.T) {
	var s state
	s.add(1, "player", true, false)
	s.add(2, "bot", true, true)
	s.add(3, "bot2", true, true)
	blocked, boosted := false, false
	for range 250 {
		s.step(frame.Seconds())
		blocked = blocked || s.Cars[1].Block > 0
		boosted = boosted || s.Cars[0].Boost > 0
	}
	if !blocked || !boosted || s.Cars[0].Distance <= s.Cars[1].Distance {
		t.Fatal(blocked, boosted, s.Cars)
	}
}

func TestDriftTiers(t *testing.T) {
	for _, tc := range []struct {
		ticks, level int
		seconds      float64
	}{{6, 1, .6}, {14, 2, 1.2}, {22, 3, 2}} {
		for _, sign := range []float64{-1, 1} {
			key, counter := "right", "left"
			if sign < 0 {
				key, counter = counter, key
			}
			s := state{Cars: []car{{ID: 1, Distance: 510, Speed: 60, throttle: 60, Fuel: 500, lateral: -sign}}}
			c := &s.Cars[0]
			c.control(input{Key: key})
			c.control(input{Key: "d"})
			for range tc.ticks {
				before := c.X
				s.step(frame.Seconds())
				if (c.X-before)*sign <= 0 {
					t.Fatal("drift reversed direction", c)
				}
			}
			if c.Spark != tc.level {
				t.Fatal("wrong spark tier", c)
			}
			c.control(input{Key: counter})
			if c.Turbo != tc.level || c.Boost != tc.seconds {
				t.Fatal("wrong boost", c)
			}
			before := c.Speed
			s.step(frame.Seconds())
			if c.Speed <= before {
				t.Fatal("no acceleration", c)
			}
		}
	}
}
func TestPerfectSlideAndCrash(t *testing.T) {
	s := state{Cars: []car{{ID: 1, Speed: 50, throttle: 50, Fuel: 100, Auto: true}}}
	c := &s.Cars[0]
	c.control(input{Key: "d"})
	for range 30 {
		s.step(frame.Seconds())
	}
	if c.Turbo != 3 || c.X >= 0 {
		t.Fatal("auto steering overrode drift", c)
	}
	c.hit(c.Speed)
	if c.Turbo != 0 || c.Boost != 0 {
		t.Fatal("boost survived crash")
	}
	c.Impact = 0
	c.Speed = 50
	c.recoil = 0
	c.X = -1.08
	c.control(input{Key: "left"})
	c.control(input{Key: "d"})
	s.step(frame.Seconds())
	if c.Impact <= 0 || c.Spark != 0 || c.Boost != 0 {
		t.Fatal("charge survived crash", c)
	}
}

func TestFuelCapacity(t *testing.T) {
	c := car{Fuel: reserve}
	c.control(input{Tokens: 13830})
	c.control(input{Tokens: 27682})
	if c.Fuel < 1276.819 || c.Fuel > 1276.821 {
		t.Fatal(c.Fuel)
	}
	c.control(input{Tokens: 1000000})
	if c.Fuel != tankCapacity || c.Tokens != 1000000 {
		t.Fatal(c)
	}
	c.Fuel -= 10
	c.control(input{Tokens: 1000000})
	if c.Fuel != tankCapacity-10 {
		t.Fatal("overflow credited again")
	}
}
