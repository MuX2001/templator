package wizard

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

func TestMenuArrowNavigation(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	var labels []string
	descriptions := make(map[string]string)
	for i := range 8 {
		label := fmt.Sprintf("Choice %d", i)
		labels = append(labels, label)
		descriptions[label] = fmt.Sprintf("Preview %d", i) + strings.Repeat("\nDetails", i%3)
	}
	field := huh.NewSelect[string]().Title("Template").Options(huh.NewOptions(labels...)...)
	layout := &promptLayout{group: huh.NewGroup(field), descriptions: descriptions}
	form := layout.form()
	form.Init()
	// Shrink and grow the same menu, navigating down and back up each time.
	for _, height := range []int{24, 10, 24} {
		form.Update(layout.windowSize(form, tea.WindowSizeMsg{Width: 60, Height: height}))
		verify := func(selected int) {
			t.Helper()
			view := ansi.Strip(form.View())
			visible := min(len(labels), height-6) // title, three preview rows, gap, help
			if strings.Count(view, "Choice ") != visible || strings.Count(view, "> Choice ") != 1 ||
				!strings.Contains(view, "> "+labels[selected]) || !strings.Contains(view, descriptions[labels[selected]]) {
				t.Fatalf("height %d, selection %d:\n%s", height, selected, view)
			}
			for _, row := range strings.Split(view, "\n") {
				if ansi.StringWidth(row) >= 60 {
					t.Fatalf("row reaches the right edge: %q", row)
				}
			}
		}
		verify(0)
		for i := 1; i < len(labels); i++ {
			form.Update(tea.KeyMsg{Type: tea.KeyDown})
			verify(i)
		}
		for i := len(labels) - 2; i >= 0; i-- {
			form.Update(tea.KeyMsg{Type: tea.KeyUp})
			verify(i)
		}
	}
	form.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	form.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("7")})
	view := ansi.Strip(form.View())
	if strings.Contains(view, "Choice 0") || !strings.Contains(view, "> Choice 7") || !strings.Contains(view, "Preview 7") {
		t.Fatalf("filtered menu:\n%s", view)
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
