package welcome

import (
	"os"

	"charm.land/lipgloss/v2"
	"github.com/gleanse/devden/internal/config"
	"golang.org/x/term"
)

func Show(cfg config.Config) {
	clearScreen()
	main := lipgloss.NewStyle().Foreground(lipgloss.Color(cfg.MainColor))
	deep := lipgloss.NewStyle().Foreground(lipgloss.Color(cfg.DeepColor))
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(cfg.MainColor)).
		Padding(0, 1)

	lipgloss.Println(box.Render("✻ Welcome " + main.Bold(true).Render(cfg.Name)))
	printBanner(cfg.Name, main)
	printBanner(cfg.Subtitle, deep)
	printRecent(cfg.ProjectsDir, main, deep)
	playAvatar(cfg)
}

func printBanner(text string, style lipgloss.Style) {
	if text == "" {
		return
	}
	art := banner(text)
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	// long names fall back to plain text instead of wrapping into a mess
	if err == nil && lipgloss.Width(art) > width {
		art = text
	}
	lipgloss.Println(style.Render(art))
}
