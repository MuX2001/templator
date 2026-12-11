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

// A single alternate-screen program owns the terminal through confirmation.
// Huh fields handle editing, menu navigation, and search.
type picker struct {
	flow          *flow
	page          page
	field         huh.Field
	menu          *huh.Select[string]
	width, height int
	detailsOffset int
	problem       string
}

func newPicker(f *flow) *picker {
	m := &picker{flow: f, width: 80, height: 24}
	m.open()
	return m
}

func (m *picker) open() {
	m.page = m.flow.page()
	m.problem, m.detailsOffset = "", 0
	m.menu = nil
	if m.flow.step == pathStep {
		m.field = huh.NewInput().Value(&m.page.value)
	} else {
		m.menu = huh.NewSelect[string]().Title(m.page.title).Options(m.page.options...).Value(&m.page.value)
		m.field = m.menu
	}
	theme := &huh.Theme{}
	theme.Focused.Title = lipgloss.NewStyle().Bold(true)
	theme.Focused.SelectSelector = lipgloss.NewStyle().SetString(selectedPrefix)
	theme.Focused.SelectedOption = lipgloss.NewStyle().Bold(true)
	theme.Focused.TextInput.Cursor = lipgloss.NewStyle().Reverse(true)
	m.field.WithTheme(theme).WithKeyMap(huh.NewDefaultKeyMap())
	m.resize()
}

func (m *picker) Init() tea.Cmd { return m.field.Focus() }

func (m *picker) widePreview() bool { return m.page.previews != nil && m.width >= 88 }

// Keep the panel width stable while the user moves through a list or edits a path.
// Compact terminals use the space normally occupied by the border for content.
func (m *picker) panel() lipgloss.Style {
	style := lipgloss.NewStyle()
	if m.width >= 32 && m.height >= 14 {
		style = style.Border(lipgloss.RoundedBorder()).Padding(0, 1)
	}
	width := 68
	if m.widePreview() {
		width = 104
	}
	return style.Width(max(1, min(width, m.width-1-style.GetHorizontalBorderSize())))
}

func (m *picker) contentWidth() int {
	panel := m.panel()
	return panel.GetWidth() - panel.GetHorizontalPadding()
}

func (m *picker) listWidth() int {
	if m.widePreview() {
		return min(46, m.contentWidth()/2)
	}
	return m.contentWidth()
}

func (m *picker) resize() {
	m.field.WithWidth(m.listWidth())
	if m.menu != nil {
		// Keep one title row above the scrollable list, even for local catalogs
		// with long category names. Size the viewport after wrapping the rows.
		m.menu.Title(ansi.Truncate(m.page.title, m.listWidth(), "…")).Height(0)
	}
}

func (m *picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.detailsOffset = 0
		m.resize()
		return m, nil
	case tea.KeyMsg:
		if m.menu != nil {
			if _, ok := m.menu.Hovered(); !ok {
				// Huh's wraparound Up/End navigation expects a nonempty list.
				switch msg.Type {
				case tea.KeyUp, tea.KeyEnd, tea.KeyCtrlP, tea.KeyCtrlK:
					return m, nil
				}
			}
		}
		switch msg.Type {
		case tea.KeyCtrlC:
			return m, tea.Quit
		case tea.KeyShiftTab:
			if m.flow.step == categoryStep {
				return m, nil
			}
			m.flow.back()
			m.open()
			return m, m.field.Focus()
		case tea.KeyPgDown, tea.KeyPgUp:
			if msg.Type == tea.KeyPgUp {
				m.detailsOffset = max(0, m.detailsOffset-1)
			} else {
				m.detailsOffset++
			}
			return m, nil
		case tea.KeyEnter:
			if m.tooSmall() {
				return m, nil
			}
			value := m.page.value
			if m.menu != nil {
				var ok bool
				value, ok = m.menu.Hovered()
				if !ok {
					return m, nil
				}
			}
			if err := m.flow.submit(value); err != nil {
				m.problem = err.Error()
				return m, nil
			}
			if m.flow.step == complete {
				return m, tea.Quit
			}
			m.open()
			return m, m.field.Focus()
		}
		m.problem, m.detailsOffset = "", 0
	}
	_, cmd := m.field.Update(msg)
	return m, cmd
}

