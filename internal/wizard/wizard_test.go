package wizard

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"templator/assets"
	"templator/internal/catalog"
)

func testPicker(t *testing.T) *picker {
	t.Helper()
	c, err := catalog.Load(assets.Files)
	if err != nil {
		t.Fatal(err)
	}
	m := newPicker(&flow{catalog: c, mode: "current", profile: termenv.TrueColor, paths: make(map[string]string)})
	m.Init()
	return m
}

func press(m *picker, key tea.KeyType) { m.Update(tea.KeyMsg{Type: key}) }

func typeText(m *picker, text string) {
	for _, r := range text {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func TestMenuArrowNavigation(t *testing.T) {
	m := testPicker(t)
	press(m, tea.KeyEnter)
	for _, size := range []tea.WindowSizeMsg{{Width: 110, Height: 24}, {Width: 52, Height: 12}, {Width: 110, Height: 24}} {
		m.Update(size)
		press(m, tea.KeyHome)
		for i := range m.page.options {
			view := ansi.Strip(m.View())
			opt := m.page.options[i]
			lines := strings.Split(view, "\n")
			if len(lines) > size.Height || !strings.Contains(view, "> "+opt.Key) || !strings.Contains(view, opt.Value) {
				t.Fatalf("%v: missing selection/preview %s:\n%s", size, opt.Value, view)
			}
			for _, line := range lines {
				if ansi.StringWidth(line) >= size.Width {
					t.Fatalf("overwide row %q", line)
				}
			}
			title := slices.IndexFunc(lines, func(line string) bool { return strings.Contains(line, m.page.title) })
			if title < 0 || title+1 == len(lines) || strings.Contains(lines[title+1], opt.Value) != (size.Width >= 88) {
				t.Fatalf("misplaced preview:\n%s", view)
			}
			press(m, tea.KeyDown)
		}
	}
	typeText(m, "/journal")
	if v := ansi.Strip(m.View()); !strings.Contains(v, "> IEEE journal paper") || strings.Contains(v, "IEEE conference paper") {
		t.Fatal(v)
	}
	press(m, tea.KeyEnter)
	if m.flow.step != locationStep || m.flow.selection.Palette != "native" {
		t.Fatal(m.flow)
	}
}

func TestWizardPanelCentersAfterResize(t *testing.T) {
	m := testPicker(t)
	verify := func() {
		t.Helper()
		rows := strings.Split(ansi.Strip(m.View()), "\n")
		top, bottom, left, right := m.height, -1, m.width, -1
		for y, row := range rows {
			content := strings.TrimRight(row, " ")
			if content == "" {
				continue
			}
			top, bottom = min(top, y), max(bottom, y)
			left = min(left, len(row)-len(strings.TrimLeft(row, " ")))
			right = max(right, ansi.StringWidth(content)-1)
		}
		horizontal := left - (m.width - 1 - right)
		vertical := top - (m.height - 1 - bottom)
		if bottom < 0 || horizontal < -1 || horizontal > 1 || vertical < -1 || vertical > 1 {
			t.Fatalf("unbalanced panel at %d×%d, bounds (%d,%d)–(%d,%d):\n%s",
				m.width, m.height, left, top, right, bottom, strings.Join(rows, "\n"))
		}
	}
	for _, size := range []tea.WindowSizeMsg{{Width: 140, Height: 40}, {Width: 52, Height: 18}, {Width: 128, Height: 32}} {
		m.Update(size)
		verify()
		press(m, tea.KeyEnter)
		verify()
		press(m, tea.KeyShiftTab)
	}
}

func TestEmptySearchAndShortPreview(t *testing.T) {
	m := testPicker(t)
	press(m, tea.KeyEnter)
	typeText(m, "/absent")
	press(m, tea.KeyUp)
	press(m, tea.KeyEnter)
	if m.flow.step != starterStep || !strings.Contains(m.View(), "No matches") {
		t.Fatal(m.View())
	}
	press(m, tea.KeyEsc)
	typeText(m, "/IEEE journal")
	m.Update(tea.WindowSizeMsg{Width: 38, Height: 10})
	if !strings.Contains(m.View(), "PgUp/PgDn") {
		t.Fatal(m.View())
	}
	for range 20 {
		press(m, tea.KeyPgDown)
		_ = m.View()
	}
	if !strings.Contains(m.View(), "IEEEtran.bst") {
		t.Fatal(m.View())
	}
}

func TestChangeStarterBeforeCreating(t *testing.T) {
	m := testPicker(t)
	press(m, tea.KeyEnter)
	typeText(m, "/IEEE conference")
	press(m, tea.KeyEnter)
	press(m, tea.KeyDown) // new directory
	press(m, tea.KeyEnter)
	t.Chdir(t.TempDir())
	typeText(m, "paper")
	press(m, tea.KeyEnter)
	dir, err := filepath.Abs("paper")
	if err != nil {
		t.Fatal(err)
	}
	checkReview := func(id string) {
		t.Helper()
		view := ansi.Strip(m.View())
		// Join wrapped content across the sides of the centered panel.
		content := strings.Join(strings.Fields(strings.ReplaceAll(view, "│", "")), "")
		for _, want := range []string{dir, id, "Upstream design (native)", "> Create project"} {
			if !strings.Contains(content, strings.ReplaceAll(want, " ", "")) {
				t.Fatalf("missing %s:\n%s", want, view)
			}
		}
	}
	checkReview("latex-conf-paper")
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter) // change starter
	press(m, tea.KeyDown)  // journal follows conference
	press(m, tea.KeyEnter)
	press(m, tea.KeyEnter) // retained location mode
	press(m, tea.KeyEnter) // retained name
	checkReview("latex-journal-paper")
	press(m, tea.KeyShiftTab)
	if m.flow.step != pathStep || m.page.value != "paper" {
		t.Fatal(m.page)
	}
}

func TestChangingStarterRetainsCompatiblePalette(t *testing.T) {
	m := testPicker(t)
	press(m, tea.KeyEnd) // presentations
	press(m, tea.KeyEnter)
	typeText(m, "/Scholarly")
	press(m, tea.KeyEnter)
	typeText(m, "/Academic blue")
	press(m, tea.KeyEnter)
	press(m, tea.KeyShiftTab)
	press(m, tea.KeyShiftTab)
	press(m, tea.KeyDown) // technical
	press(m, tea.KeyEnter)
	if m.flow.step != paletteStep || m.page.value != "academic-blue" {
		t.Fatal(m.page)
	}
	press(m, tea.KeyShiftTab)
	press(m, tea.KeyHome) // fixed native Beamer
	press(m, tea.KeyEnter)
	if m.flow.step != locationStep || m.flow.selection.Palette != "native" {
		t.Fatal(m.page)
	}
}

func TestSwatches(t *testing.T) {
	// Use the stroke token from the embedded Excalidraw scene.
	const stroke = "#1e1e1e"
	tokens := map[string]any{"diagram": map[string]any{"connector": stroke}, "categorical": []any{stroke}, "colormap": "viridis"}
	got := swatches(termenv.TrueColor, tokens)
	if strings.Count(got, "38;2;30;30;30") != 2 || strings.Count(got, "██") != 2 {
		t.Fatal(got)
	}
	if got := swatches(termenv.Ascii, tokens); got != "" {
		t.Fatalf("plain swatch: %q", got)
	}
	if got := swatches(termenv.TrueColor, nil); got != "" {
		t.Fatalf("native swatch: %q", got)
	}
}
