package main

import (
	"bytes"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"templator/assets"
	"templator/internal/catalog"
	"templator/internal/generator"
)

const manifest = `schema_version = 1
id = "fixture"
name = "Fixture"
category = "documents"
backend = "example"
description = "An offline test workspace"
entrypoint = "native.txt"
outputs = ["example"]
palettes = ["paper"]
default_palette = "paper"
render_files = ["style/config.txt"]
[provenance]
source = "test fixture"
version = "1"
license = "test fixture"
[[requirements]]
command = "unavailable-test-tool"
[[instructions]]
name = "Build"
command = "unavailable-test-tool native.txt"
`

const templateDir = "templates/documents/fixture/"
const paletteDir = "palettes/paper/"

func file(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func fixture() fstest.MapFS {
	const palette = `schema_version = 1
id = "paper"
name = "Paper"
source = "fixture"
version = "1"
license = "fixture"
[tokens]
primary = "paper-ink"
[assets]
"reference.bin" = "style/ref.bin"
`
	return fstest.MapFS{
		templateDir + "template.toml":              file(manifest),
		templateDir + "workspace/native.txt":       file("keep <% .DoesNotExist %> and {{ template }}"),
		templateDir + "workspace/style/config.txt": file("<% .TemplateID %> <% .PaletteID %> <% .Tokens.primary %> {{ vue }}"),
		templateDir + "workspace/.hidden":          file("\x00\xff\r\n"),
		paletteDir + "palette.toml":                file(palette),
		paletteDir + "reference.bin":               file("\xff<% .PaletteID %>\x00"),
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := fs.WalkDir(os.DirFS(root), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			files[name+"/"] = ""
			return nil
		}
		b, err := os.ReadFile(filepath.Join(root, name))
		files[name] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestFixtureGeneration(t *testing.T) {
	t.Setenv("PATH", "")
	c, err := catalog.Load(fixture())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Select("fixture", "native"); err == nil {
		t.Fatal("incompatible palette accepted")
	}
	template, err := c.Select("fixture", "paper")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"./": "", "style/": "", "native.txt": "keep <% .DoesNotExist %> and {{ template }}", "style/config.txt": "fixture paper paper-ink {{ vue }}", ".hidden": "\x00\xff\r\n", "style/ref.bin": "\xff<% .PaletteID %>\x00",
	}
	var first map[string]string
	for i := 0; i < 2; i++ {
		dir := filepath.Join(t.TempDir(), "new", "workspace")
		if err := generator.Generate(template, c.Palettes["paper"], dir); err != nil {
			t.Fatal(err)
		}
		got := snapshot(t, dir)
		if !maps.Equal(want, got) {
			t.Fatalf("unexpected workspace: %#v", got)
		}
		if i == 1 && !maps.Equal(first, got) {
			t.Fatal("repeated generation changed contents or paths")
		}
		first = got
	}
}

func TestCatalogValidation(t *testing.T) {
	for _, tc := range []struct{ name, from, to string }{
		{"unknown field", "schema_version", "format_version"}, {"bad schema", "schema_version = 1", "schema_version = 9"}, {"invalid TOML", "outputs = [", "outputs = ]"},
		{"missing entry", "entrypoint = \"native.txt\"", "entrypoint = \"missing\""}, {"missing render file", "style/config.txt", "missing"},
		{"default palette", "default_palette = \"paper\"", "default_palette = \"other\""}, {"unknown palette", "palettes = [\"paper\"]", "palettes = [\"paper\",\"other\"]"},
		{"incomplete metadata", "license = \"test fixture\"", "license = \"\""}, {"escaping entry", "native.txt", "../outside"},
		{"absolute render path", "style/config.txt", "/tmp/source"}, {"Windows path", "style/config.txt", "C:/absolute"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			f[templateDir+"template.toml"] = file(strings.Replace(manifest, tc.from, tc.to, 1))
			if _, err := catalog.Load(f); err == nil {
				t.Fatal("accepted invalid manifest")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		change func(fstest.MapFS)
	}{
		{"missing palette asset", func(f fstest.MapFS) { delete(f, paletteDir+"reference.bin") }},
		{"palette path escape", func(f fstest.MapFS) {
			f[paletteDir+"palette.toml"] = file(strings.ReplaceAll(string(f[paletteDir+"palette.toml"].Data), "style/ref.bin", "../escape"))
		}},
		{"duplicate template", func(f fstest.MapFS) {
			for n, b := range maps.Clone(f) {
				if strings.HasPrefix(n, templateDir) {
					f[strings.Replace(n, templateDir, "templates/other/copy/", 1)] = b
				}
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := fixture()
			tc.change(f)
			if _, err := catalog.Load(f); err == nil {
				t.Fatal("invalid catalog accepted")
			}
		})
	}
}

func TestPreflightLeavesDestinationUntouched(t *testing.T) {
	for _, kind := range []string{"existing file", "existing parent file", "render binary", "bad substitution", "palette collision", "source link", "destination link"} {
		t.Run(kind, func(t *testing.T) {
			f := fixture()
			dir := t.TempDir()
			outside := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "unrelated"), []byte("keep"), 0644); err != nil {
				t.Fatal(err)
			}
			switch kind {
			case "existing file", "existing parent file":
				name := "native.txt"
				if kind == "existing parent file" {
					name = "style"
				}
				if err := os.WriteFile(filepath.Join(dir, name), []byte("existing"), 0644); err != nil {
					t.Fatal(err)
				}
			case "render binary":
				f[templateDir+"workspace/style/config.txt"] = file("\x00<% .PaletteID %>")
			case "bad substitution":
				f[templateDir+"workspace/style/config.txt"] = file("<% .Tokens.missing %>")
			case "palette collision":
				f[templateDir+"workspace/style/ref.bin"] = file("skeleton")
			case "source link":
				f[templateDir+"workspace/link"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("../outside")}
			case "destination link":
				if err := os.Symlink(outside, filepath.Join(dir, "style")); err != nil {
					t.Skipf("cannot create test link: %v", err)
				}
			}
			// A symlink to an empty directory cannot be read as a file by snapshot.
			before, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			var contents map[string]string
			if kind != "destination link" {
				contents = snapshot(t, dir)
			}
			c, err := catalog.Load(f)
			if err != nil {
				t.Fatal(err)
			}
			if err := generator.Generate(c.Templates["fixture"], c.Palettes["paper"], dir); err == nil {
				t.Fatal("accepted invalid generation")
			}
			after, err := os.ReadDir(dir)
			if err != nil || len(after) != len(before) {
				t.Fatal("destination entries changed", err)
			}
			if contents != nil && !maps.Equal(contents, snapshot(t, dir)) {
				t.Fatal("destination contents changed")
			}
			if len(snapshot(t, outside)) != 1 {
				t.Fatal("wrote outside workspace")
			}
		})
	}
}

func TestEmbeddedCatalogAndCLI(t *testing.T) {
	t.Setenv("PATH", "")
	ids := []string{"latex-math-note", "beamer-academic", "slidev-scholarly", "plotting-matplotlib", "diagram-drawio", "diagram-excalidraw", "pandoc-eisvogel"}
	c, err := catalog.Load(assets.Files)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range ids {
		t.Run(id, func(t *testing.T) {
			dst := t.TempDir()
			if err := os.WriteFile(filepath.Join(dst, "unrelated"), []byte("keep"), 0644); err != nil {
				t.Fatal(err)
			}
			var summary bytes.Buffer
			if err := run([]string{"new", "--template", id, "--palette", "native", "--dir", dst}, &summary); err != nil {
				t.Fatal(err)
			}
			tpl := c.Templates[id]
			if !strings.Contains(summary.String(), tpl.Entrypoint) {
				t.Fatal("summary omits entrypoint")
			}
			for _, i := range tpl.Instructions {
				if !strings.Contains(summary.String(), i.Command) {
					t.Fatal("summary omits native instructions")
				}
			}
			got := snapshot(t, dst)
			if got["unrelated"] != "keep" {
				t.Fatal("modified unrelated file")
			}
			err := fs.WalkDir(tpl.Workspace, ".", func(name string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				b, err := fs.ReadFile(tpl.Workspace, name)
				if data, ok := got[name]; !ok || data != string(b) {
					t.Errorf("changed or missing %s", name)
				}
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, args := range [][]string{
		nil,
		{"new"},
		{"new", "--template", "latex-math-note"},
		{"new", "--template", "bad", "--palette", "native", "--dir", t.TempDir()},
		{"new", "--template", "latex-math-note", "--palette", "bad", "--dir", t.TempDir()},
		{"new", "--template", "latex-math-note", "--palette", "native", "--dir", t.TempDir(), "--templates-dir="},
	} {
		if err := run(args, io.Discard); err == nil {
			t.Errorf("accepted %q", args)
		}
	}
}

func TestLocalCatalogAndConflicts(t *testing.T) {
	t.Setenv("PATH", "")
	const id = "latex-math-note"
	local := t.TempDir()
	original, err := fs.Sub(assets.Files, "templates/documents/"+id)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(local, "documents", "custom")
	if err := os.CopyFS(path, original); err != nil {
		t.Fatal(err)
	}
	generate := func(id, dst string) error {
		return run([]string{"new", "--templates-dir", local, "--template", id, "--palette", "native", "--dir", dst}, io.Discard)
	}
	if err := generate(id, t.TempDir()); err == nil || !strings.Contains(err.Error(), "duplicate template ID") {
		t.Fatalf("expected duplicate ID, got %v", err)
	}
	name := filepath.Join(path, "template.toml")
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(name, bytes.Replace(b, []byte(`id = "latex-math-note"`), []byte(`id = "custom"`), 1), 0644); err != nil {
		t.Fatal(err)
	}
	dst := t.TempDir()
	if err = generate("custom", dst); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, dst)
	if err = os.WriteFile(filepath.Join(path, "workspace", "main.tex"), []byte("local edit"), 0644); err != nil {
		t.Fatal(err)
	}
	next := t.TempDir()
	if err = generate("custom", next); err != nil {
		t.Fatal(err)
	}
	if snapshot(t, next)["main.tex"] != "local edit" || !maps.Equal(before, snapshot(t, dst)) {
		t.Fatal("local edit or workspace independence failed")
	}
}
