package welcome

import (
	"fmt"
	"image/color"
	"os"
	"os/signal"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/gleanse/devden/internal/avatar"
	"github.com/gleanse/devden/internal/config"
	"golang.org/x/term"
)

func isTerminal() bool {
	return term.IsTerminal(int(os.Stdout.Fd()))
}

func clearScreen() {
	if isTerminal() {
		fmt.Print("\033[H\033[2J")
	}
}

func playAvatar(cfg config.Config) {
	colors := map[byte]color.Color{
		'B': lipgloss.Color(cfg.MainColor),
		'S': lipgloss.Color(cfg.DeepColor),
		'K': lipgloss.Color(cfg.EyeColor),
	}
	frames := avatar.Frames(cfg.Avatar)

	fmt.Println()
	defer fmt.Println()

	if !isTerminal() {
		lipgloss.Println(render(frames[0].Grid, colors))
		return
	}

	// catch ctrl+c so the cursor never stays hidden
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)
	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h")

	for i, f := range frames {
		if i > 0 {
			// jump back to the top of the previous frame
			fmt.Printf("\r\033[%dA", len(f.Grid)/2)
		}
		lipgloss.Println(render(f.Grid, colors))
		select {
		case <-stop:
			return
		case <-time.After(f.Delay):
		}
	}
}

// each terminal cell holds two grid rows using half blocks
func render(grid []string, colors map[byte]color.Color) string {
	var lines []string
	for y := 0; y+1 < len(grid); y += 2 {
		var line strings.Builder
		for x := 0; x < len(grid[y]); x++ {
			top, bot := grid[y][x], grid[y+1][x]
			style := lipgloss.NewStyle()
			switch {
			case top == '.' && bot == '.':
				line.WriteString(" ")
			case top == '.':
				line.WriteString(style.Foreground(colors[bot]).Render("▄"))
			case bot == '.':
				line.WriteString(style.Foreground(colors[top]).Render("▀"))
			default:
				line.WriteString(style.Foreground(colors[top]).Background(colors[bot]).Render("▀"))
			}
		}
		lines = append(lines, line.String())
	}
	return strings.Join(lines, "\n")
}
