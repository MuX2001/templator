# Milestone 1 — Generate an editable workspace for every workflow

**Complete.** Starting with a KOMA-Script note, Milestone 1 established one Go generator and verified an editable baseline for each of the seven workflows in SPEC §2. For each baseline, the milestone record shows that a project generated offline could be moved, edited, and rebuilt or exported with Templator off PATH. The wizard, passive dependency checks, and release-quality template designs are tracked in [TASK.md](TASK.md). The product-level acceptance criteria are in [SPEC.md](SPEC.md#14-validation-strategy).

## Generate the LaTeX pilot

From the repository root on Windows with Go 1.25 or later, run the following in PowerShell. Choose a destination where the template's files can be created.

```powershell
go build -o dist/templator.exe .
.\dist\templator.exe new --template latex-math-note --palette native --dir ./notes
```

On Linux or macOS, build with `go build -o dist/templator .` and invoke `./dist/templator` with the same arguments. The executable contains the built-in catalog. Generation works offline, including on a machine without LaTeX. The pilot prints this summary.

```text
Created latex-math-note (native) in ./notes
Entry: main.tex
Build PDF: latexmk -pdf -outdir=.build main.tex
```

Open `notes/main.tex` to edit the note. With the native TeX dependencies available, run `latexmk -pdf '-outdir=.build' main.tex` from inside `notes/` and open `.build/main.pdf`. Moving the entire directory preserves its inputs.

The command requires explicit `--template`, `--palette`, and `--dir` values. The destination can be absolute, relative, or `.`. An unknown template, incompatible palette, incomplete selection, or positional argument produces an error. All seven embedded manifests select `native` as their default and preserve their upstream styles.

## What each template generates

This section records the original pilot examples. For the current starters, commands, and rendered output checks, see the [Milestone 3 reference template guide](MILESTONE-3.md#acceptance-results).

Select the template ID in the first column. Run the commands from the generated workspace root. Each linked README identifies the editable design resources, native requirements, and artifact paths.

| Template and workspace guide | Edit | Native build or export | Files under `.build/` |
|---|---|---|---|
| [latex-math-note](../assets/templates/documents/latex-math-note/workspace/README.md) | `main.tex` (article, preamble, and margin notes) | `latexmk -pdf -outdir=.build main.tex` | `main.pdf` |
| [slidev-scholarly](../assets/templates/presentations/slidev-scholarly/workspace/README.md) | `slides.md` (slides and theme frontmatter) | `npm run build`, `npm run export:pdf`, `npm run export:pptx` | `html/index.html`, `slides.pdf`, `slides.pptx` (image-based slides) |
| [beamer-academic](../assets/templates/presentations/beamer-academic/workspace/README.md) | `main.tex` (frames, Warsaw theme, and overlays) | `latexmk -pdf -outdir=.build main.tex` | `main.pdf` |
| [pandoc-eisvogel](../assets/templates/documents/pandoc-eisvogel/workspace/README.md) | `document.md`, with separate PDF and Word resources in `templates/` | `pandoc --defaults defaults/pdf.yaml`, `pandoc --defaults defaults/docx.yaml`, `pandoc --defaults defaults/markdown.yaml` | `document.pdf`, `document.docx`, `document.md` |
| [plotting-matplotlib](../assets/templates/figures/plotting-matplotlib/workspace/README.md) | `plots/example.py` (samples, axes, and labels) | `python plots/example.py` with NumPy and Matplotlib | `line.png`, `line.pdf`, `line.svg` |
| [diagram-drawio](../assets/templates/figures/diagram-drawio/workspace/README.md) | `starter.drawio` | Use **File → Export as**, or run `draw.io --export --format svg --output .build/diagram.svg starter.drawio`. Use `png` or `pdf` for both the format and extension to export those versions. | `diagram.svg`, `diagram.png`, `diagram.pdf` |
| [diagram-excalidraw](../assets/templates/figures/diagram-excalidraw/workspace/README.md) | `starter.excalidraw` | Save the scene, then use **Export image** in the native editor. | `diagram.svg`, `diagram.png` |

Slidev uses project-local dependencies pinned by `pnpm-lock.yaml`. PDF and PPTX export also need Playwright Chromium. Pandoc's PDF defaults select XeLaTeX and Eisvogel. Its DOCX defaults use the bundled Word reference document. Both the DOCX and Markdown exports require only Pandoc.

## Catalog and generation rules

1. **Discover and select.** The CLI loads the embedded `templates/` and `palettes/` trees, including dotfiles. With `--templates-dir`, it also reads a local catalog. Schema-version-1 TOML manifests declare the template ID, display metadata, backend, entrypoint, outputs, palettes and default, render list, native requirements, instructions, and provenance. Unknown fields, duplicate IDs, invalid palette references, and missing required files are errors. [CLI](../main.go) · [Embedded assets](../assets/embed.go) · [Catalog validation](../internal/catalog/catalog.go)
2. **Plan the workspace.** Only the contents of `workspace/` and selected palette assets become project files. The generator copies ordinary files, dotfiles, and binaries byte for byte. Only UTF-8 text files named in `render_files` undergo Go template substitution with `<%` and `%>`. Available values are `.TemplateID`, `.PaletteID`, and `.Tokens` (for example, `<% .Tokens.primary %>`). A palette's optional `[assets]` table maps a palette-relative source to a workspace-relative destination. All seven baseline manifests use `render_files = []`. [Generator](../internal/generator/generator.go) · [Native palette](../assets/palettes/native/palette.toml)
3. **Check and write.** Resource paths must be portable and stay within the workspace. The generator rejects conflicting planned paths, path escapes, and links in the source skeleton. It preflights destination entries, reuses matching directories, and preserves unrelated files. An existing file at a planned output path stops generation even when its contents match. Files are created exclusively. If a write fails, the generator attempts to remove what it created. Identical inputs produce identical paths and file contents. [Filesystem implementation](../internal/generator/generator.go)
4. **Hand off.** The executable prints the entrypoint and the manifest's native build or export instructions, then exits. Requirements are recorded as metadata in this milestone. The user runs downstream commands independently from the generated directory. [CLI implementation](../main.go)

## Verify a local template edit

Use a copy of the pilot to try a content or design change with the same binary.

1. Generate `./notes` with the pilot command above.
2. Copy the directory `assets/templates/documents/latex-math-note/`, including its manifest and workspace, to `my-catalog/templates/documents/local-note/`.
3. In the copy's `template.toml`, set `id = "local-note"`. Keep the upstream provenance and license notices. Edit a visible heading in `workspace/main.tex`.
4. Generate a second workspace with the existing executable.

   ```powershell
   .\dist\templator.exe new --templates-dir ./my-catalog --template local-note --palette native --dir ./local-notes
   ```

5. Compare the heading in `local-notes/main.tex` with `notes/main.tex`. Only the second workspace should contain the edit. Keeping the embedded template's original ID in the local manifest instead produces a duplicate-ID error.

The flag accepts either the catalog root or its `templates/` directory. To include local palettes, pass the root and place each palette manifest at `palettes/<id>/palette.toml`. The template must list the palette ID as compatible. The embedded and local catalogs share one namespace for template IDs and one for palette IDs.

## Acceptance evidence

### Native baseline and relocation checks

The following results were recorded at milestone completion. The original checks used clean upstream inputs, then generated each project with the Windows executable and the `native` palette. Each project was moved, edited, and rebuilt or exported with Templator off PATH. Slidev and Matplotlib used dependencies already present in archived DocKit development environments. Each template's `template.toml` records its chosen upstream source, revision, and redistribution terms. The workspace carries its notices. [Template manifests and workspaces](../assets/templates)

| Workflow | Native tools used | Baseline and relocated result |
|---|---|---|
| LaTeX | KOMA-Script 3.48, latexmk 4.87, pdfTeX 1.40.28 | The upstream note built with `latexmk -pdf -outdir=.build main.tex`. Its one-page PDF showed the contents, body and margin notes. The baseline and generated `main.tex` had SHA-256 `e544de30e90739a6529640d76231ffd18a8f0348446b2a5d6fa1ba3157e75aff`. Rebuilding after relocation produced the visible title “Edited margin note.” |
| Beamer | Beamer 3.76, latexmk 4.87, pdfTeX 1.40.28 | The upstream conference solution and relocated copy each compiled to 23 PDF pages including overlays. The rebuilt title slide showed “Edited Conference Talk.” |
| Slidev | Node 24.14.0, npm 11.9.0, Slidev 52.9.1, Scholarly 0.3.5, Playwright Chromium 1.56.1 | Opened both slides of the upstream Quick Start and the relocated HTML build. The edited title appeared in HTML, the two-page PDF and the two-slide image-based PPTX. The workspace uses local font fallbacks to allow export offline. |
| Pandoc | Pandoc 3.6.4, Eisvogel 3.2.0, XeTeX 0.999997, LibreOffice 25.2.7.2 | Built the upstream basic example. Both bundled design resources matched the hashes in `templates/provenance.json`. The three relocated defaults produced PDF, DOCX and Markdown with “Edited Research Report.” Inspected the Eisvogel page and the independently styled Word document, including the equation. |
| Matplotlib | Python 3.13.0, NumPy 2.5.5, Matplotlib 3.11.2 | Ran the upstream 3.10.0 line-plot example. The relocated script wrote PNG, PDF and SVG headlessly. Each showed the sine wave, labeled axes and “Edited voltage trace.” |
| Draw.io | Draw.io Desktop 29.0.3 | Rendered the upstream feature-toggle diagram. In an isolated headless instance of its editor, changed “User segments” to “Edited segments,” saved the native file and reopened it. The desktop CLI produced SVG, PNG and PDF with the edited label and three user segments. |
| Excalidraw | Excalidraw 0.18.0, Chrome 158.0.8127.108 | Opened the upstream labeled-arrow example in the native editor and saved an editable scene. After relocation, edited the connector label to “Flow,” saved, reopened, and exported SVG and PNG. Both retained the two shapes, arrow and updated label. |

To repeat a native check, use the linked workspace guide to open or build the baseline, generate into a fresh directory, and move that directory. With Templator off PATH, make a visible edit to the entry file. Rebuild or export **every** declared output and inspect the edit in each artifact. For the diagram workflows, save and reopen the editable scene before export. Record the native tool versions and what appeared in the outputs.

### Generator and platform checks

Run `go test -count=1 ./...` from the repository root. The fixture tests compare paths and bytes across two destinations, including a rendered text file, binary palette asset, and dotfile. Other tests exercise invalid catalogs and selections, missing resources, preflight failures, and local template edits. The embedded-catalog test clears PATH, generates all seven templates into directories containing an unrelated file, and checks the generated bytes and printed instructions. [Go tests](../main_test.go)

At milestone completion the suite passed on Windows and Linux, including a Linux run with an empty PATH. For this documentation update, the tests passed again on Windows with Go 1.27.4. With `CGO_ENABLED=0`, `go build` also produced binaries for the five targets in SPEC §4.1, namely `windows/amd64` (.exe), `linux/amd64`, `linux/arm64`, `darwin/amd64`, and `darwin/arm64`.
