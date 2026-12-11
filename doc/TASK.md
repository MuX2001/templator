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

## Full-screen wizard prototype

**Complete.** Both `templator` and `templator new` open the starter-first picker. [Interactive flow](SPEC.md#42-interactive-mode) · [First-project walkthrough](../README.md#create-your-first-project)

- [x] Browse starters by category and display name. Show the highlighted starter’s description, outputs, and required tools beside the list in wide terminals and below it in narrow ones.
- [x] Show compatible palettes with names and swatches. Select a sole palette automatically and retain compatible selections when the user changes starters.
- [x] Support the existing destination choices. Show the resolved path, starter, and palette together before **Create project**. On success, return to the shell with the entry file and native build commands.
- [x] Exercise keyboard navigation, live resizing, cancellation, collisions, the numbered fallback, and generated-file parity with explicit flags.

### Verification

- A live tmux session showed equal margins around the category and starter panels at 140 × 40. Resizing to 52 × 18 and back to 128 × 32 recentered the picker and kept the review actions visible.
- On Windows ConPTY, the compiled `.exe` opened the picker, accepted a journal-paper selection across a resize, and printed the entry file and build command after confirmation.
- On Ubuntu 24.04 under WSL2, a tmux terminal resized from 112 × 26 to 52 × 16 while an IEEE conference paper was highlighted. The preview moved below the list. Switching to the journal starter retained the new directory name. Ctrl+C at review returned to the shell with the directory still absent.
- The full-screen picker, the `NO_COLOR=1` numbered wizard, and explicit flags produced identical journal workspaces with native tools absent from PATH. Repeating creation into the occupied directory reported a collision and preserved the file tree.
- With Go 1.27.4 on Windows, `go test -count=1 ./...`, `go vet ./...`, and the native build passed. The Go suite compared all 32 compatible selections by path and bytes. CGO-disabled builds passed for Windows amd64, Linux amd64/arm64, and macOS amd64/arm64. [CLI parity tests](../cli_test.go) · [Picker tests](../internal/wizard/wizard_test.go)

**Optional user trial (pending).** Ask someone to choose an IEEE conference paper, switch to the IEEE journal format, and identify the destination before creating it. Observe whether they can find their way back and predict where the files will go.

## Milestone 5 — Distribution (planned)

- [ ] Build versioned standalone executables for the Windows, Linux, and macOS architectures in SPEC §4.1. Embed the verified catalog and include catalog documentation and third-party notices with the release.
- [ ] Publish the prebuilt binaries on GitHub Releases so users can run Templator without installing Go.
- [ ] Make downloading and running the release binary the first path in the project README. Keep source-build instructions in the development guide.
