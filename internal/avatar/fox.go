package avatar

var fox = sprite{
	base: []string{
		"..S..........S......",
		"..BB........BB......",
		"..BWBB....BBWB......",
		"..BBBBBBBBBBBB......",
		"..BBBKBBBBKBBB......",
		"..BBBKBBBBKBBB......",
		".WWBBBBBBBBBBWW.....",
		"..WWWWBBBBWWWW......",
		"...WWWWKKWWWW.......",
		".....SSSSSS.........",
		"...BBBWWWWBBB.......",
		"..BBBBWWWWBBBB......",
		"..BBBBBWWBBBBB......",
		"..BBBBBBBBBBBB......",
		"..BBBBBBBBBBBB......",
		"..SSBSS..SSBSS......",
	},
	tails: map[string][]string{
		"up":  {"..ww..", ".wwww.", ".hwwhh", ".hhhhh", "..hhhh", "..hhhh", "hhhhh.", "hhhh.."},
		"mid": {"......", "......", "...ww.", "..wwww", "..hwwh", ".hhhhh", "hhhhh.", "hhhh.."},
		"low": {"......", "......", "......", "......", "..hhww", "hhhhww", "hhhhhw", "hhhh.."},
	},
	tailRow: 8,
	tailCol: 14,
}
