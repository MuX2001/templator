# Authoring templates and palettes

Use a local catalog to try edits with the existing executable. When a starter is ready to ship in the binary, put it under `assets/templates/<category>/<id>/` and rebuild. The built-in math note is a small working example. [Math note manifest](../assets/templates/documents/latex-math-note/template.toml)

## Try a local template

1. From the repository root, copy the entire `assets/templates/documents/latex-math-note/` directory to `my-catalog/templates/documents/local-note/`. Include `workspace/.gitignore` and the other hidden files.
2. In the copied `template.toml`, change `id` to `"local-note"` and `name` to a name you can recognize in the wizard. Edit the example text in `workspace/main.tex`.
3. From the directory containing `my-catalog`, run the following commands to list the template, check its requirements, and create a workspace.

```sh
templator list templates --templates-dir ./my-catalog
templator doctor --template local-note --templates-dir ./my-catalog
templator new --template local-note --palette native --dir ./local-notes --templates-dir ./my-catalog
```

Open `local-notes/main.tex` to see the edit. Generate into a fresh destination after each change. For interactive selection, run `templator new --templates-dir ./my-catalog`. The flag accepts a catalog root or the `templates/` directory itself. Pass the root to load sibling palettes as well. Use local catalogs whose files and requirement declarations you trust.

## Manifest and workspace

| Part | Authoring rule |
| --- | --- |
| Identity | Use `schema_version = 1`, a unique lowercase ID, a display name, a category, a backend, and a description. The category groups entries in the wizard. |
| Project | Set `entrypoint` to a file under `workspace/` and declare the available `outputs`. Use portable, relative paths with forward slashes. |
| Design | List compatible palette IDs in `palettes` and choose one of them as `default_palette`. Use `native` to preserve an upstream design. |
| Rendering | Set `render_files = []` for byte-for-byte copies. List only UTF-8 text files that need substitution. Expressions use Go text templates with `<%` and `%>`, for example `<% .TemplateID %>`, `<% .PaletteID %>`, or `<% .Tokens.primary %>`. |
| Provenance | Record `source`, `version`, and `license` under `[provenance]`. Include required upstream notices with the project. |
| Environment | Each `[[requirements]]` entry describes a host command, recognized passive probe, project-local dependency, Python package, or manual check. Scope a requirement to specific formats with `outputs` when appropriate. |
| Next commands | Give each `[[instructions]]` entry a `name` and native `command`. Users run these in the generated folder. Put the same commands and expected output paths in the workspace README. |

The loader rejects unknown manifest fields and duplicate IDs, including collisions with the embedded catalog. The generator checks resource paths and output collisions before writing project files. The Slidev manifest shows host, local, and export-specific requirements in one place. [Technical talk manifest](../assets/templates/presentations/slidev-technical/template.toml)

## Add a palette

Place a local palette at `my-catalog/palettes/<id>/palette.toml`. Give it a unique ID, schema version, name, source, version, and license. Store source-attributed colors under `[tokens]` and use their semantic names in template render files. Optional `[assets]` entries map a palette-relative source file to a workspace-relative destination. List the new palette in each compatible template and generate a workspace to check the rendered result. [Academic blue palette](../assets/palettes/academic-blue/palette.toml)

For an embedded catalog change, check the expected catalog listing in the CLI tests, run the Go suite, and verify the native output for each affected combination. [Build and verification guide](README.md)
