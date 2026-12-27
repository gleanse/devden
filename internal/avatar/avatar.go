package avatar

import "time"

// grid letters: B body, S deep, K eyes, W light, h d w are their shadows,
// L G D are the laptop grays, a dot is empty
type Frame struct {
	Grid  []string
	Delay time.Duration
}

type sprite struct {
	base             []string
	tails            map[string][]string
	tailRow, tailCol int
}

var registry = map[string]sprite{
	"cat": cat,
	"fox": fox,
}

// Frames builds the animation: "wag" (default), "dev" or "none"
func Frames(name, animation string) []Frame {
	s, ok := registry[name]
	if !ok {
		s = cat
	}
	switch animation {
	case "dev":
		return s.dev()
	case "none":
		return []Frame{{Grid: s.pose("up", false).rows()}}
	default:
		return s.wag()
	}
}
