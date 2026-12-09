# Templator

Templator initializes an editable project from an embedded or local template. Creation works offline. Run the commands it prints from the generated directory to build with the template’s native tools.

Build with Go 1.25 or later and run the tests with `go test ./...`.

```sh
go build -o dist/templator .
dist/templator new --template latex-math-note --palette native --dir ./notes
```

On Windows, build with `go build -o dist/templator.exe .`. Each of the seven templates listed in [TASK.md](TASK.md) supports the `native` palette. The destination may already contain unrelated files. A conflicting path stops generation.

## Local catalogs

Copy a template directory from `assets/templates/<category>/` to `my-catalog/templates/<category>/`, give it a unique `id` in `template.toml`, and edit the files under `workspace/`. For example, after naming a copy of the LaTeX pilot `local-note`, run

```sh
templator new --templates-dir ./my-catalog --template local-note --palette native --dir ./local-notes
```

The same flag accepts the `templates/` directory itself. To add a palette, pass the catalog root and place its manifest under `palettes/<id>/palette.toml`. List that ID among the compatible palettes in the template manifest. All template IDs and palette IDs must be unique within their respective catalogs, including embedded entries.

Paths in `entrypoint` and `render_files` are relative to `workspace/`. Ordinary files are copied byte for byte. Files named in `render_files` are UTF-8 Go text templates with `<%` and `%>` delimiters. They can use `<% .TemplateID %>`, `<% .PaletteID %>`, and semantic values such as `<% .Tokens.primary %>` from the selected palette’s `[tokens]` table. Its optional `[assets]` table maps palette-relative source filenames to workspace-relative destinations for native design resources. The native palette preserves each example’s upstream style.
