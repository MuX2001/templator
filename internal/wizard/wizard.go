// Package wizard collects the choices needed for workspace generation.
package wizard

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/muesli/termenv"

	"templator/internal/catalog"
	"templator/internal/generator"
)

type Selection struct{ Dir, Template, Palette string }

type step int

const (
	categoryStep step = iota
	starterStep
	paletteStep
	locationStep
	pathStep
	reviewStep
	complete
)

// Both interfaces submit the same pages. Browsing a menu only changes the
// committed selection on Enter, so going back cannot select a different item.
type flow struct {
	catalog        *catalog.Catalog
	profile        termenv.Profile
	step           step
	selection      Selection
	category, mode string
	paths          map[string]string
}

type page struct {
	title, description, value string
	options                   []huh.Option[string]
	previews                  map[string]string
}

func Collect(c *catalog.Catalog, in io.Reader, out io.Writer, profile termenv.Profile) (Selection, error) {
	f := &flow{catalog: c, profile: profile, mode: "current", paths: make(map[string]string)}
	if profile == termenv.Ascii {
		if err := f.runNumbered(in, out); err != nil {
			return Selection{}, err
		}
	} else {
		picker := newPicker(f)
		_, err := tea.NewProgram(picker, tea.WithAltScreen(), tea.WithInput(in), tea.WithOutput(out)).Run()
		if err != nil {
			return Selection{}, err
		}
		if f.step != complete {
			return Selection{}, huh.ErrUserAborted
		}
	}
	return f.selection, nil
}

func (f *flow) page() page {
	c, s := f.catalog, f.selection
	switch f.step {
	case categoryStep:
		categories := map[string]bool{}
		for _, t := range c.Templates {
			categories[t.Category] = true
		}
		return page{title: "Workflow category", options: huh.NewOptions(slices.Sorted(maps.Keys(categories))...), value: f.category}
	case starterStep:
		p := page{title: "Starter · " + f.category, value: s.Template, previews: make(map[string]string)}
		for _, t := range c.Templates {
			if t.Category == f.category {
				p.options = append(p.options, huh.NewOption(t.Name, t.ID))
				p.previews[t.ID] = t.ID + "\n" + details(t)
			}
		}
		slices.SortFunc(p.options, func(a, b huh.Option[string]) int {
			return cmp.Or(strings.Compare(a.Key, b.Key), strings.Compare(a.Value, b.Value))
		})
		return p
	case paletteStep:
		p := page{title: "Palette · " + c.Templates[s.Template].Name, value: s.Palette}
		for _, id := range c.Templates[s.Template].Palettes {
			pal := c.Palettes[id]
			p.options = append(p.options, huh.NewOption(pal.Name+" ("+id+")"+swatches(f.profile, pal.Tokens), id))
		}
		return p
	case locationStep:
		return page{title: "Project location", value: f.mode, options: []huh.Option[string]{
			huh.NewOption("Current directory", "current"),
			huh.NewOption("New directory", "new"),
			huh.NewOption("Relative or absolute path", "path"),
		}}
	case pathStep:
		title := "Destination path"
		if f.mode == "new" {
			title = "New directory name"
		}
		return page{title: title, value: f.paths[f.mode]}
	case reviewStep:
		return page{title: "Review project", description: fmt.Sprintf("Destination: %s\nStarter: %s (%s)\nPalette: %s (%s)", s.Dir, c.Templates[s.Template].Name, s.Template, c.Palettes[s.Palette].Name, s.Palette),
			options: []huh.Option[string]{huh.NewOption("Create project", "create"), huh.NewOption("Change starter", "change")}}
	}
	panic("no page after confirmation")
}

func details(t catalog.Template) string {
	var requirements []string
	for _, r := range t.Requirements {
		requirements = append(requirements, r.Label())
	}
	return fmt.Sprintf("%s\n%s · Outputs: %s\nRequires %s", t.Description, t.Backend, strings.Join(t.Outputs, ", "), strings.Join(requirements, ", "))
}

func (f *flow) submit(value string) error {
	switch f.step {
	case categoryStep:
		f.category, f.step = value, starterStep
	case starterStep:
		t := f.catalog.Templates[value]
		f.selection.Template = value
		if !slices.Contains(t.Palettes, f.selection.Palette) {
			f.selection.Palette = t.DefaultPalette
		}
		f.step = paletteStep
		if len(t.Palettes) == 1 {
			f.step = locationStep
		}
	case paletteStep:
		f.selection.Palette, f.step = value, locationStep
	case locationStep:
		f.mode = value
		if value == "current" {
			return f.resolve(".")
		}
		f.step = pathStep
	case pathStep:
		f.paths[f.mode] = value
		return f.resolve(value)
	case reviewStep:
		switch value {
		case "create":
			f.step = complete
		case "change":
			f.step = starterStep
		default:
			return fmt.Errorf("select a review action")
		}
	}
	return nil
}

func (f *flow) resolve(path string) error {
	abs, err := generator.ResolveDestination(path)
	if err != nil {
		return err
	}
	if f.mode == "new" {
		if !catalog.ValidPath(path) || filepath.Base(path) != path {
			return fmt.Errorf("enter a directory name")
		}
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			return fmt.Errorf("choose an unused directory name")
		}
	}
	f.selection.Dir, f.step = abs, reviewStep
	return nil
}

func (f *flow) back() {
	switch f.step {
	case starterStep:
		f.step = categoryStep
	case paletteStep:
		f.step = starterStep
	case locationStep:
		f.step = starterStep
		if len(f.catalog.Templates[f.selection.Template].Palettes) > 1 {
			f.step = paletteStep
		}
	case pathStep:
		f.step = locationStep
	case reviewStep:
		f.step = locationStep
		if f.mode != "current" {
			f.step = pathStep
		}
	}
}

var hexColor = regexp.MustCompile("^#[[:xdigit:]]{6}$")

func swatches(profile termenv.Profile, tokens map[string]any) string {
	if profile == termenv.Ascii {
		return ""
	}
	var b strings.Builder
	var visit func(any)
	visit = func(value any) {
		switch v := value.(type) {
		case map[string]any:
			for _, k := range slices.Sorted(maps.Keys(v)) {
				visit(v[k])
			}
		case []any:
			for _, item := range v {
				visit(item)
			}
		case string:
			if hexColor.MatchString(v) {
				b.WriteString(" " + profile.String("██").Foreground(profile.Color(v)).String())
			}
		}
	}
	visit(tokens)
	return b.String()
}
