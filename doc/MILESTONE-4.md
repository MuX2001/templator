# Milestone 4 — Starter pack expansion

The embedded catalog now contains the 19 starters in SPEC §3. The twelve additions include both IEEEtran modes and a separate PaperCept starter referenced to IEEE ICRA 2027. [Task tracker](TASK.md) · [Reviewed baseline](MILESTONE-3.md#acceptance-results) · [Starter catalog](SPEC.md#3-starter-template-catalog)

## First deliverable — IEEE conference paper

- [x] Obtain the official IEEEtran conference example. Before copying assets, record the upstream source, revision, and redistribution terms in the manifest and include any required notices.
- [x] Add `assets/templates/documents/latex-conf-paper/` with a `template.toml` and a native `workspace/`. Use the conference class options, typography, margins, and two-column layout from the example. Declare `main.tex` as the entry point, PDF as the output, and `native` as the only palette.
- [x] Provide editable authors and affiliations, an abstract, sections, a numbered equation, a figure, a table, and a citation backed by `references.bib`. Use local assets and relative paths. Document the content files, the command `latexmk -pdf "-outdir=.build" main.tex`, and the expected `.build/main.pdf` in the workspace README.
- [x] Declare passive checks for the tools, class, and bibliography resources the example uses. Generate a fresh copy with `templator new --template latex-conf-paper --palette native --dir ./paper`. Verify that missing TeX tools produce warnings and still allow creation.
- [x] Move a clean generated copy, edit an affiliation and a cited entry, and build with the documented command with Templator off PATH. Compare the PDF with the official example. Check the edited title block, columns, equation, floats, and bibliography. Confirm that references resolve and content fits the margins.

## Catalog additions

| Starter | Deliverable |
|---|---|
| `latex-journal-paper` | IEEEtran journal mode with author footnotes, running head, index terms, and a fixed native palette. |
| `latex-conf-paper-ieeeconf` | IEEE ICRA 2027 reference edition. PaperCept’s class and both bibliography styles are bundled verbatim. The reusable manuscript uses US Letter, 10 pt, two columns, and the fixed native design. [Archive digests and terms](../assets/templates/documents/latex-conf-paper-ieeeconf/workspace/SOURCES.md) |
| `latex-preprint-double`, `latex-preprint-single` | Two-column and single-column article workspaces with a worked equation, figure, table, and cited entry. |
| `latex-tech-report`, `latex-academic-cv` | KOMA-Script engineering report with a verification table, and a CV with dated teaching and research entries. |
| `slidev-technical`, `beamer-minimal` | Slidev engineering design review with a pipeline and acceptance cases, and a three-frame Beamer research talk. |
| `pandoc-minimal`, `pandoc-technical` | Lightweight handover memo and technical calibration report with independent export defaults. |
| `figures-studio` | Editable Matplotlib, Draw.io, and Excalidraw sources with independent export commands and filenames. |

## Design assets for new and existing starters

- [x] Source and review the proposed document palettes (`academic-blue`, `academic-neutral`, `nord-dark`) and figure palettes (`okabe-ito`, `paul-tol`, `tableau-10`). Record source, version, redistribution conditions, token values, applicable workflows, appearance, and accessibility or print limitations. Expose each palette only on compatible starters. [Palette catalog](SPEC.md#73-curated-palette-catalog)
- [x] Complete all twenty named layouts in `slidev-scholarly`, with a documented example for each. Use an overfull slide to verify that workspace-local overflow inspection identifies the affected slide and preserves its font size. Inspect the normal examples in the exported deck. [Presentation layouts](SPEC.md#9-academic-presentation-layout-library)
- [x] Add scientific plotting presets through native Matplotlib styles. Inspect PNG, PDF, and SVG for legible labels, consistent sizing, and the selected scientific colors.
- [x] Add palette-specific Word reference documents for compatible Pandoc starters and keep PDF styling in native LaTeX resources. Verify that the selected DOCX resource copies byte-for-byte and that each format uses its intended design. [Native style materialization](SPEC.md#74-native-style-materialization)

## Acceptance checks

- [x] For every new or changed starter, record the template ID and revision, palette reviewed, native tool versions, representative edit, command, output path, and visual result. Generate afresh, relocate, and exercise each declared output with Templator off PATH. Check that fonts, assets, and references resolve and that content fits. [Template validation](SPEC.md#142-template-validation)
- [x] Verify that the CLI and wizard expose the same compatible selections and produce identical files. Run `go test -count=1 ./...` for offline generation, deterministic output, binary preservation, restricted rendering, and collision handling. Keep workflow-specific assets and styling in the catalog.
- [x] Build and inspect standalone binaries for Windows amd64 (`.exe`), Linux amd64 and arm64, and macOS amd64 and arm64. Release packaging and installation instructions follow in Phase 5. [Implementation roadmap](SPEC.md#15-implementation-roadmap)

## Native review results

Fresh workspaces were generated with an empty tool PATH, moved, and edited before running the documented native commands. Reviews used pre-existing tools on Windows amd64. Revision IDs follow the template-directory digest convention in [Milestone 3](MILESTONE-3.md#acceptance-results).

| Template and revision | Palette | Representative edit and result |
|---|---|---|
| [latex-conf-paper](../assets/templates/documents/latex-conf-paper/workspace/README.md) · `1633338ba35a` | native | Edited the affiliation and bibliography edition. The rebuilt one-page PDF has conference author blocks, two text columns, numbered floats, and a resolved citation. Compared with bare_conf.tex V1.4b. |
| [latex-journal-paper](../assets/templates/documents/latex-journal-paper/workspace/README.md) · `2c5104fdc284` | native | Repeated the edits in journal mode and compared with bare_jrnl.tex V1.4b. The edited affiliation appears in a first-page footnote, with a running head, index terms, floats, and resolved reference. |
| [latex-conf-paper-ieeeconf](../assets/templates/documents/latex-conf-paper-ieeeconf/workspace/README.md) · `0505ea8014fc` | native | Edited the affiliation and book edition. Compared the output with the kit’s root.pdf. The local class produced a 612 × 792 pt PDF and the BibTeX log identifies style 1.11. All three vendored file digests matched the downloaded archives after generation. |
| [latex-preprint-double](../assets/templates/documents/latex-preprint-double/workspace/README.md) · `a3133098e23b` | native | Renamed the comparison section and edited the citation. One page, with an equation and figure in the first column and a table and bibliography in the second. |
| [latex-preprint-single](../assets/templates/documents/latex-preprint-single/workspace/README.md) · `1bc5e12c2423` | native | Repeated the section and citation edits. The equation, inline figure, table, and references fit in one column on one page. |
| [latex-tech-report](../assets/templates/documents/latex-tech-report/workspace/README.md) · `ad3936b587f2` | native | Changed the design revision. The KOMA title page and the batch-estimator chapter rendered on separate pages. All verification-table entries fit. |
| [latex-academic-cv](../assets/templates/documents/latex-academic-cv/workspace/README.md) · `a94fec5e4032` | native | Changed the teaching term to Fall 2025. The four CV sections fit on one page with the edited date aligned at the right. |
| [beamer-minimal](../assets/templates/presentations/beamer-minimal/workspace/README.md) · `21cb3e2a1b0b` | native | Renamed the seminar and laboratory. The PDF contains three numbered frames with a title, three measurement bullets, and the final loss equation. |
| [pandoc-minimal](../assets/templates/documents/pandoc-minimal/workspace/README.md) · `9efb55ca8aaa` | native | Changed the title to Shift handover. The one-page PDF and Word export retained the section, checklist, and heading hierarchy. The Markdown source exported into .build/. |
| [pandoc-technical](../assets/templates/documents/pandoc-technical/workspace/README.md) · `6e573b032a4c` | native, academic-blue, academic-neutral | Renamed the report. Reviewed a one-page PDF and Word document per palette. The equation, editable Word table, and local chart survived. The Markdown image resolves from .build/. Each selected reference DOCX matched its source bytes. |
| [plotting-matplotlib](../assets/templates/figures/plotting-matplotlib/workspace/README.md) · `179b80d089e6` | native, okabe-ito, paul-tol, tableau-10 | Changed the annotation to Batch mean. Reviewed the curve in PNG, PDF, and SVG. Matplotlib loaded each entire declared color cycle. The default and wide PNG presets measured 1050 × 720 and 2100 × 900 pixels. Repeated a palette plot inside a note and checked the parent source bytes. |
| [figures-studio](../assets/templates/figures/figures-studio/workspace/README.md) · `724dffd38ba2` | native and all three plot palettes | Edited the plot annotation under each palette. In the native studio, renamed the Draw.io outcome and exported SVG, PNG, and PDF. Moved the Excalidraw input, relabeled its arrow, reopened it, verified both bindings, and exported SVG and PNG. |
| [slidev-scholarly](../assets/templates/presentations/slidev-scholarly/workspace/README.md) · `543584629bb6` | native, academic-blue, academic-neutral | Changed the cover title and exported all twenty layouts in all three formats. Reviewed the four-panel figure, equation summaries, named slots, and code sample. The preview inspector passed the original twenty slides and identified slide 21 when a 55-item list was appended. |
| [slidev-technical](../assets/templates/presentations/slidev-technical/workspace/README.md) · `c8feff9139a4` | native, academic-blue, academic-neutral, nord-dark | Renamed the design review and exported all four slides per palette. Checked code, pipeline, table, and theme colors in the browser and exports. The HTML jump menu stays hidden while closed. |

### Commands and artifacts

- LaTeX and Beamer used `latexmk -pdf -outdir=.build main.tex` and produced `.build/main.pdf`. PaperCept used `root.tex` and produced `.build/root.pdf`. The original IEEEtran examples were compiled separately for visual comparison.
- Pandoc used `pandoc --defaults defaults/<format>.yaml` for `pdf`, `docx`, and `markdown`. The resulting `.build/document.pdf`, `.build/document.docx`, and `.build/document.md` were reviewed in their respective formats. Word review used LibreOffice Writer.
- Plotting used `python plots/example.py` for `.build/line.{png,pdf,svg}`. Draw.io Desktop used its native `--export` command for `.build/rollout.{png,pdf,svg}`. The Excalidraw editor produced `.build/mean.{png,svg}`.
- The presentation commands are `npm run build`, `npm run export:pdf`, and `npm run export:pptx`. Outputs are `.build/html/index.html`, `.build/slides.pdf`, and `.build/slides.pptx`. Each PPTX page embeds a slide image. Opened all seven exported decks with LibreOffice Impress and compared their 76 rendered pages with the corresponding PDF pages and browser captures.
- Native verification used TeX Live 2025 (pdfTeX 1.40.28, latexmk 4.87, BibTeX 0.99d), Pandoc 3.6.4, LibreOffice 25.2.7.2, Node 24.14.0, Slidev 52.9.1, Playwright Chromium 1.56.1, Python 3.13.0, NumPy 2.5.5, Matplotlib 3.11.2, Draw.io 29.0.3, and Excalidraw 0.18.0.

### Generator and platform verification

- Windows PowerShell ran the quoted command printed by each of the ten LaTeX and Beamer starters and produced every PDF. The relocated PaperCept project built with `latexmk -pdf "-outdir=.build" root.tex` and produced a one-page US Letter PDF.
- Windows console checks moved the selection in both directions through the document templates and the Slidev palettes. At 60 columns by 16 rows, the active choice stayed visible while longer lists scrolled. Selecting `slidev-technical` and `nord-dark` generated the expected deck and palette.
- The Go suite exercised all 32 compatible template and palette combinations through the CLI and wizard with native tools absent, comparing generated paths and bytes. The PaperCept regression test independently checks the three official SHA-256 digests and the native-only palette constraint on all three IEEE starters.
- `go test -count=1 ./...` and `go vet ./...` passed. With Go 1.27.4 and `CGO_ENABLED=0`, builds passed for Windows amd64, Linux amd64/arm64, and macOS amd64/arm64. `go version -m` confirmed each target. The Windows executable listed 19 templates and seven palettes.
- In a concurrent validation run, two processes tried to create the same missing parent directory. One reported a path conflict and succeeded on retry. Running each Slidev native export in turn also avoided a collision between the exporter’s default local ports.
