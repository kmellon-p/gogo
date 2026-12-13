package game

import "math"

// Fill a projected body panel one terminal row at a time.
func (c canvas) panel(color int, vertices ...point) {
	low, high := vertices[0].y, vertices[0].y
	for _, v := range vertices {
		low = min(low, v.y)
		high = max(high, v.y)
	}
	for row := int(math.Ceil(low)); float64(row) < high; row++ {
		left, right := math.Inf(1), math.Inf(-1)
		a := vertices[len(vertices)-1]
		for _, b := range vertices {
			y := float64(row)
			if (a.y <= y && y < b.y) || (b.y <= y && y < a.y) {
				x := a.x + (y-a.y)*(b.x-a.x)/(b.y-a.y)
				left = min(left, x)
				right = max(right, x)
			}
			a = b
		}
		for col := int(math.Ceil(left)); float64(col) < right; col++ {
			c.put(col, row, ' ', color, color)
		}
	}
}

func (c canvas) vehicle(x, y, size int, v car) {
	color := paint(v.ID)
	if v.Block > 0 {
		v.Drift = math.Copysign(.92, v.X)
		width := max(3, int(float64(size)*blockWidth))
		for i := -width; i <= width; i++ {
			c.put(x+i, y, '/', 232, []int{214, 220}[(i+width)/2%2])
		}
	} else if v.Boost > 0 {
		for _, side := range []int{-1, 1} {
			for i := 0; i < max(2, size/6); i++ {
				c.put(x+side*(size/4+i), y, '>', 232, reward(v.Turbo).color)
			}
		}
	}
	if size < 14 {
		art := []string{"o=o"}
		if size >= 6 {
			art = []string{" /---\\ ", "[o===o]", " #---# "}
		}
		for j, line := range art {
			shift := int(v.Drift * float64(1-j) * 2)
			for i, b := range []byte(line) {
				if b == ' ' {
					continue
				}
				fg := color
				if b == 'o' {
					fg = 196
				}
				c.put(x+i-len(line)/2+shift, y-len(art)+1+j, b, fg, 233)
			}
		}
		if v.Spark > 0 {
			for _, side := range []int{-1, 1} {
				c.put(x+side*max(2, size/2), y, '*', reward(v.Spark).color, -1)
			}
		}
		return
	}
	// Rotate a low coupe in the chase camera. The near flank swaps sides
	// when the rear crosses the centerline during countersteer.
	yaw := v.Drift*.93 + v.Steering*.18
	sn, cs := math.Sincos(yaw)
	side := 1.
	if yaw < 0 {
		side = -1
	}
	scale := min(1.6, float64(size)/23)
	project := func(across, forward, height float64) point {
		horizontal := across*cs + forward*sn
		depth := forward*cs - across*sn
		return point{float64(x) + scale*horizontal, float64(y) + .45 - scale*(height+.12*(depth+15))}
	}
	if math.Abs(v.Drift) > .18 && v.Spark == 0 {
		phase := int(v.Distance*2 + lapLength)
		for _, wheel := range []float64{-8, 8} {
			hub := project(wheel, -9, 0)
			for i := 0; i < 16; i++ {
				off := int(-float64(i) * side * scale)
				row := int(hub.y) - (phase+i*3)%max(1, 1+i/4)
				c.put(int(hub.x)+off, row, ".:~*"[((phase+i)/2)&3], 252-i/2, -1)
			}
		}
	}
	if v.Impact > .32 {
		color = 231
	}
	// Underbody, beltline and hood.
	c.panel(232, project(-10, -12, 0), project(10, -12, 0), project(10, 12, 0), project(-10, 12, 0))
	c.panel(color, project(-9, -12, 4), project(9, -12, 4), project(9, 12, 3), project(-9, 12, 3))
	near := func(z, h float64) point { return project(9*side, z, h) }
	c.panel(color, near(-12, .6), near(12, .6), near(12, 3), near(-12, 4))
	c.panel(235, near(-11, .3), near(11, .3), near(11, 1), near(-11, 1))
	for _, z := range []float64{-8, 8} {
		c.panel(232, near(z-2, 0), near(z+2, 0), near(z+2, 3), near(z-2, 3))
		c.panel(249, near(z-1, 1), near(z+1, 1), near(z+1, 2.3), near(z-1, 2.3))
	}
	// Glass and roof.
	roof := func(a, z float64) point { return project(a, z, 6.5) }
	c.panel(24, near(-10, 4), near(8, 3.5), roof(6*side, 3), roof(6*side, -4))
	c.panel(233, near(-2, 4), near(-1, 4), roof(6*side, -1), roof(6*side, -2))
	c.panel(254, roof(-6, -4), roof(6, -4), roof(6, 3), roof(-6, 3))
	rear := func(a, h float64) point { return project(a, -12, h) }
	c.panel(17, project(-8, -10, 4), project(8, -10, 4), roof(6, -4), roof(-6, -4))
	c.panel(67, project(-7, -9, 4.4), project(7, -9, 4.4), project(7, -8, 4.8), project(-7, -8, 4.8))
	c.panel(color, rear(-9, .7), rear(9, .7), rear(9, 4), rear(-9, 4))
	c.panel(233, rear(-9, 1.7), rear(9, 1.7), rear(9, 3.4), rear(-9, 3.4))
	c.panel(252, rear(-2, 1.7), rear(2, 1.7), rear(2, 2.6), rear(-2, 2.6))
	for _, edge := range []float64{-1, 1} {
		c.panel(196, rear(4*edge, 2), rear(9*edge, 2), rear(9*edge, 3.2), rear(4*edge, 3.2))
		c.panel(232, rear(6*edge, 0), rear(9*edge, 0), rear(9*edge, 1.2), rear(6*edge, 1.2))
	}
	c.panel(237, rear(-10, 4), rear(10, 4), rear(10, 4.7), rear(-10, 4.7))
	if v.Spark > 0 {
		phase := int(math.Abs(v.Distance) * 3)
		for _, wheel := range []float64{-8, 8} {
			hub := project(wheel, -10, 0)
			for i := 0; i < 8+v.Spark*4; i++ {
				offset := float64(i) * scale
				sparkX := int(hub.x - side*offset)
				sparkY := min(y, int(hub.y)+1-(phase+i*7)%(2+i/4))
				color := reward(v.Spark).color
				if i < 3 {
					c.put(sparkX, sparkY, '*', 232, color)
				} else {
					c.put(sparkX, sparkY, "+*'."[(phase+i)%4], color, -1)
				}
			}
		}
	}
}
