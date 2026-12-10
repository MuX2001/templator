# Milestone 2 — CLI, wizard, and read-only environment checks

**Complete.** Users can discover a template, inspect its native requirements, and generate the same workspace through the terminal wizard or an explicit command. The seven verified Milestone 1 templates are the acceptance fixtures. Release-quality template design and distribution have their own milestones. [Task tracker](TASK.md) · [Milestone 1 baseline](MILESTONE-1.md) · [Interface requirements](SPEC.md#4-user-interface)

## 1. Start with catalog discovery

The Milestone 1 dispatcher accepted only explicit `new` requests. The new dispatcher consumes the command words first (both `list` and `templates` or `palettes` for a list command). It passes the remaining arguments to that command's standard-library `flag.FlagSet`. Reject unknown flags and leftover positional arguments. This makes `templator list templates --templates-dir ./my-catalog` work with Go's stop-at-first-positional parsing. [Current CLI](../main.go) · [Catalog loader](../internal/catalog/catalog.go)

| Invocation | Meaning |
|---|---|
| `templator [--templates-dir PATH]` or `templator new [--templates-dir PATH]` | Open the wizard using the selected catalog, subject to the terminal rules in step 4. |
| `templator new --template ID --palette ID --dir PATH [--templates-dir PATH]` | Create explicitly. The three selection flags are required together and may appear in any order after `new`. |
| `templator list templates [--templates-dir PATH]` or `templator list palettes [--templates-dir PATH]` | List entries in the combined embedded and optional local catalog. |
| `templator doctor --template ID [--dir PATH] [--templates-dir PATH]` | Inspect requirements for one template. An explicit directory supplies context for project-local checks. |
| `templator --version` | Print the version and exit without loading a catalog. A plain `go build` prints exactly `templator dev` followed by a newline. |

Brackets denote optional arguments. Options belong after all command words. The root wizard accepts `--templates-dir` alone with its value. Reject `templator --templates-dir ./catalog new`, `templator list --templates-dir ./catalog templates`, and catalog flags combined with `--version`. Reuse the Milestone 1 loader for every catalog-aware invocation. A catalog root can contribute templates and palettes. Passing its `templates/` directory directly contributes templates.

- [x] **First test.** Pass `list templates` to the command entry point with an empty PATH. Assert success and one row for each of the seven embedded template IDs. Run it twice and compare the output. The test should fail against the Milestone 1 dispatcher.
- [x] Implement `templator list templates` by iterating catalog entries in stable ID order. Show the ID and enough manifest metadata to choose a template, including its name and category.
- [x] Add `templator list palettes` from the same catalog. The built-in catalog should return `native`. Add a local-catalog fixture to verify discovery follows manifest data and duplicate IDs still surface as errors.
- [x] Test the command forms and rejected placements above. Use a local-only ID to exercise dispatch and catalog selection for listing, diagnosis, and creation as each command lands. Assert the exact development version output with no linker flags.

**Checkpoint.** From a freshly built executable, a user can discover `latex-math-note` and `native` and use those exact IDs in the Milestone 1 creation command. Listing and version reporting complete without prompting or creating a workspace.

## 2. Inspect the selected template's requirements

Resolve the selected template, inspect its declared requirements, and report one result per check. A completed report exits **0**, even if every check produces a warning. Invalid arguments, an unknown template, an unreadable or invalid catalog, or an invalid explicit directory produce a command error and exit **1**. [Environment check requirements](SPEC.md#11-environment-checking) · [LaTeX pilot manifest](../assets/templates/documents/latex-math-note/template.toml)

By default, `doctor` checks host requirements. For a declared project-local requirement it reports **Unable to verify** with the reason “no project directory supplied”. To inspect an existing workspace, use, for example, `templator doctor --template slidev-scholarly --dir ./slides`. Resolve relative paths against the working directory and require the supplied path to be an existing directory. `--dir .` explicitly selects the current directory. During `new`, pass the resolved creation destination to the same checker, even when it does not exist yet. Neither diagnostic path creates a directory.

| Result | Example to exercise |
|---|---|
| Available | A required executable resolves, a declared local dependency is present, or a resource lookup succeeds with the expected output. |
| Missing | A required executable is absent from PATH. For a `nonempty_stdout` resource lookup, a successful exit with empty or whitespace-only stdout, or the probe's documented “not found” result, establishes absence. |
| Not yet initialized | The selected workspace has no dependency installation directory yet (for Slidev, `node_modules/`). A prospective creation destination that does not yet exist has the same result. If the install directory exists but a specific required package is absent, report that package as **Missing**. |
| Unable to verify | A resource's lookup executable is unavailable, a probe times out or fails unexpectedly, a local path cannot be inspected, project context is absent, or an editor offers no reliable local availability check. Include the reason. |

Classify the subject of each check. If `kpsewhich` is absent, the result for `scrartcl.cls` is **Unable to verify**. A separately declared check for the executable itself would be **Missing**. A working lookup that reports the class absent returns **Missing** for the class. Interpret a nonzero exit as absence only when that probe's documented result identifies a miss. Treat other failures as **Unable to verify**, even if stdout is empty.

Use the observed TeX Live single-class lookup as a regression fixture. On the development host, `kpsewhich scrartcl.cls` returned exit 0 with a path. Querying an absent class returned exit 1 with empty stdout and no diagnostic. The latter combination is an ordinary miss for this lookup. An execution error or a diagnostic indicating tool failure takes precedence. Keep this interpretation specific to the resource probe.

- [x] Use executable lookup for presence checks. For each subprocess, use a five-second `context.WithTimeout`, `exec.CommandContext` with separate arguments, and `cmd.Stdin = nil` so the child reads EOF. Set a finite `WaitDelay` for captured output pipes. Classify deadline expiry or a pipe-drain timeout as **Unable to verify**. Keep stdout separate from diagnostics when testing `nonempty_stdout`. [Go subprocess API](https://pkg.go.dev/os/exec#Cmd)
- [x] Run only probes known to be offline, read-only, and non-interactive on the detected toolchain. If a probe could prompt, auto-install, or contact a package repository and a passive invocation cannot be established, skip it and report **Unable to verify**. Timeouts and EOF only bound waiting and input. External catalogs with executable probes are trusted user inputs. Build and export instructions are display text.
- [x] Review the seven manifests against their workspace READMEs. The Milestone 1 Slidev manifest declared only `node` and `pnpm`. Add declarative metadata for the local dependency paths the checker needs to inspect and retain support for existing command-only requirements. Identify output-specific requirements in the report (for example, XeLaTeX for Pandoc PDF). Report versions or native resources where a reliable passive check exists. [Slidev manifest](../assets/templates/presentations/slidev-scholarly/template.toml) · [Pinned Slidev dependencies](../assets/templates/presentations/slidev-scholarly/workspace/package.json)
- [x] Use controlled lookups, temporary directories, and a Go test helper process. Cover a missing lookup program, an ordinary resource miss, abnormal exit, EOF on stdin, and timeout with a shortened test deadline. For Slidev, exercise absent context, an uninitialized directory, and an installed package under an explicit root different from the working directory. Verify the report's exit code for warnings and for command errors. No test needs an installed downstream tool.

**Checkpoint.** `templator doctor --template latex-math-note` reports on the pilot and exits without creating files. The same check results can be displayed during creation.

## 3. Connect checks to explicit creation

- [x] Use one creation path for both entry points. Resolve the selection and perform a read-only destination check **before running any probes**. Accept an existing directory or a new path with a usable directory ancestor. Reject an empty path, a destination that is a regular file, or a file blocking a parent component. Reuse the generator's path rules. Assert zero probe calls and zero writes on an invalid destination. [Current generation code](../internal/generator/generator.go)
- [x] For a valid destination, display the resolved path, template, and palette. Run the checks and print any warnings. Let the generator preflight template-specific collisions and retain its exclusive file creation at write time. Print the entrypoint and native instructions only on successful generation.
- [x] Use presence of any of `--template`, `--palette`, or `--dir` on `new` to select explicit mode, including flags with an empty value. Require valid nonempty values for all three. In particular, `templator new --template latex-math-note --dir ./notes` exits 1 with a missing-palette error before prompting, probing, or writing. The manifest default is a wizard preselection. `--templates-dir` alone selects the catalog for the wizard.
- [x] Test `templator new --template latex-math-note --palette native --dir ./notes` under an empty PATH. Expect warnings, a successful exit, the pilot files, and the native build instruction. Repeat against a destination containing an existing `main.tex`. Expect a collision error and preservation of the existing contents.

**Checkpoint.** Missing downstream tools are visible before the write and the workspace is still usable on a machine with those tools. Catalog, selection, and filesystem errors still stop creation.

## 4. Add the three-stage wizard

Launch the Charm Huh wizard only when **both stdin and stdout are terminals**. If a wizard invocation has either stream redirected, print usage with a complete explicit `new` example and exit 1 before reading input. Listing, diagnosis, version reporting, and fully explicit creation work with redirected streams. When `NO_COLOR` is nonempty or `TERM=dumb`, use plain palette labels and suppress color styling and swatches. Both TTYs can still use a text-only wizard. [Wizard requirements](SPEC.md#42-interactive-mode) · [Local catalogs](SPEC.md#61-template-sources)

| Stage | User action | Acceptance check |
|---|---|---|
| Location | Choose the current directory, a new directory, or an explicit relative or absolute path. | Run step 3's read-only location check before advancing. Allow correction at this stage. Template-specific filenames are known only after template selection. Cancelling leaves the destination untouched. |
| Workflow and template | Choose a category, then a template in it. | Choices come from the loaded catalog. Show name, description, underlying tools, outputs, and external requirements. |
| Palette | Choose from the template's compatible palettes, with its declared default selected initially. | The seven baselines offer `native`. Use actual palette tokens for swatches when available and supported by the terminal. A text label works for the upstream-defined native design. |

- [x] Send the completed selections through the creation path from step 3. Keep all three choices expressible with `--dir`, `--template`, and `--palette`.
- [x] Test both wizard entry points, catalog-only invocations, cancellation, and partial explicit flags. Exercise all four stdin/stdout TTY combinations and both color overrides using controlled terminal capabilities.

**Checkpoint.** Launch the wizard, select the LaTeX pilot and `native`, and generate a note. The summary identifies `main.tex` and prints the manifest's latexmk command. Also try a local template and a terminal without color.

## 5. Verify and close the milestone

- [x] **Test selection without a PTY.** Drive the wizard's actual field bindings and submission with in-process form events or injected accessible input/output. Compare the resulting destination, template ID, and palette ID with those from parsing an equivalent CLI invocation. Exercise category filtering, cancellation, invalid location feedback, and a local fixture where the user chooses a compatible non-default palette. An injected, already-completed selection would skip the behavior under test.
- [x] **Test file parity for all seven templates.** Obtain both selections as above for each template and invoke the same creation path twice, once in each isolated destination. Compare snapshots by relative path and file bytes, including dotfiles and binaries. Keep these tests independent of real terminals, shell scripts, and installed native tools. Reserve the real-terminal smoke test for the manual check below. [Existing snapshot helper and Go tests](../main_test.go)
- [x] Check the user-visible sequence in both modes with missing native tools. The resolved selection and warnings appear before generation, then the entrypoint and native commands appear on success. Verify collision handling and cancellation leave existing files intact.
- [x] Run `go test -count=1 ./...` and a native `go build`. With `CGO_ENABLED=0`, build for `windows/amd64` (an `.exe`), `linux/amd64`, `linux/arm64`, `darwin/amd64`, and `darwin/arm64`. Smoke-test the wizard on a real terminal and record the host, Go version, commands exercised, and results.
- [x] Add working CLI and wizard examples to the repository README. Record the acceptance results in this file, then mark Milestone 2 complete in [TASK.md](TASK.md).

## Acceptance results

Verified on 2026-12-10 using Go 1.27.4 on Windows 11 Pro (amd64, build 26300).

| Check | Commands or evidence | Observed result |
|---|---|---|
| Discovery and version | `templator list templates`, `templator list palettes`, `templator --version` with PATH empty | Seven template rows in ID order, one `native` palette, and exactly `templator dev` plus a newline. The discovery test first failed against the Milestone 1 dispatcher. |
| Read-only diagnosis | `templator doctor --template latex-math-note` with host PATH and again with PATH empty | The host resolved latexmk, pdflatex, and the TeX Live path to `scrartcl.cls`. With PATH empty the command reported two missing executables and one unverifiable class, then exited 0. |
| Explicit creation | `templator new --template latex-math-note --palette native --dir ./notes` in a fresh location with PATH empty | The resolved selection and warnings preceded creation. The summary identified `main.tex` and printed `latexmk -pdf -outdir=.build main.tex`. A repeat exited 1 on collision and retained the original file hash. |
| Interactive creation | Windows ConPTY, `templator new`, current directory → documents → Mathematical note → Upstream design | The template screen displayed its description, backend, PDF output and requirements. Enter submitted each selection. The process generated the note, printed its native command and exited 0. Ctrl+C at the palette prompt in a second run exited 1 with the destination still empty. |
| Local wizard in plain text | Windows ConPTY, `NO_COLOR=1`, `templator --templates-dir ./catalog` with a local copy of the pilot named `local-note` | Numbered choices selected the local template and `native`. The summary named `local-note`, identified `main.tex` and printed the latexmk command. |
| Selection and file parity | Huh accessible field input and explicit flags, independent destinations, PATH empty | Paths and bytes matched for all seven templates, including hidden files and the binary reference DOCX. Local-catalog tests submitted both the preselected default and an alternate palette. Invalid locations could be corrected before template selection. [Command and wizard tests](../cli_test.go) |
| Probe behavior | A Go helper process, controlled executable lookup and temporary project roots | Verified EOF, ordinary TeX misses, failure diagnostics, unexpected exits, deadlines and retained output pipes. Slidev checks distinguished absent context, a prospective workspace, an installed dependency and a missing package. [Checker tests](../internal/doctor/doctor_test.go) |
| Build and test | `go test -count=1 ./...`, `go vet ./...`, `go build -o dist/templator.exe .` | Passed on Windows. Linux/amd64 test executables for the CLI, checker and wizard also passed on Ubuntu 24.04 under WSL2. |
| Standalone targets | `CGO_ENABLED=0` with `GOOS` and `GOARCH` set for each target, followed by `go build -o <binary> .` | Built windows/amd64 (`.exe`), linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64. Verified the OS, architecture and cgo setting in each binary with `go version -m`. |

