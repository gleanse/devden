package avatar

import "time"

func (s sprite) wag() []Frame {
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
	for _, st := range steps {
		frames = append(frames, Frame{s.pose(st.tail, st.shut).rows(), time.Duration(st.ms) * time.Millisecond})
	}
	return frames
}
