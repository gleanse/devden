package avatar

import (
	"slices"
	"strings"
)

type grid [][]byte

func (g grid) rows() []string {
	out := make([]string, len(g))
	for i, row := range g {
		out[i] = string(row)
	}
	return out
}

func (g grid) clone() grid {
	out := make(grid, len(g))
	for i, row := range g {
		out[i] = slices.Clone(row)
	}
	return out
}

func (s sprite) pose(tail string, shut bool) grid {
	g := make(grid, len(s.base))
	for i, row := range s.base {
		g[i] = []byte(row)
	}
	if shut {
		g[4][5], g[4][10] = 'B', 'B'
	}
	for i, row := range s.tails[tail] {
		for j := range row {
			if row[j] != '.' {
				g[s.tailRow+i][s.tailCol+j] = row[j]
			}
		}
	}
	return g
}

func shadow(c byte) byte {
	switch c {
	case 'B':
		return 'h'
	case 'S':
		return 'd'
	case 'W':
		return 'w'
	}
	return c
}

// look moves the face sideways and shades the side that turns away
func look(g grid, dx int) grid {
	out := g.clone()
	for y := 4; y < 10; y++ {
		var face []int
		for x := 2; x < 14; x++ {
			if g[y][x] == 'K' || g[y][x] == 'W' {
				face = append(face, x)
			}
		}
		for _, x := range face {
			out[y][x] = 'B'
		}
		for _, x := range face {
			out[y][min(13, max(2, x+dx))] = g[y][x]
		}
	}

	width := 1
	if dx < -1 || dx > 1 {
		width = 3
	}
	for _, row := range out {
		last := -1
		for x := 2; x < 14; x++ {
			if row[x] != '.' {
				last = x
			}
		}
		if last >= 0 {
			for x := last - width + 1; x <= last; x++ {
				row[x] = shadow(row[x])
			}
		}
		for x := 14; x < len(row); x++ {
			row[x] = shadow(row[x])
		}
	}
	return out
}

// squash drops one or two rows and keeps the height by padding the top
func squash(g grid, n int) grid {
	out := g.clone()
	for _, y := range []int{13, 9}[:n] {
		out = slices.Delete(out, y, y+1)
	}
	pad := make(grid, n)
	for i := range pad {
		pad[i] = []byte(strings.Repeat(".", len(g[0])))
	}
	return append(pad, out...)
}

func stretch(g grid) grid {
	out := g.clone()
	out = slices.Insert(out, 12, slices.Clone(out[12]))
	return slices.Insert(out, 7, slices.Clone(out[7]))
}
