// Package catalog loads declarative workspace descriptions from embedded or local files.
package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

type Requirement struct {
	Name          string
	Command       string
	Args          []string
	Expect        string
	InstallDir    string `toml:"install_dir"`
	LocalPath     string `toml:"local_path"`
	Manual        string
	PythonPackage string `toml:"python_package"`
	Outputs       []string
}

func (r Requirement) Label() string {
	name := r.Name
	if name == "" {
		name = r.Command
		if r.Expect == "nonempty_stdout" {
			name += " " + strings.Join(r.Args, " ")
		}
	}
	if len(r.Outputs) != 0 {
		name += " (" + strings.Join(r.Outputs, ", ") + ")"
	}
	return name
}

type Instruction struct{ Name, Command string }
type Provenance struct{ Source, Version, License string }

type Template struct {
	Schema         int `toml:"schema_version"`
	ID             string
	Name           string
	Category       string
	Backend        string
	Description    string
	Entrypoint     string
	Outputs        []string
	Palettes       []string
	DefaultPalette string   `toml:"default_palette"`
	RenderFiles    []string `toml:"render_files"`
	Requirements   []Requirement
	Instructions   []Instruction
	Provenance     Provenance
	Workspace      fs.FS `toml:"-"`
}

type Palette struct {
	Schema      int `toml:"schema_version"`
	ID          string
	Name        string
	Source      string
	Version     string
	License     string
	Appearance  string
	Limitations string
	Tokens      map[string]any
	// Assets map files relative to the palette directory to workspace paths.
	Assets map[string]string
	Files  fs.FS `toml:"-"`
}

type Catalog struct {
	Templates map[string]Template
	Palettes  map[string]Palette
}

var identifier = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")

// ValidPath accepts portable slash-separated workspace names.
func ValidPath(name string) bool {
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, `\:<>"|?*`) {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") || strings.ContainsFunc(part, func(r rune) bool { return r < 32 }) {
			return false
		}
		stem, _, _ := strings.Cut(strings.ToUpper(part), ".")
		switch stem {
		case "CON", "NUL", "AUX", "PRN", "CONIN$", "CONOUT$":
			return false
		}
		if (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && len([]rune(stem)) == 4 && strings.ContainsRune("123456789¹²³", []rune(stem)[3]) {
			return false
		}
	}
	return filepath.IsLocal(filepath.FromSlash(name))
}

func Load(files fs.FS) (*Catalog, error) {
	c := &Catalog{Templates: map[string]Template{}, Palettes: map[string]Palette{}}
	if err := c.add(files, "templates"); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Catalog) AddLocal(files fs.FS) error {
	if info, err := fs.Stat(files, "templates"); err == nil && info.IsDir() {
		return c.add(files, "templates")
	}
	return c.add(files, ".")
}

func decode(files fs.FS, name string, v any) error {
	data, err := fs.ReadFile(files, name)
	if err != nil {
		return err
	}
	if err = toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// Regular rejects links in manifest-specified resources, including their parents.
func Regular(files fs.FS, name string) error {
	if !ValidPath(name) {
		return fmt.Errorf("invalid resource path %q", name)
	}
	for current := name; current != "."; current = path.Dir(current) {
		info, err := fs.Lstat(files, current)
		if err != nil {
			return err
		}
		if current == name && !info.Mode().IsRegular() || current != name && !info.IsDir() {
			return fmt.Errorf("invalid resource %q", current)
		}
	}
	return nil
}

func (c *Catalog) loadPalettes(files fs.FS) error {
	dirs, err := fs.ReadDir(files, "palettes")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, d := range dirs {
		if !d.IsDir() {
			return fmt.Errorf("expected palette directory: %s", d.Name())
		}
		dir := path.Join("palettes", d.Name())
		var p Palette
		manifest := path.Join(dir, "palette.toml")
		if err := Regular(files, manifest); err != nil {
			return err
		}
		if err := decode(files, manifest, &p); err != nil {
			return err
		}
		if p.Schema != 1 || !identifier.MatchString(p.ID) || p.Name == "" || p.Source == "" || p.Version == "" || p.License == "" {
			return fmt.Errorf("%s: incomplete palette metadata", dir)
		}
		if _, ok := c.Palettes[p.ID]; ok {
			return fmt.Errorf("duplicate palette ID %q", p.ID)
		}
		p.Files, err = fs.Sub(files, dir)
		if err != nil {
			return err
		}
		for src, dst := range p.Assets {
			if err := Regular(p.Files, src); err != nil {
				return err
			}
			if !ValidPath(dst) {
				return fmt.Errorf("invalid palette destination %q", dst)
			}
		}
		c.Palettes[p.ID] = p
	}
	return nil
}

func (c *Catalog) add(files fs.FS, base string) error {
	if base == "templates" {
		if err := c.loadPalettes(files); err != nil {
			return err
		}
	}
	count := 0
	err := fs.WalkDir(files, base, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("catalog link %q is unsupported", name)
		}
		if !d.IsDir() {
			return nil
		}
		manifest := path.Join(name, "template.toml")
		info, err := fs.Lstat(files, manifest)
		if errors.Is(err, fs.ErrNotExist) {
			if d.Name() == "workspace" {
				return fmt.Errorf("%s: missing sibling template.toml", name)
			}
			return nil
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: expected a regular file", manifest)
		}
		var t Template
		if err := decode(files, manifest, &t); err != nil {
			return err
		}
		dir := path.Join(name, "workspace")
		info, err = fs.Lstat(files, dir)
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("invalid workspace %s", dir)
		}
		t.Workspace, err = fs.Sub(files, dir)
		if err != nil {
			return err
		}
		if err := c.validate(t); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if _, ok := c.Templates[t.ID]; ok {
			return fmt.Errorf("duplicate template ID %q", t.ID)
		}
		c.Templates[t.ID] = t
		count++
		return fs.SkipDir // the workspace and its contents are native project inputs
	})
	if err == nil && count == 0 {
		return fmt.Errorf("no template.toml found in %s", base)
	}
	return err
}

