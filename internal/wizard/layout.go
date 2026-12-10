package wizard

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

const selectedPrefix = "> "

type promptLayout struct {
	group                      *huh.Group
	descriptions               map[string]string
	width, height, previewRows int
	top                        int
}

func (l *promptLayout) form() *huh.Form {
	theme := huh.ThemeCharm()
	theme.Focused.Base = theme.Focused.Base.BorderLeft(false).PaddingLeft(0)
	theme.Focused.SelectSelector = theme.Focused.SelectSelector.SetString(selectedPrefix)
	return huh.NewForm(l.group).WithTheme(theme).WithLayout(l).
		WithProgramOptions(tea.WithFilter(l.windowSize), tea.WithReportFocus())
}

func (l *promptLayout) windowSize(_ tea.Model, msg tea.Msg) tea.Msg {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		l.height = size.Height
	}
	return msg
}

func (l *promptLayout) GroupWidth(f *huh.Form, group *huh.Group, width int) int {
	l.width = max(1, width-1)
	// Keep Huh's full, filtered list available. This layout scrolls its
	// physical rows, including wrapped labels, to fit the real terminal.
	group.WithWidth(l.width)
	footerHeight := lipgloss.Height(group.Footer())
	f.WithHeight(lipgloss.Height(group.Content()) + 1 + footerHeight)
	l.previewRows = 0
	for _, description := range l.descriptions {
		lines := lipgloss.Height(ansi.Wrap(description, l.width, ""))
		l.previewRows = max(l.previewRows, lines)
	}
	l.previewRows = min(l.previewRows, l.height/2, max(0, l.height-footerHeight-3))
	return l.width
}

func (l *promptLayout) View(f *huh.Form) string {
	body := l.group.Content()
	footer := l.group.Footer()
	if field, ok := f.GetFocusedField().(*huh.Select[string]); ok {
		rows := strings.Split(strings.TrimRight(body, " \n"), "\n")
		// Keep the title (or filter prompt) and help outside the scroll area.
		options := rows[1:]
		room := l.height - l.previewRows - lipgloss.Height(footer) - 2
		count := min(len(options), max(1, room))
		cursor := slices.IndexFunc(options, func(row string) bool {
			return strings.HasPrefix(ansi.Strip(row), selectedPrefix)
		})
		if cursor >= 0 {
			l.top = min(cursor, max(l.top, cursor-count+1))
		}
		l.top = min(l.top, len(options)-count)
		body = strings.Join(slices.Concat(rows[:1], options[l.top:l.top+count]), "\n")
		if id, ok := field.Hovered(); ok && l.previewRows > 0 {
			preview := strings.Split(ansi.Wrap(l.descriptions[id], l.width, ""), "\n")
			body += "\n" + strings.Join(preview[:min(len(preview), l.previewRows)], "\n")
		}
	}
	lines := strings.Split(body+"\n\n"+footer, "\n")
	for i := range lines {
		// Padded rows that wrap at the console's right edge throw off the
		// renderer's cursor position on subsequent arrow-key redraws.
		lines[i] = strings.TrimRight(lines[i], " ")
	}
	return strings.Join(lines, "\n")
}
