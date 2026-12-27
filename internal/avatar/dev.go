package avatar

import (
	"strings"
	"time"
)

const stageWidth, stageHeight = 30, 22

type shot struct {
	x, up, lean, lap, tap int
}

// place puts a pose on the stage, with the laptop and paw when asked
func place(g grid, s shot) grid {
	c := make(grid, stageHeight)
	for i := range c {
		c[i] = []byte(strings.Repeat(".", stageWidth))
	}

	top := stageHeight - 1 - len(g) - s.up
	for j, row := range g {
		lean := 0
		if float64(j) < float64(len(g))*0.55 {
			lean = s.lean
		}
		for i, ch := range row {
			x, y := s.x+i+lean, top+j
			if ch != '.' && y >= 0 && y < stageHeight && x >= 0 && x < stageWidth {
				c[y][x] = ch
			}
		}
	}

	if s.lap == 0 {
		return c
	}
	for i := 2; i < 10; i++ {
		c[stageHeight-2][i], c[stageHeight-1][i] = 'L', 'D'
	}
	for k := 1; k <= s.lap*2; k++ {
		left := 3 - (k+1)/2
		copy(c[stageHeight-2-k][left:], "GLS")
	}

	if s.tap == 0 {
		return c
	}
	y := stageHeight - 4
	if s.tap == 2 {
		y -= 2
	}
	// short arm into a rounded paw
	copy(c[y][s.x-1:], "hhhh")
	copy(c[y+1][s.x-1:], "dddd")
	copy(c[y][s.x-3:], "BB")
	copy(c[y+1][s.x-4:], "BBB")
	copy(c[y+2][s.x-4:], "hBh")
	return c
}

func (s sprite) dev() []Frame {
	var frames []Frame
	add := func(g grid, ms int, at shot) {
		frames = append(frames, Frame{place(g, at).rows(), time.Duration(ms) * time.Millisecond})
	}
	p := func(tail string) grid { return s.pose(tail, false) }
	shut := func(tail string) grid { return s.pose(tail, true) }
	home := shot{x: 5}

	for _, t := range []string{"up", "mid", "low", "mid"} {
		add(p(t), 140, home)
	}
	add(look(p("mid"), -1), 180, home)
	add(look(p("mid"), -2), 350, shot{x: 5, lean: -1})

	// jump over to make room for the laptop
	add(squash(p("low"), 2), 110, home)
	add(stretch(p("up")), 90, shot{x: 6, up: 3})
	add(p("up"), 110, shot{x: 7, up: 4})
	add(p("mid"), 80, shot{x: 10, up: 2})
	add(squash(p("low"), 2), 120, shot{x: 10})
	add(p("mid"), 90, shot{x: 10})

	side := look(p("mid"), -2)
	add(side, 100, shot{x: 10, lap: 1})
	add(side, 100, shot{x: 10, lap: 2})
	add(side, 200, shot{x: 10, lap: 3, lean: -1})

	for i := range 16 {
		g := look(p([]string{"up", "up", "mid", "mid"}[i%4]), -2)
		lean := -2
		if i%4 > 1 {
			g, lean = squash(g, 1), -1
		}
		add(g, 100, shot{x: 10, lap: 3, lean: lean, tap: 1 + i%2})
	}
	add(squash(look(p("low"), -2), 2), 250, shot{x: 10, lap: 3})

	// jump back home
	add(stretch(shut("up")), 120, shot{x: 7, up: 3})
	add(shut("low"), 150, shot{x: 5, up: 5})
	add(shut("mid"), 90, shot{x: 5, up: 3})
	add(squash(p("low"), 2), 130, home)
	for _, t := range []string{"up", "mid", "up", "mid"} {
		add(p(t), 130, home)
	}
	add(p("up"), 700, home)
	return frames
}