func (c *Catalog) validate(t Template) error {
	if t.Schema != 1 || !identifier.MatchString(t.ID) {
		return fmt.Errorf("unsupported schema version %d or invalid ID %q", t.Schema, t.ID)
	}
	for _, value := range []string{t.Name, t.Category, t.Description, t.Backend, t.Provenance.Source, t.Provenance.Version, t.Provenance.License} {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("missing template metadata or provenance")
		}
	}
	if len(t.Outputs) == 0 || t.RenderFiles == nil || len(t.Requirements) == 0 || len(t.Instructions) == 0 {
		return fmt.Errorf("expected outputs, render_files, requirements and instructions")
	}
	if !slices.Contains(t.Palettes, t.DefaultPalette) {
		return fmt.Errorf("invalid default palette %q", t.DefaultPalette)
	}
	for _, p := range t.Palettes {
		if _, ok := c.Palettes[p]; !ok {
			return fmt.Errorf("unknown palette %q", p)
		}
	}
	for _, s := range t.Outputs {
		if strings.TrimSpace(s) == "" {
			return fmt.Errorf("empty output format")
		}
	}
	for _, i := range t.Instructions {
		if i.Command == "" || i.Name == "" {
			return fmt.Errorf("incomplete native instruction")
		}
	}
	for _, r := range t.Requirements {
		for _, output := range r.Outputs {
			if !slices.Contains(t.Outputs, output) {
				return fmt.Errorf("unknown requirement output %q", output)
			}
		}
		switch {
		case r.PythonPackage != "":
			if (r.Command != "python" && r.Command != "python3") || !identifier.MatchString(r.PythonPackage) || r.Name == "" ||
				r.Manual != "" || r.LocalPath != "" || r.InstallDir != "" || len(r.Args) != 0 || r.Expect != "" {
				return fmt.Errorf("invalid Python package requirement")
			}
		case r.Manual != "":
			if r.Name == "" || r.Command != "" || r.InstallDir != "" || r.LocalPath != "" || len(r.Args) != 0 || r.Expect != "" {
				return fmt.Errorf("invalid manual requirement")
			}
		case r.LocalPath != "" || r.InstallDir != "":
			if r.Name == "" || !ValidPath(r.InstallDir) || !ValidPath(r.LocalPath) || r.Command != "" || len(r.Args) != 0 || r.Expect != "" {
				return fmt.Errorf("invalid project-local requirement")
			}
		default:
			if strings.TrimSpace(r.Command) == "" || (len(r.Args) == 0) != (r.Expect == "") ||
				(r.Expect != "" && r.Expect != "nonempty_stdout" && r.Expect != "version") {
				return fmt.Errorf("invalid command requirement %q", r.Command)
			}
		}
	}
	for _, name := range append(slices.Clone(t.RenderFiles), t.Entrypoint) {
		if err := Regular(t.Workspace, name); err != nil {
			return err
		}
	}
	return nil
}

func (c *Catalog) Select(id, palette string) (Template, error) {
	t, ok := c.Templates[id]
	if !ok {
		return t, fmt.Errorf("unknown template %q", id)
	}
	if !slices.Contains(t.Palettes, palette) {
		return t, fmt.Errorf("palette %q is incompatible with template %q", palette, id)
	}
	return t, nil
}
