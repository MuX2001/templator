# Templator implementation tasks

Follow [SPEC.md](SPEC.md) for the manifest, CLI, filesystem rules, and starter catalog. Milestone 1 covers all seven workflows in SPEC §2. Start with one verified template to bring up the generator, then use the same generator with one verified native template per remaining workflow. Template design and workflow improvements come later.

## Milestone 1 — Generate an editable workspace for every workflow

### First checkpoint — bring up the generator with LaTeX

- [x] **Establish the baseline.** Use a small upstream `scrartcl` example as the proposed pilot for `latex-math-note`, with the `native` palette. Record its source, exact revision or release, and redistribution terms. In a clean copy, run `latexmk -pdf -outdir=.build main.tex`, open the PDF, and record the tool versions and result. Use the example as a fixture once the source, assets, and rendered output have been checked.
- [x] **Package the verified files.** Place the native project under `assets/templates/documents/latex-math-note/workspace/` and its sibling `template.toml` alongside it. Declare the entry file, outputs, compatible and default palettes, requirements, native build command, and provenance. Preserve the example's sources, layout, and build workflow. Use an empty `render_files` list when the native template needs no substitutions.
- [x] **Wire up the first command.** Build the Go executable with standard-library flag parsing, a Go-embedded catalog, and TOML manifest loading. Make `templator new --template latex-math-note --palette native --dir ./notes` resolve and validate the selection, generate offline, and print the entry file and native build command. Report incomplete or invalid explicit selections as errors.
- [x] **Implement the copy rules.** Validate source resources, destination containment, and collisions before writing. Support a nonempty destination with unrelated files. Copy the skeleton, including dotfiles and binaries, byte for byte. Apply Go `text/template` with `<%` and `%>` only to declared text files. Copy selected palette assets in their native formats.
- [x] **Test the generator independently.** Use small fixtures and Go tests for discovery, invalid manifests, duplicate IDs, incompatible palettes, and missing resources. Cover binary and dotfile preservation, restricted substitution, path escapes, and a collision that leaves the destination untouched. Generate twice in different directories and compare file paths and contents. These tests must pass with the native toolchain absent.
- [x] **Verify the pilot.** Compare the generated pilot's native sources with the verified baseline. Move the generated directory, take Templator off PATH, edit the document, and rebuild with the same native command. Confirm the edited content appears in the PDF.

### Extend the same generation path to all seven workflows

For each row, record the upstream source, version, and license, then open or build the original example with its native tools before packaging it. Mark the row complete after generating the workspace offline, moving it, editing its native source, and producing each output declared by the baseline template without Templator. Inspect the result and record the tool versions and outcome. Reuse the pilot verification for the LaTeX row.

| Verified | Workflow | Template | Example native check |
|---|---|---|---|
| [x] | LaTeX | `latex-math-note` | Rebuild the edited note with latexmk and inspect the PDF. |
| [x] | Slidev | `slidev-scholarly` | Build the edited slides with Slidev and open the HTML presentation. |
| [x] | LaTeX Beamer | `beamer-academic` | Compile the edited deck and inspect the PDF slides. |
| [x] | Pandoc | `pandoc-eisvogel` | Convert the edited Markdown with Pandoc and inspect the styled document. |
| [x] | Python / Matplotlib | `plotting-matplotlib` | Run the native plotting script and inspect the updated figure. |
| [x] | Draw.io | `diagram-drawio` | Edit the diagram in Draw.io, save, reopen, and export it. |
| [x] | Excalidraw | `diagram-excalidraw` | Edit the scene in Excalidraw, save, reopen, and export it. |

### Reuse candidates from DocKit

The sibling `../DocKit` project and its archived test workspaces are available during development. Use `THIRD_PARTY.md` and asset-level provenance when selecting files. Package the chosen native inputs inside each Templator template so the generated workspace can move independently. All candidates still need the native checks above.

| Workflow | Candidate and verification detail |
|---|---|
| LaTeX | DocKit’s `latex-math-note` includes a KOMA-Script note, bibliography, and a reference to `build/figures/convergence.pdf` produced by a Python step. Prefer the small upstream pilot for the first checkpoint. To reuse the DocKit note later, supply the figure as a local asset and build with latexmk alone. |
| Slidev | `internal/assets/templates/slidev-scholarly/` contains the deck, layouts, native npm scripts, and a lockfile for Slidev 52.9.1 and the scholarly theme 0.3.5. Check the deck’s asset references in a clean workspace. |
| Beamer | The DocKit catalog has no Beamer starter. TeX Live includes the upstream `beamerexample-conference-talk.tex` as a candidate. |
| Pandoc | Both `eisvogel.latex` and `reference.docx` in `internal/assets/templates/pandoc-eisvogel/templates/` match the SHA-256 values in the adjacent `provenance.json`. Preserve the bundled Eisvogel license and test the PDF and DOCX defaults separately. |
| Matplotlib | `internal/assets/templates/shared/figs/examples/` contains example plots. The line example imports a DocKit helper. Select an example that can run directly from the plotting workspace with its local inputs. |
| Draw.io and Excalidraw | Archived workspaces contain a native `figs/raw/starter.drawio`. DocKit also records edit-and-reopen checks for Excalidraw’s embedded-scene exports under `shared/diagrams/provenance.json`. For the Excalidraw starter, save the editable scene as `.excalidraw` and verify it reopens and exports. |