func (m *picker) tooSmall() bool { return m.width < 24 || m.height < 8 }

func (m *picker) centered(block string) string {
	width, height := lipgloss.Size(block)
	return lipgloss.NewStyle().
		MarginLeft(max(0, m.width-width) / 2).
		MarginTop(max(0, m.height-height) / 2).
		Render(block)
}

func (m *picker) View() string {
	if m.tooSmall() {
		width := max(1, m.width-1)
		message := ansi.Wrap("Enlarge terminal to 24 × 8. Ctrl+C cancels.", width, "")
		return m.centered(message)
	}
	width := m.contentWidth()
	panel := m.panel()
	footer := "Enter select"
	if m.menu != nil {
		footer = "↑↓ move   / filter   " + footer
	}
	if m.flow.step != categoryStep {
		footer += "   Shift+Tab back"
	}
	footer += "   Ctrl+C cancel"
	if m.height < 12 && width < 66 {
		footer = "Enter · ⇧Tab back · ^C"
	}
	footer = ansi.Wrap(footer, width, "")
	// For a short screen keep room for both the selected row and its details.
	room := m.height - panel.GetVerticalFrameSize() - lipgloss.Height(footer) - 1
	var body string
	if m.menu == nil {
		body = m.page.title + "\n" + m.field.View()
	} else {
		title, options, _ := strings.Cut(m.field.View(), "\n")
		body = title + "\n" + m.menuBody(options, room-1)
	}
	if m.problem != "" {
		body += "\n" + ansi.Wrap(m.problem, width, "")
	}
	bodyRows := strings.Split(body, "\n")
	bodyRows = bodyRows[:min(len(bodyRows), room)]
	block := panel.Render(strings.Join(bodyRows, "\n") + "\n\n" + footer)
	return m.centered(block)
}

func (m *picker) menuBody(options string, room int) string {
	id, ok := m.menu.Hovered()
	if !ok {
		return "No matches"
	}
	preview := m.page.previews[id]
	if m.page.description != "" {
		preview = m.page.description
	}
	listWidth := m.listWidth()
	detailWidth := listWidth
	if m.widePreview() {
		detailWidth = m.contentWidth() - listWidth - 2
	}
	detailRows := strings.Split(ansi.Wrap(preview, detailWidth, ""), "\n")
	listRoom, detailRoom := room, room
	if preview != "" && !m.widePreview() {
		detailRoom = min(len(detailRows), max(2, room-3))
		if m.flow.step == reviewStep {
			detailRoom = min(len(detailRows), max(1, room-len(m.page.options)))
		}
		listRoom = max(1, room-detailRoom)
	}
	rows := strings.Split(strings.TrimRight(options, " \n"), "\n")
	cursor := slices.IndexFunc(rows, func(row string) bool { return strings.HasPrefix(ansi.Strip(row), selectedPrefix) })
	top := max(0, cursor-listRoom+1)
	list := strings.Join(rows[top:min(len(rows), top+listRoom)], "\n")
	if preview == "" {
		return list
	}
	var detail string
	if len(detailRows) > detailRoom {
		detailRoom--
		m.detailsOffset = min(m.detailsOffset, len(detailRows)-detailRoom)
		detail = strings.Join(detailRows[m.detailsOffset:m.detailsOffset+detailRoom], "\n") + "\nPgUp/PgDn · more"
	} else {
		detail = strings.Join(detailRows, "\n")
	}
	if m.widePreview() {
		return lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(listWidth+2).Render(list), detail)
	}
	if m.flow.step == reviewStep {
		return detail + "\n" + list
	}
	return list + "\n" + detail
}
