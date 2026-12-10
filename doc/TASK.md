# Templator implementation tasks

[SPEC.md](SPEC.md) defines the product requirements. This tracker records completed milestones and the work ahead.

## Milestone 1 — Generate an editable workspace for every workflow

**Complete.** One offline `new` command generates an editable workspace for each workflow in SPEC §2. See the [Milestone 1 guide and verification record](MILESTONE-1.md) for usage, template sources, native commands, and acceptance results.

- [x] Bring up the generator with the `latex-math-note` pilot and the `native` palette.
- [x] Use the same generator to verify `slidev-scholarly`, `beamer-academic`, `pandoc-eisvogel`, `plotting-matplotlib`, `diagram-drawio`, and `diagram-excalidraw`.
- [x] Verify deterministic generation, byte preservation, restricted rendering, path containment, and collision handling with native tools absent.
- [x] Generate an edited local template with the existing executable and verify the earlier workspace retains its original contents.

## Milestone 2 — CLI, wizard, and read-only environment checks

**Complete.** The CLI and terminal wizard generate byte-identical workspaces for all seven templates. Read-only diagnostics report host and project-local dependencies before creation. [Milestone 2 acceptance results](MILESTONE-2.md#acceptance-results)

- [x] List templates and palettes from the catalog and report the executable version.
- [x] Implement informational `doctor --template ID [--dir PATH]` with per-check results, bounded probes, and explicit workspace context for local dependencies.
- [x] Validate the destination before probing, then report the resolved selection and environment warnings on the shared `new` path.
- [x] Add the three-stage wizard and route its selections through that same path.
- [x] Verify CLI and wizard selection and file parity without a PTY, smoke-test a real terminal, and build for the five supported targets.

## Milestone 3 — Release-quality reference templates

**Complete.** All seven starters passed native editing, relocation, and visual review across 16 advertised outputs. [Milestone 3 acceptance results](MILESTONE-3.md#acceptance-results) · [Windows PowerShell smoke test](MILESTONE-3.md#windows-powershell-smoke-test)

- [x] Add a second theorem, proof, and referenced multi-line equation in the generated math note using body edits alone.
- [x] Refine the Slidev, Beamer, and Pandoc examples and inspect every advertised output.
- [x] Review the Matplotlib, Draw.io, and Excalidraw examples both standalone and inside a LaTeX workspace.
- [x] Record the native review results, pass the generator tests, and build the five supported targets.

## Milestone 4 — Starter pack, beginning with IEEE papers

**Complete.** The embedded catalog includes all 19 templates in SPEC §3. The [Milestone 4 acceptance record](MILESTONE-4.md#native-review-results) covers the twelve additions, the expanded Slidev and plotting starters, and verification of all 32 compatible selections.

- [x] **Start with `latex-conf-paper`.** Pin the official IEEEtran conference example, generate an editable paper, and compare the rebuilt PDF with the upstream layout after moving the workspace.
- [x] Add `latex-journal-paper` from the official journal example. Review its journal front matter and citations separately. Both IEEEtran starters offer only `native`.
- [x] Add `latex-conf-paper-ieeeconf` using the official PaperCept kit and IEEE ICRA 2027 as the reference edition. Verify the class and both BibTeX styles against the downloaded archives.
- [x] Complete the remaining academic, presentation, Pandoc, and figure starters. Validate the curated palettes, Slidev layouts and overflow inspection, plotting presets, and Pandoc reference documents in their native outputs.
- [x] Record native review results for each new or changed starter, verify CLI and wizard parity, run the Go tests, and build all five targets.

## Later milestones

- [ ] **Distribution.** Package the verified catalog into standalone executables for the Windows, Linux, and macOS architectures in SPEC §4.1. Include installation instructions, version information, catalog documentation, and third-party notices.