### Verify that templates can evolve independently

- [x] Load user-supplied local catalogs through `--templates-dir` using the same manifest and directory structure as embedded assets. Report conflicting IDs across both sources.
- [x] Prove extensibility with a local copy of the pilot. Give it a new ID, edit a native source or style file, and generate it with the existing executable. Verify the new workspace contains the edit and an earlier generated workspace still contains its original files.
- [x] Apply this convention to every template. Keep content, editable design resources, and workflow-specific configuration in the template directory. Use its manifest for generator inputs and its workspace README for the entry file, style locations, native commands, and output paths. A maintainer can revise one template without changing generator code.

Milestone 1 is complete when all seven rows pass through the same generator, the generator tests pass, and the local template edit works with the existing executable.

### Milestone 1 verification record

Each template manifest identifies its upstream input, revision and license. The baseline checks used clean copies of those inputs. For the portability checks, the Windows executable generated each project with the `native` palette. Each directory was then moved and its native source edited and rebuilt with Templator off PATH. The Slidev and plotting checks used dependencies already present in the archived DocKit development environments.

| Workflow | Native tools used | Baseline and relocated result |
|---|---|---|
| LaTeX | KOMA-Script 3.48, latexmk 4.87, pdfTeX 1.40.28 | The upstream note built with `latexmk -pdf -outdir=.build main.tex`. Its one-page PDF showed the contents, body and margin notes. The baseline and generated `main.tex` had SHA-256 `e544de30e90739a6529640d76231ffd18a8f0348446b2a5d6fa1ba3157e75aff`. Rebuilding after relocation produced the visible title “Edited margin note.” |
| Beamer | Beamer 3.76, latexmk 4.87, pdfTeX 1.40.28 | The upstream conference solution and relocated copy each compiled to 23 PDF pages including overlays. The rebuilt title slide showed “Edited Conference Talk.” |
| Slidev | Node 24.14.0, npm 11.9.0, Slidev 52.9.1, Scholarly 0.3.5, Playwright Chromium 1.56.1 | Opened both slides of the upstream Quick Start and the relocated HTML build. The edited title appeared in HTML, the two-page PDF and the two-slide image-based PPTX. The workspace uses local font fallbacks to allow export offline. |
| Pandoc | Pandoc 3.6.4, Eisvogel 3.2.0, XeTeX 0.999997, LibreOffice 25.2.7.2 | Built the upstream basic example. Both bundled design resources matched the hashes in `templates/provenance.json`. The three relocated defaults produced PDF, DOCX and Markdown with “Edited Research Report.” Inspected the Eisvogel page and the independently styled Word document, including the equation. |
| Matplotlib | Python 3.13.0, NumPy 2.5.5, Matplotlib 3.11.2 | Ran the upstream 3.10.0 line-plot example. The relocated script wrote PNG, PDF and SVG headlessly. Each showed the sine wave, labeled axes and “Edited voltage trace.” |
| Draw.io | Draw.io Desktop 29.0.3 | Rendered the upstream feature-toggle diagram. In an isolated headless instance of its editor, changed “User segments” to “Edited segments,” saved the native file and reopened it. The desktop CLI produced SVG, PNG and PDF with the edited label and three user segments. |
| Excalidraw | Excalidraw 0.18.0, Chrome 158.0.8127.108 | Opened the upstream labeled-arrow example in the native editor and saved an editable scene. After relocation, edited the connector label to “Flow,” saved, reopened, and exported SVG and PNG. Both retained the two shapes, arrow and updated label. |

The existing executable also generated a local copy of the pilot under a new ID. The edited TeX appeared only in the new workspace. Go tests cover this behavior, duplicate IDs, invalid selections and manifests, missing resources, path containment, collisions, palette assets, byte preservation and deterministic generation. The suite passed on Windows and Linux, including a Linux run with an empty PATH. Standalone builds passed with Go 1.27.4 and `CGO_ENABLED=0` for Windows x86-64, Linux x86-64 and ARM64, and macOS x86-64 and ARM64.

## Later milestones

- [ ] **CLI, wizard, and environment checks.** Add catalog listing, version reporting, `doctor`, and the three-stage location, template, and palette wizard. Route interactive and explicit selections through the same generation function and test for identical output. Missing native dependencies produce warnings and generation proceeds.
- [ ] **Release-quality reference templates.** Refine the verified baselines to meet each starter's full requirements in SPEC. Check every advertised output, assets, fonts, layout, and portability before release.
- [ ] **Starter pack and design work.** Expand to the remaining catalog in SPEC §3. Schedule palette variants, Slidev layouts and overflow inspection, plotting presets, and Pandoc reference documents here. Preserve official formatting for venue-specific templates and revalidate each affected template after edits.
- [ ] **Distribution.** Package the verified catalog into standalone executables for the Windows, Linux, and macOS architectures in SPEC §4.1. Include installation instructions, version information, catalog documentation, and third-party notices.
