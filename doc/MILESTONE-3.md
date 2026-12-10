# Milestone 3 — Release-quality reference templates

**Complete.** All seven `native` starters were generated, relocated, edited, and reviewed in their advertised formats. The three figure starters also passed inside a generated LaTeX workspace. The math note now supports adding a numbered result and proof entirely in the document body. [Task tracker](TASK.md) · [Template validation criteria](SPEC.md#142-template-validation) · [Earlier baseline](MILESTONE-1.md#native-baseline-and-relocation-checks)

## Acceptance results

Reviewed on 2026-12-10 on Windows 11 Pro, amd64, build 26300. The Templator executable was off PATH for native builds and editor actions. Artifact names below are relative to each generated workspace’s `.build/` directory. Each template ID links to its authoring instructions.

| Starter and reviewed revision | Edit and native verification | Artifact and visual result |
|---|---|---|
| [latex-math-note](../assets/templates/documents/latex-math-note/workspace/README.md) · `d1f9544e3d52` | Added an equal-shifts theorem and proof after the numerical example, including a two-line identity and a reference to it. Ran `latexmk -pdf -outdir=.build main.tex`. | `main.pdf` fit on one page. The results appeared as Theorems 1 and 2. The proof referred to equation (2), the aligned derivation fit the margins, and each proof ended with its marker. |
| [slidev-scholarly](../assets/templates/presentations/slidev-scholarly/workspace/README.md) · `2b5fc3dac72a` | Changed the title to “Calibration at the bench.” Ran `npm run build`, `npm run export:pdf`, and `npm run export:pptx`. Opened the static site in a browser and the PPTX in LibreOffice Impress. | `html/index.html`, `slides.pdf`, and `slides.pptx` each showed four slides. The comparison table, two-column chart and interpretation, and final equation fit. The PPTX has one slide image per page. |
| [beamer-academic](../assets/templates/presentations/beamer-academic/workspace/README.md) · `fabf8fdf107c` | Renamed the model frame “Three lab readings” and ran the declared latexmk command. Inspected all five PDF pages. | `main.pdf` showed the title frame, edited model frame, and three result overlays. The aligned calculation stayed in place as the bullets appeared one at a time. |
| [pandoc-eisvogel](../assets/templates/documents/pandoc-eisvogel/workspace/README.md) · `535f62307960` | Changed the title to “Bench calibration report.” Ran `pandoc --defaults` with each of `defaults/pdf.yaml`, `defaults/docx.yaml`, and `defaults/markdown.yaml` from the workspace root. Checked the two design resources against `templates/provenance.json`. | `document.pdf` and `document.docx` each rendered on one page with the equation, two table rows, and a captioned local chart. Writer rendered the native Word heading style. In `document.md` the edited title survived and the link resolved to `../assets/loss.png`. Both design hashes matched. |
| [plotting-matplotlib](../assets/templates/figures/plotting-matplotlib/workspace/README.md) · `996136f46351` | Changed the minimum’s annotation to “Bench mean” and ran `python plots/example.py` headlessly. Repeated with “Nested mean” inside the note. | `line.png` measured 1050 × 720 pixels at the specified 3.5 × 2.4 inches and 300 dpi. `line.pdf` and `line.svg` retained the curve, minimum marker, units, and annotation inside the figure bounds. |
| [diagram-drawio](../assets/templates/figures/diagram-drawio/workspace/README.md) · `94b6d26dbbdb` | In the native editor, renamed the preview outcome “Pilot interface,” dragged it, saved, and reopened. Ran the desktop `draw.io --export` command with each declared format. | `diagram.svg`, `diagram.png`, and `diagram.pdf` showed the edited outcome. The Yes connector followed the moved node and the No branch remained attached to the standard interface. |
| [diagram-excalidraw](../assets/templates/figures/diagram-excalidraw/workspace/README.md) · `4ff0f66bda08` | Opened the scene in the Excalidraw editor, changed the arrow label to “Take mean,” dragged the readings box, saved, and reopened. Used Excalidraw’s SVG and PNG exporters. | `diagram.svg` and `diagram.png` showed the readings, updated operation, and 10 mV result. Both ends of the arrow retained their shape bindings after the move. |

The revision is the first 12 hex digits of a SHA-256 over the template directory. In sorted relative-path order, hash each UTF-8 slash-separated path, a NUL byte, and the 32-byte SHA-256 of its file contents. Normalize CRLF to LF in `template.toml` for this calculation. Each manifest identifies the upstream source, version, and redistribution terms.

## Native environment

- **LaTeX and reports.** TeX Live 2025, latexmk 4.87, pdfTeX 1.40.28, XeTeX 0.999997, Pandoc 3.6.4, Eisvogel 3.2.0, and LibreOffice 25.2.7.2. Rendered the PDFs and the Writer and Impress previews for visual inspection.
- **Slidev.** Node 24.14.0, npm 11.9.0, Slidev 52.9.1, Scholarly 0.3.5, and Playwright Chromium 1.56.1. Used an existing dependency tree copied into the validation workspace. A directory junction in the first run put KaTeX fonts outside Vite’s allowed root. Repeating all three exports with project-local dependencies resolved the fonts.
- **Figures.** Python 3.13.0, NumPy 2.5.5, Matplotlib 3.11.2, Draw.io Desktop 29.0.3, and Excalidraw 0.18.0. Exercised the diagram editors in isolated browser sessions using their installed code. Used the Draw.io desktop executable for its three exports and Chrome 158 for the Excalidraw session.

## Generator and portability checks

- [x] Compared the original KOMA-Script margin-note pilot with a freshly generated theorem note. Also compiled clean copies of the revised note and Beamer talk directly with their documented commands.
- [x] Generated all three figure starters under `latex-math-note/figures/<template-id>/`. Verified the parent’s `main.tex` hash across nested generation, then relocated the workspace. Each nested starter produced every advertised format under its own `.build/` after a visible edit.
- [x] Ran `go test -count=1 ./...` and `go vet ./...` with Go 1.27.4. The suite covered deterministic copying and rendering, binary preservation, collisions, generation with missing tools, and CLI/wizard parity across the seven embedded templates.
- [x] Built the native Windows executable. With `CGO_ENABLED=0`, built and inspected Go build metadata for `windows/amd64` (.exe), `linux/amd64`, `linux/arm64`, `darwin/amd64`, and `darwin/arm64`. Native template exports were exercised on Windows.

## Windows PowerShell smoke test

**Passed in the user's terminal.** A fresh Windows build generated all seven workspaces with the `native` palette. From the generated `latex-math-note` directory, latexmk 4.87 ran pdfLaTeX twice. The first pass wrote the labels for `eq:loss` and `thm:shift`. The second pass resolved both references and produced a one-page `.build/main.pdf`. The Go test suite passed and `go vet ./...` returned without diagnostics.

The other six starters each printed their entry file and native build or export instructions. PowerShell could not find pnpm, Pandoc, or Draw.io on PATH. The new Slidev project had no `node_modules`, and the passive checks could not verify the Playwright browser, NumPy, Matplotlib, or the Excalidraw editor. Workspace generation succeeded with those warnings. Native export results for each starter are in the [acceptance table](#acceptance-results).

To repeat this check, run the following from the repository root in PowerShell with Go and the math note’s TeX dependencies available. Each run creates a fresh temporary directory.

```powershell
$out = Join-Path $env:TEMP ("templator-test-" + [guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $out | Out-Null
$exe = Join-Path $out 'templator.exe'
go build -o $exe .
if ($LASTEXITCODE -ne 0) { throw 'Templator build failed' }

$templates = @(
    'latex-math-note', 'beamer-academic', 'slidev-scholarly', 'pandoc-eisvogel',
    'plotting-matplotlib', 'diagram-drawio', 'diagram-excalidraw'
)
foreach ($id in $templates) {
    & $exe new --template $id --palette native --dir (Join-Path $out $id)
    if ($LASTEXITCODE -ne 0) { throw "Generation failed for $id" }
}

Push-Location (Join-Path $out 'latex-math-note')
try {
    latexmk -pdf '-outdir=.build' main.tex
    if ($LASTEXITCODE -ne 0) { throw 'Math note build failed' }
    (Get-Item '.build/main.pdf').FullName
} finally {
    Pop-Location
}

go test -count=1 ./...
if ($LASTEXITCODE -ne 0) { throw 'Go tests failed' }
go vet ./...
```
