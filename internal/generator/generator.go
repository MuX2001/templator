// Package generator materializes native workspaces without invoking their toolchains.
package generator

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"text/template"
	"unicode/utf8"

	"templator/internal/catalog"
)

type entry struct {
	name string
	dir  bool
	data []byte
}

func plan(t catalog.Template, p catalog.Palette) ([]entry, error) {
	entries := map[string]entry{}
	add := func(e entry) error {
		if !catalog.ValidPath(e.name) {
			return fmt.Errorf("invalid workspace path %q", e.name)
		}
		for {
			key := strings.ToLower(e.name)
			if old, ok := entries[key]; ok {
				if old.dir && e.dir && old.name == e.name {
					return nil
				}
				return fmt.Errorf("conflicting workspace path %q", e.name)
			}
			entries[key] = e
			parent := path.Dir(e.name)
			if parent == "." {
				return nil
			}
			e = entry{name: parent, dir: true}
		}
	}

	// Only expose metadata to templates. File systems and native commands are
	// never callable from substitution expressions.
	context := struct {
		TemplateID, PaletteID string
		Tokens                map[string]any
	}{t.ID, p.ID, p.Tokens}
	err := fs.WalkDir(t.Workspace, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || name == "." {
			return err
		}
		if d.IsDir() {
			return add(entry{name: name, dir: true})
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("unsupported source file %q", name)
		}
		data, err := fs.ReadFile(t.Workspace, name)
		if err != nil {
			return err
		}
		if slices.Contains(t.RenderFiles, name) {
			if !utf8.Valid(data) || bytes.ContainsFunc(data, func(r rune) bool { return r < ' ' && !strings.ContainsRune("\t\r\n", r) }) {
				return fmt.Errorf("%s: render_files requires UTF-8 text", name)
			}
			tmpl, err := template.New(name).Delims("<%", "%>").Option("missingkey=error").Parse(string(data))
			if err != nil {
				return err
			}
			var b bytes.Buffer
			if err = tmpl.Execute(&b, context); err != nil {
				return err
			}
			data = b.Bytes()
		}
		return add(entry{name: name, data: data})
	})
	if err != nil {
		return nil, err
	}
	// A local catalog may have changed since discovery. Verify that the
	// planned skeleton actually includes each required file before writing it.
	for _, name := range append(slices.Clone(t.RenderFiles), t.Entrypoint) {
		e, ok := entries[strings.ToLower(name)]
		if !ok || e.dir || e.name != name {
			return nil, fmt.Errorf("missing required workspace file %q", name)
		}
	}
	for src, dst := range p.Assets {
		if err := catalog.Regular(p.Files, src); err != nil {
			return nil, err
		}
		data, err := fs.ReadFile(p.Files, src)
		if err != nil {
			return nil, err
		}
		if err = add(entry{name: dst, data: data}); err != nil {
			return nil, err
		}
	}
	out := make([]entry, 0, len(entries))
	for _, e := range entries {
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, nil
}

// destination finds the existing directory from which Generate can safely
// create the remaining components. It performs no writes.
func destination(dest string) (string, string, []string, error) {
	if strings.TrimSpace(dest) == "" {
		return "", "", nil, fmt.Errorf("empty destination path")
	}
	abs, err := filepath.Abs(dest)
	if err != nil {
		return "", "", nil, err
	}
	// Anchor all operations in an existing directory. Track newly created
	// destination parents too, so an unsuccessful run can undo its own writes.
	anchor := abs
	var missing []string
	for {
		info, err := os.Lstat(anchor)
		if err == nil {
			if !info.IsDir() {
				return "", "", nil, fmt.Errorf("expected destination directory at %s", anchor)
			}
			break
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(anchor) == anchor {
			return "", "", nil, err
		}
		missing = append(missing, anchor)
		anchor = filepath.Dir(anchor)
	}
	return abs, anchor, missing, nil
}

func ResolveDestination(dest string) (string, error) {
	abs, anchor, missing, err := destination(dest)
	if err != nil {
		return "", err
	}
	if len(missing) != 0 {
		if err := canCreateSubdirectory(anchor); err != nil {
			return "", fmt.Errorf("cannot create a directory under %s: %w", anchor, err)
		}
	}
	root, err := os.OpenRoot(anchor)
	if err != nil {
		return "", err
	}
	return abs, root.Close()
}

func Generate(t catalog.Template, p catalog.Palette, dest string) (err error) {
	entries, err := plan(t, p)
	if err != nil {
		return err
	}
	_, anchor, missing, err := destination(dest)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(anchor)
	if err != nil {
		return err
	}
	defer root.Close()
	// Open a new root at each newly created directory. In particular, file
	// creation stays confined to the selected workspace, even on a first run.
	for _, dir := range slices.Backward(missing) {
		name := filepath.Base(dir)
		if err := root.Mkdir(name, 0755); err != nil {
			return err
		}
		defer func(parent *os.Root) {
			if err != nil {
				err = errors.Join(err, parent.Remove(name))
			}
		}(root)
		root, err = root.OpenRoot(name)
		if err != nil {
			return err
		}
		defer root.Close()
	}
	return materialize(root, entries)
}

func materialize(root *os.Root, entries []entry) (err error) {
	// Directories precede their children. Lstat also catches dangling links.
	for _, e := range entries {
		info, err := root.Lstat(e.name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !e.dir || !info.IsDir() {
			return fmt.Errorf("destination collision at %s", e.name)
		}
	}
	var created []string
	defer func() {
		if err != nil {
			for _, name := range slices.Backward(created) {
				if cleanup := root.Remove(name); cleanup != nil {
					err = errors.Join(err, cleanup)
				}
			}
		}
	}()
	for _, e := range entries {
		if e.dir {
			err := root.Mkdir(e.name, 0755)
			if errors.Is(err, fs.ErrExist) {
				info, check := root.Lstat(e.name)
				if check != nil {
					return check
				}
				if !info.IsDir() {
					return fmt.Errorf("destination collision at %s", e.name)
				}
				continue
			}
			if err != nil {
				return err
			}
			created = append(created, e.name)
			continue
		}
		f, err := root.OpenFile(e.name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return err
		}
		created = append(created, e.name)
		_, err = f.Write(e.data)
		if err = errors.Join(err, f.Close()); err != nil {
			return err
		}
	}
	return nil
}
