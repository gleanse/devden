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
	colors := palette(cfg)
	frames := avatar.Frames(cfg.Avatar, cfg.Animation)

	fmt.Println()
	defer fmt.Println()

	if !isTerminal() {
		lipgloss.Println(render(frames[len(frames)-1].Grid, colors))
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

func palette(cfg config.Config) map[byte]color.Color {
	hex := map[byte]string{
		'B': cfg.MainColor,
		'S': cfg.DeepColor,
		'K': cfg.EyeColor,
		'W': cfg.LightColor,
		'h': cfg.ShadeColor,
		'd': config.Shade(cfg.DeepColor),
		'w': config.ShadeLight(cfg.LightColor),
		// the laptop stays neutral so it suits any theme
		'L': "#94a3b8",
		'G': "#64748b",
		'D': "#475569",
	}
	colors := make(map[byte]color.Color, len(hex))
	for key, value := range hex {
		colors[key] = lipgloss.Color(value)
	}
	return colors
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
				line.WriteString(style.Foreground(colors[bot]).Reverse(true).Render("▀"))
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
