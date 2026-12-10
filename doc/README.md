# Developing Templator

Templator is a one-time Go scaffolder. The executable embeds the catalog, initializes a project, performs passive checks, and prints the native commands the user can run. Generated projects then belong to the user. For the end-user walkthrough, see the [project README](../README.md).

## Build and test

Run these commands from the **repository root** with Go 1.25 or later. The first build needs access to any Go modules missing from the local cache. The Go test suite uses temporary workspaces and can run without the starters’ native toolchains.

```sh
go build ./...
go test -count=1 ./...
go vet ./...
```

To produce an executable, use `go build -o dist/templator.exe .` on Windows or `go build -o dist/templator .` on macOS and Linux. The local version string defaults to `dev`.

### What is cli_test.go?

Go discovers files ending in `_test.go` when you run `go test` and excludes them from normal builds. The root CLI tests belong to the same Go package as `main.go`. They exercise argument parsing, listings, diagnostics, local catalogs, destination conflicts, cancellation, and wizard/CLI parity. The parity test compares the generated file trees and contents. The executable test calls the real entry point in a subprocess so it can check exit codes and console output. [CLI tests](../cli_test.go)

| To check | Run from the repository root |
| --- | --- |
| Process exit codes and messages | `go test -v -run '^TestExecutable$' .` |
| Equivalent wizard and CLI output | `go test -v -run '^TestWizardParity$' .` |
| Keyboard navigation and palette swatches | `go test -v ./internal/wizard` |
| Environment checks | `go test -v ./internal/doctor` |
| All packages, including catalog validation, file generation, and upstream kit hashes | `go test -count=1 ./...` |

### Verify cross-platform builds

The five targets are Windows amd64, Linux amd64 and arm64, and macOS amd64 and arm64. The following shell loop builds all five into a temporary directory. Each cross-build checks compilation. Run the native binary in a terminal to exercise its interactive behavior.

```sh
build_dir=$(mktemp -d)
for target in windows/amd64 linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  os=${target%/*}
  arch=${target#*/}
  binary="$build_dir/templator-$os-$arch"
  if [ "$os" = windows ]; then binary="$binary.exe"; fi
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -o "$binary" . || exit 1
  go version -m "$binary" || exit 1
done
```

On Windows, this block runs the same check in a separate PowerShell process so subsequent builds in your terminal use their usual target.

```powershell
powershell -NoProfile -Command {
    $buildDir = Join-Path ([IO.Path]::GetTempPath()) ("templator-build-" + [guid]::NewGuid())
    New-Item -ItemType Directory -Path $buildDir | Out-Null
    $env:CGO_ENABLED = "0"
    foreach ($target in "windows/amd64","linux/amd64","linux/arm64","darwin/amd64","darwin/arm64") {
        $env:GOOS, $env:GOARCH = $target.Split("/")
        $name = "templator-$($env:GOOS)-$($env:GOARCH)"
        if ($env:GOOS -eq "windows") { $name += ".exe" }
        $binary = Join-Path $buildDir $name
        go build -o $binary .
        if ($LASTEXITCODE) { exit $LASTEXITCODE }
        go version -m $binary
        if ($LASTEXITCODE) { exit $LASTEXITCODE }
    }
}
```

## Where a change belongs

| Area | Responsibility |
| --- | --- |
| [main.go](../main.go) | Parses commands and flags, gates interactive input, lists catalog entries, and prints diagnostics and build instructions. Explicit and interactive creation call the same creation function. |
| [internal/wizard](../internal/wizard) | Collects the destination, template, and compatible palette. Handles arrow-key navigation, previews, and the numbered accessible mode. |
| [internal/catalog](../internal/catalog) | Loads TOML manifests, combines embedded and local catalogs, validates paths and metadata, and checks palette compatibility. |
| [internal/doctor](../internal/doctor) | Resolves executables, performs bounded read-only checks, and distinguishes missing host tools from uninitialized project dependencies. |
| [internal/generator](../internal/generator) | Plans the workspace, renders declared text files, copies native resources, and checks destination paths. Uses exclusive creation and tracks its own writes for cleanup on failure. |
| [assets/embed.go](../assets/embed.go) | Embeds the template and palette trees, including hidden workspace files. Rebuild to include an embedded asset change. |

To change a starter’s content, palette, dependencies, or printed commands, start with its manifest and workspace. The catalog guide includes a local development loop that works with an existing executable. [Catalog authoring](catalogs.md)

## Verify a starter change

1. Generate the starter into a fresh directory using the affected palette. Check the printed entry file and native commands against the generated README.
2. Edit an example, move the workspace, then run its documented commands from the new location with the appropriate tools available. Inspect the advertised output files. Check upstream notices and file digests when a starter bundles an official kit.
3. For wizard changes, try Up and Down in a short terminal, confirm the highlighted choice, and compare the result with explicit CLI flags. Try cancelling before generation. Go tests for the generator and catalog live alongside the CLI tests. [Generator and asset tests](../main_test.go)

## Project records

| Document | Use it for |
| --- | --- |
| [Specification](SPEC.md) | Product requirements, supported formats, architecture, and acceptance criteria |
| [Task tracker](TASK.md) | Completed milestones and remaining distribution work |
| [Milestone 1](MILESTONE-1.md) | Generator and local catalog bring-up |
| [Milestone 2](MILESTONE-2.md) | CLI, terminal wizard, environment checks, and parity |
| [Milestone 3](MILESTONE-3.md) | Native editing, relocation, and output review for the seven reference starters |
| [Milestone 4](MILESTONE-4.md) | Expanded starter pack, palettes, upstream kit verification, and Windows regression checks |

Repository-specific instructions for coding agents are in [Agents.md](../Agents.md).
