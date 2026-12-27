package avatar

var cat = sprite{
	base: []string{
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
	},
	tails: map[string][]string{
		"up":  {"..h..", "...h.", "...h.", "..hh.", "hhh.."},
		"mid": {".....", ".....", "....h", "..hh.", "hhh.."},
		"low": {".....", ".....", ".....", "....h", "hhhhh"},
	},
	tailRow: 10,
	tailCol: 15,
}
