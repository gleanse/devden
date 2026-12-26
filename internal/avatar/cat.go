package avatar

import "time"

var catBase = []string{
	"..BB........BB......",
	"..BSB......BSB......",
	"..BBBBBBBBBBBB......",
	"..BBBBBBBBBBBB......",
	"..BBBKBBBBKBBB......",
	"..BBBKBBBBKBBB......",
	"..BBBBBBBBBBBB......",
	"..BBBBBBBBBBBB......",
	"...BBBBBBBBBB.......",
	"...SSSSSSSSSS.......",
	"..BBBBBBBBBBBB......",
	".BBBBBBBBBBBBBB.....",
	".BBBBBBBBBBBBBB.....",
	".BBBBBBBBBBBBBB.....",
	".BBBBBBBBBBBBBB.....",
	".BSBBSB..BSBBSB.....",
}

var catTails = map[string][]string{
	"up":  {"..S..", "...S.", "...S.", "..SS.", "SSS.."},
	"mid": {".....", ".....", "....S", "..SS.", "SSS.."},
	"low": {".....", ".....", ".....", "....S", "SSSSS"},
}

func cat() []Frame {
	steps := []struct {
		tail string
		shut bool
		ms   int
	}{
		{"up", false, 500}, {"mid", false, 160}, {"low", false, 160}, {"mid", false, 160},
		{"up", false, 160}, {"mid", true, 140}, {"low", false, 160}, {"mid", false, 160},
		{"up", false, 160}, {"mid", false, 160}, {"low", false, 160}, {"mid", false, 160},
		{"up", false, 300},
	}

	frames := make([]Frame, 0, len(steps))
	for _, s := range steps {
		frames = append(frames, Frame{catPose(s.tail, s.shut), time.Duration(s.ms) * time.Millisecond})
	}
	return frames
}

func catPose(tail string, shut bool) []string {
	const tailRow, tailCol = 10, 15

	grid := make([][]byte, len(catBase))
	for i, row := range catBase {
		grid[i] = []byte(row)
	}
	if shut {
		grid[4][5], grid[4][10] = 'B', 'B'
	}
	for i, row := range catTails[tail] {
		for j := range row {
			if row[j] != '.' {
				grid[tailRow+i][tailCol+j] = row[j]
			}
		}
	}

	out := make([]string, len(grid))
	for i, row := range grid {
		out[i] = string(row)
	}
	return out
}
