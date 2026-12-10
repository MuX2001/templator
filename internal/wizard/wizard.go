// Package wizard collects the three choices needed for workspace generation.
package wizard

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/muesli/termenv"

	"templator/internal/catalog"
	"templator/internal/generator"
)

type Selection struct{ Dir, Template, Palette string }

type prompts struct {
	in      io.Reader
	out     io.Writer
	plain   *lineInput
	profile termenv.Profile
}

// Huh's accessible fields each use a fresh scanner. Deliver one line at a
// time so pasted answers survive field boundaries and EOF cancels the wizard.
type lineInput struct {
	reader *bufio.Reader
	err    error
}

func (in *lineInput) Read(p []byte) (int, error) {
	for i := range p {
		b, err := in.reader.ReadByte()
		if err != nil {
			in.err = err
			return i, err
		}
		p[i] = b
		if b == '\n' {
			return i + 1, nil
		}
	}
	return len(p), nil
}

func (p prompts) ask(field huh.Field) error {
	return p.askWithPreview(field, nil)
}

func (p prompts) askWithPreview(field huh.Field, descriptions map[string]string) error {
	if p.plain != nil {
		field.WithTheme(&huh.Theme{})
		if err := field.RunAccessible(p.out, p.plain); err != nil {
			return err
		}
		if p.plain.err != nil {
			return fmt.Errorf("wizard input ended: %w", p.plain.err)
		}
		fmt.Fprintln(p.out)
		return nil
	}
	group := huh.NewGroup(field)
	layout := &promptLayout{group: group, descriptions: descriptions}
	return layout.form().WithInput(p.in).WithOutput(p.out).Run()
}

func Collect(c *catalog.Catalog, in io.Reader, out io.Writer, profile termenv.Profile) (Selection, error) {
	p := prompts{in: in, out: out, profile: profile}
	if profile == termenv.Ascii {
		p.plain = &lineInput{reader: bufio.NewReader(in)}
	}
	var s Selection
	dir, err := p.location()
	if err != nil {
		return s, err
	}
	s.Dir = dir

	categories := map[string]bool{}
	for _, t := range c.Templates {
		categories[t.Category] = true
	}
	var category string
	if err := p.ask(huh.NewSelect[string]().Title("Workflow category").
		Options(huh.NewOptions(slices.Sorted(maps.Keys(categories))...)...).Value(&category)); err != nil {
		return s, err
	}
	var templates []huh.Option[string]
	descriptions := make(map[string]string)
	for _, id := range slices.Sorted(maps.Keys(c.Templates)) {
		t := c.Templates[id]
		if t.Category != category {
			continue
		}
		label := t.Name + " (" + id + ")"
		descriptions[id] = details(t)
		if p.plain != nil {
			label += "\n   " + descriptions[id]
		}
		templates = append(templates, huh.NewOption(label, id))
	}
	field := huh.NewSelect[string]().Title("Template").Options(templates...).Value(&s.Template)
	if err := p.askWithPreview(field, descriptions); err != nil {
		return s, err
	}

	t := c.Templates[s.Template]
	var palettes []huh.Option[string]
	for _, id := range t.Palettes {
		pal := c.Palettes[id]
		label := pal.Name + " (" + id + ")" + swatches(p.profile, pal.Tokens)
		if p.plain != nil && id == t.DefaultPalette {
			label += " [default]"
		}
		palettes = append(palettes, huh.NewOption(label, id))
	}
	s.Palette = t.DefaultPalette
	err = p.ask(huh.NewSelect[string]().Title("Palette").Options(palettes...).Value(&s.Palette))
	return s, err
}

func details(t catalog.Template) string {
	requirements := make([]string, 0, len(t.Requirements))
	for _, r := range t.Requirements {
		requirements = append(requirements, r.Label())
	}
	return fmt.Sprintf("%s\n%s · %s\nRequires %s", t.Description, t.Backend, strings.Join(t.Outputs, ", "), strings.Join(requirements, ", "))
}

func (p prompts) location() (string, error) {
	var mode string
	for {
		err := p.ask(huh.NewSelect[string]().Title("Project location").Options(
			huh.NewOption("Current directory", "current"),
			huh.NewOption("New directory", "new"),
			huh.NewOption("Relative or absolute path", "path"),
		).Value(&mode))
		if err != nil {
			return "", err
		}
		dir := "."
		if mode != "current" {
			title := "Destination path"
			if mode == "new" {
				title = "New directory name"
			}
			dir = ""
			err := p.ask(huh.NewInput().Title(title).Value(&dir).Validate(func(value string) error {
				if _, err := generator.ResolveDestination(value); err != nil {
					return err
				}
				if mode == "new" {
					if !catalog.ValidPath(value) || filepath.Base(value) != value {
						return fmt.Errorf("enter a directory name")
					}
					if _, err := os.Lstat(value); !os.IsNotExist(err) {
						return fmt.Errorf("choose an unused directory name")
					}
				}
				return nil
			}))
			if err != nil {
				return "", err
			}
		}
		abs, err := generator.ResolveDestination(dir)
		if err == nil {
			return abs, nil
		}
		fmt.Fprintln(p.out, err)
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
