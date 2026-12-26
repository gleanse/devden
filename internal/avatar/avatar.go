package avatar

import "time"

// grid letters: B is the body, S the shade, K the eyes, a dot is empty
type Frame struct {
	Grid  []string
	Delay time.Duration
}

var registry = map[string]func() []Frame{
	"cat": cat,
}

func Frames(name string) []Frame {
	build, ok := registry[name]
	if !ok {
		build = cat
	}
	return build()
}
