package welcome

import (
	_ "embed"
	"strconv"
	"strings"
)

//go:embed ansi_shadow.flf
var fontData string

func banner(text string) string {
	lines := strings.Split(strings.ReplaceAll(fontData, "\r", ""), "\n")
	header := strings.Fields(lines[0])
	if len(header) < 6 {
		return text
	}
	hardblank := header[0][len(header[0])-1:]
	height, err1 := strconv.Atoi(header[1])
	comments, err2 := strconv.Atoi(header[5])
	if err1 != nil || err2 != nil {
		return text
	}

	rows := make([]string, height)
	for _, r := range strings.ToUpper(text) {
		if r < ' ' || r > '~' {
			continue
		}
		// glyphs are stored in ascii order, starting at space
		start := 1 + comments + int(r-' ')*height
		if start+height > len(lines) {
			continue
		}
		for i := range rows {
			line := lines[start+i]
			if line != "" {
				// the last character of each line marks where the glyph ends
				end := line[len(line)-1:]
				line = strings.TrimRight(line, end)
			}
			rows[i] += strings.ReplaceAll(line, hardblank, " ")
		}
	}

	for len(rows) > 0 && strings.TrimSpace(rows[len(rows)-1]) == "" {
		rows = rows[:len(rows)-1]
	}
	return strings.Join(rows, "\n")
}
