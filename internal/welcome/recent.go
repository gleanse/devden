package welcome

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/gleanse/devden/internal/projects"
)

func printRecent(dir string, main, deep lipgloss.Style) {
	if p, ok := projects.LastWorked(dir); ok {
		printProject("last worked on", p, main, deep)
	}
	if p, ok := projects.LastOpened(dir); ok {
		printProject("last opened", p, main, deep)
	}
}

func printProject(label string, p projects.Project, main, deep lipgloss.Style) {
	dim := lipgloss.NewStyle().Faint(true)
	line := dim.Render(fmt.Sprintf("%-16s", label)) + main.Bold(true).Render(p.Name)
	if branch := projects.Branch(p.Path); branch != "" {
		line += deep.Render(" (" + branch + ")")
	}
	lipgloss.Println(line + dim.Render("  -  "+ago(p.Time)))
}

func ago(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return plural(int(d.Hours()), "hour")
	default:
		return plural(int(d.Hours())/24, "day")
	}
}

func plural(n int, unit string) string {
	if n != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s ago", n, unit)
}
