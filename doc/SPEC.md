# Templator — Project Specification

## 1. Objective

Templator is a lightweight, cross-platform, template-driven workspace generator for academic documents, presentations, technical reports, scientific plots, and diagrams.

Its purpose is to eliminate repetitive project initialization, provide professionally designed starter templates, and establish consistent visual conventions before document creation begins.

Templator is a **one-time project initializer**, not a document compiler, package manager, project manager, or runtime framework.

Once a workspace is generated, all subsequent editing, rendering, compilation, and exporting must be performed using the original toolchain independently of Templator.

### Core design principles

- Deterministic workspace generation.
- Native toolchain independence.
- Professionally curated design systems.
- Self-contained and portable workspaces.
- Minimal runtime dependencies.
- Extensibility through declarative templates rather than generator modifications.
- Low-context, agent-friendly authoring environments.
- Offline project generation.

## 2. Supported Workflows

| Workflow | Native source | Deliverable formats |
|---|---|---|
| Slidev | Markdown, Vue, CSS | HTML, PDF, PPTX |
| LaTeX Beamer | TEX | PDF |
| LaTeX | TEX, BIB | PDF |
| Pandoc | Markdown | PDF, DOCX, Markdown |
| Python / Matplotlib | Python | PNG, PDF, SVG |
| Draw.io | DRAWIO | SVG, PNG, PDF |
| Excalidraw | EXCALIDRAW | SVG, PNG |

Additional conversions may be performed using external tools explicitly documented by the corresponding template.

Source files must always be retained alongside exported deliverables.

Templator must not implement its own document rendering, diagram rendering, plotting, or format conversion functionality.

## 3. Starter Template Catalog

Templates are organized into four workflow categories.

### 3.1 Presentations

| Template ID | Backend | Purpose |
|---|---|---|
| `slidev-scholarly` | Slidev | Academic presentations and group meetings |
| `slidev-technical` | Slidev | Engineering presentations and system demonstrations |
| `beamer-academic` | LaTeX Beamer | Mathematics-heavy academic presentations |
| `beamer-minimal` | LaTeX Beamer | Clean, minimal research presentations |

### 3.2 Academic Documents

| Template ID | Backend | Purpose |
|---|---|---|
| `latex-conf-paper` | IEEEtran | IEEE conference papers |
| `latex-journal-paper` | IEEEtran | IEEE journal manuscripts |
| `latex-conf-paper-ieeeconf` | Venue-provided class | Applicable robotics and control conferences |
| `latex-preprint-double` | LaTeX | Two-column research preprints |
| `latex-preprint-single` | LaTeX | Single-column research and theoretical manuscripts |
| `latex-tech-report` | KOMA-Script | Technical reports and system design documents |
| `latex-math-note` | scrartcl | Mathematical derivations, theorems, and proofs |
| `latex-academic-cv` | LaTeX | Academic CVs |

Conference and journal templates must preserve official formatting requirements.

Venue-specific classes must be obtained from the corresponding official source. Do not substitute unrelated classes with similar names.

### 3.3 General Documents

| Template ID | Backend | Purpose |
|---|---|---|
| `pandoc-eisvogel` | Pandoc + LaTeX | Professional Markdown-based reports |
| `pandoc-minimal` | Pandoc | Lightweight documents and Word delivery |
| `pandoc-technical` | Pandoc + LaTeX | Engineering documentation with tables, equations, and figures |

PDF and DOCX styling must be implemented independently using native LaTeX templates and Word reference documents.

### 3.4 Scientific Figures and Diagrams

| Template ID | Backend | Purpose |
|---|---|---|
| `plotting-matplotlib` | Matplotlib | Publication-quality scientific plots |
| `diagram-drawio` | Draw.io | System architectures and technical diagrams |
| `diagram-excalidraw` | Excalidraw | Conceptual diagrams and illustrations |
| `figures-studio` | Combined figure toolchains | Standalone scientific figure production workspace |

Each individual figure template must also be reusable as a subdirectory inside an existing document or presentation workspace.

Figure creation must remain independent of document compilation.

## 4. User Interface

### 4.1 Installation

Templator is distributed as a compiled, standalone executable.

Supported platforms:

- Windows x86-64.
- Linux x86-64 and ARM64.
- macOS ARM64 and x86-64.

Windows distribution must include `templator.exe`, which the user can place in any installation directory and manually add to PATH.

An optional native Windows installer may be provided later, with user-selectable installation paths.

No Python, Node.js, Java, or other external runtime is required to execute Templator itself.

No administrative privileges are required for workspace generation.

### 4.2 Interactive Mode

Running either of the following commands launches the interactive TUI:

`templator`

`templator new`

The full-screen wizard collects three choices and ends with a review. Each page centers the picker horizontally and vertically in the available terminal space and keeps menu labels left-aligned.

1. **Starter.** Choose a catalog category and browse its starters by display name. Highlighting a starter shows its description, backend, outputs, and required tools. The preview appears beside the list in wide terminals and below it in narrow terminals.
2. **Color scheme.** Choose from the starter’s compatible palettes, with swatches drawn from their predefined tokens. A single compatible palette is selected automatically. Starters governed by official formatting requirements use their fixed native design.
3. **Project location.** Use the current directory, name a new directory, or supply a relative or absolute path.

Review the resolved destination, starter, and palette together. Users can go back or change the starter and retain compatible choices. Selecting **Create project** returns to the ordinary terminal, runs the shared read-only environment checks, generates the workspace, and prints the entry file and native build commands. Cancelling before confirmation leaves the destination untouched.

Both input and output must be terminals. The numbered text wizard supports the same choices, review, and cancellation when color is unavailable, `NO_COLOR` is nonempty, or `TERM=dumb`.

Environment warnings must not prevent workspace generation.

### 4.3 Non-interactive Mode

All interactive selections must also be available through command-line arguments.

Examples:

`templator new --template latex-math-note --palette native --dir ./notes`

`templator new --template slidev-scholarly --palette academic-blue --dir ./group-meeting`

`templator list templates`

`templator list palettes`

`templator doctor --template slidev-scholarly`

`templator --version`

Non-interactive creation requires a complete and valid selection. Invalid or incomplete explicit arguments must produce a clear error instead of silently switching to another template or palette.

Both interactive and non-interactive modes must use the same generation implementation.

No additional commands for building, rendering, exporting, updating, migrating, or managing generated projects are required.

## 5. System Architecture

Templator consists of five components.

| Component | Responsibility |
|---|---|
| CLI / TUI | Collect and validate user selections |
| Catalog | Discover templates and compatible color schemes |
| Generator | Copy template files and materialize selected configuration |
| Environment Checker | Report native toolchain availability |
| Embedded Assets | Store starter templates and curated design resources |

The generator must remain workflow-agnostic.

Adding another LaTeX, Slidev, Pandoc, plotting, or diagram template must not require modifications to the generator's source code.

Workflow-specific behavior belongs inside the corresponding template.

## 6. Template System

### 6.1 Template Sources

Two template sources are supported:

1. Built-in templates embedded in the executable using Go `embed`.
2. External templates stored in a user-specified local directory.

For example:

`templator new --templates-dir D:/MyTemplates`

External templates must use the same manifest and directory structure as built-in templates.

Duplicate template IDs must produce an explicit catalog validation error.

There is no remote template repository, automatic synchronization, dependency resolution system, or template cache.

Built-in templates are updated by releasing a new Templator executable. Existing workspaces are never modified automatically.

### 6.2 Template Structure

Every template is an independently maintainable directory:

    templates/
      latex-math-note/
        template.toml
        workspace/
          main.tex
          README.md
          style/
          assets/
          .vscode/
            tasks.json

The `workspace/` directory contains the complete native project skeleton.

The manifest contains generator-facing metadata and is not required by the generated project.

### 6.3 Template Manifest

Each `template.toml` declares:

- Schema version.
- Unique template ID.
- Human-readable name.
- Workflow category.
- Description.
- Backend toolchain.
- Supported deliverable formats.
- Primary source entry file.
- Compatible palettes.
- Default palette.
- Files requiring initialization-time substitution.
- Environment requirements.
- Native build and export instructions.
- Upstream template source, version, and license.

An illustrative manifest:

    schema_version = 1
    id = "latex-math-note"
    name = "Mathematical Note"
    category = "documents"
    backend = "latex"
    description = "Mathematical notes and derivations."
    entrypoint = "main.tex"
    outputs = ["pdf"]

    palettes = ["native", "academic-blue"]
    default_palette = "native"

    render_files = ["style/colors.tex"]

    [[requirements]]
    command = "latexmk"

    [[requirements]]
    command = "kpsewhich"
    args = ["scrartcl.cls"]
    expect = "nonempty_stdout"

    [[instructions]]
    name = "Build PDF"
    command = 'latexmk -pdf "-outdir=.build" main.tex'

The manifest must remain declarative.

Do not introduce arbitrary lifecycle hooks, executable template plugins, post-generation scripts, or a domain-specific programming language.

### 6.4 Generation Behavior

Workspace generation consists of:

1. Resolve the selected template and palette.
2. Validate template metadata and required design resources.
3. Check destination paths and file collisions.
4. Copy the workspace skeleton.
5. Render only explicitly declared configuration files.
6. Copy any selected native palette-specific assets.
7. Print the workspace summary.
8. Exit.

All other source files must be copied unchanged.

Binary files must never be passed through the text template engine.

Use custom delimiters such as `<%` and `%>` for Go template substitution to avoid conflicts with LaTeX, Vue, Markdown, and native template syntax.

Substitution must be restricted to explicitly listed initialization files.

Do not recursively interpret all project files as generator templates.

### 6.5 Filesystem Rules

- Existing files must never be silently overwritten.
- Initialization into a nonempty directory is allowed when no generated file collides with an existing file.
- All destination paths must remain inside the selected workspace.
- Generated files must not contain machine-specific absolute paths.
- Existing projects must not be modified unless explicitly initialized into a compatible destination.
- The same template, palette, and generation inputs must produce identical file contents.

## 7. Design System

### 7.1 Design Philosophy

Visual quality is established during template development, not during document generation.

Templator must use designs derived from established academic templates, recognized design systems, published scientific palettes, or manually reviewed professional designs.

Neither Templator nor an authoring agent should dynamically invent a new theme for each project.

Typography, spacing, layout geometry, heading hierarchy, and component appearance belong to the template.

The selected color scheme modifies only those visual properties explicitly exposed by that template.

### 7.2 Separate Document and Scientific Color Roles

Document colors and scientific visualization colors serve different purposes and must not be treated as interchangeable.

**Document design tokens:**

- Background.
- Surface.
- Foreground.
- Muted foreground.
- Primary.
- Accent.
- Border.

**Scientific visualization tokens:**

- Categorical color sequence.
- Sequential colormap.
- Diverging colormap.
- Axes color.
- Grid color.
- Figure background.

**Diagram design tokens:**

- Node fill.
- Node border.
- Node text.
- Connector.
- Emphasis fill.

Each template consumes only the token groups relevant to its workflow.

### 7.3 Curated Palette Catalog

Initial design options should include:

| Palette ID | Intended application |
|---|---|
| `native` | Original upstream template design |
| `academic-blue` | Light academic presentations and technical documents |
| `academic-neutral` | Restrained monochromatic document designs |
| `nord-dark` | Dark technical presentations |
| `okabe-ito` | Accessible categorical scientific visualization |
| `paul-tol` | Scientific visualization |
| `tableau-10` | General categorical charts |

These are proposed catalog entries. Their concrete colors, mappings, and applicable source attribution must be established and visually validated during template development.

Scientific color sequences must not automatically be used as document background or foreground colors.

A palette may contain multiple token groups, but it must not be required to support every workflow.

Every palette must record:

- Source and attribution.
- Version or reference.
- Applicable workflows.
- Concrete color values.
- Light or dark appearance.
- Relevant accessibility and print limitations.
- Redistribution conditions where applicable.

### 7.4 Native Style Materialization

Each template defines how its selected design tokens are represented in its native toolchain.

| Toolchain | Native styling representation |
|---|---|
| Slidev | CSS variables and theme configuration |
| LaTeX | Native color and style definitions in TEX/STY files |
| Beamer | Native Beamer color definitions |
| Pandoc PDF | YAML metadata and LaTeX template variables |
| Pandoc DOCX | Pre-authored reference DOCX variants |
| Matplotlib | MPLSTYLE and native colormaps |
| Draw.io | Native diagram styles and example elements |
| Excalidraw | Native scene files and styled example elements |

For DOCX and other binary design resources, use pre-authored, palette-specific variants rather than implementing binary file mutation in the generator.

Do not create a universal CSS-like styling engine.

The generator simply materializes native configuration files or copies pre-authored assets according to the manifest.

### 7.5 Typography and Layout

Every template must define its typography and layout independently of the selected color scheme.

Depending on the workflow, this includes:

- Font families.
- Font sizes and weights.
- Page or slide geometry.
- Margins and spacing.
- Heading hierarchy.
- Caption appearance.
- Table conventions.
- Equation appearance.
- Diagram stroke widths.
- Plot dimensions and export resolution.

Use redistributable fonts or fonts already required by the native workflow.

Missing fonts may be reported by the environment checker, but must never be automatically installed.

## 8. Generated Workspace Design

A generated workspace must be a normal native project, not a Templator-specific project.

### 8.1 Slidev Workspace

    my-presentation/
      slides.md
      package.json
      package-lock.json
      style.css
      layouts/
      components/
      assets/
      diagrams/
      design/
      .vscode/
        tasks.json
      .build/
      README.md
      .gitignore

Slidev-specific layouts, components, theme definitions, and overflow inspection belong to this workspace.

The workspace uses native npm and Slidev commands.

Project dependency installation must be performed explicitly by the user.

### 8.2 LaTeX Workspace

    my-paper/
      main.tex
      references.bib
      sections/
      style/
      figures/
      .vscode/
        tasks.json
      .build/
      README.md
      .gitignore

The project must support direct compilation through TeX Live and latexmk.

It must remain portable to another machine or Overleaf, subject only to its native LaTeX dependencies.

No Python plotting environment, Node.js package, Templator binary, or custom compilation wrapper may be required.

### 8.3 Pandoc Workspace

    my-document/
      document.md
      metadata.yaml
      templates/
        document.latex
        reference.docx
      defaults/
        pdf.yaml
        docx.yaml
        markdown.yaml
      assets/
      .vscode/
        tasks.json
      .build/
      README.md
      .gitignore

Use native Pandoc defaults files to define output-specific settings.

PDF generation and DOCX generation must have separate dependency requirements and styling resources.

### 8.4 Scientific Figure Workspace

    my-figures/
      plots/
        example.py
        publication.mplstyle
      diagrams/
        example.drawio
        example.excalidraw
      design/
      data/
      .vscode/
        tasks.json
      .build/
      README.md
      .gitignore

Each plotting or diagram toolchain remains independent.

Python is used only for Python-based plotting workflows.

Draw.io and Excalidraw must use their native editable source formats.

No universal figure-rendering wrapper is required.

### 8.5 Shared Workspace Conventions

- `.build/` stores generated deliverables and intermediate artifacts.
- Source files remain outside `.build/`.
- Assets must use relative paths.
- Build artifacts must be excluded from version control by default.
- Directory structures must follow the native workflow rather than a universal forced structure.
- Empty directories should exist only when required by the template.
- Design resources must be local to the workspace.

## 9. Academic Presentation Layout Library

The `slidev-scholarly` template must provide a finite, documented library of reusable layouts.

| Layout ID | Purpose |
|---|---|
| `cover` | Title slide |
| `section` | Section divider |
| `content` | Standard bullet content |
| `two-column` | Two-column content |
| `figure-left` | Figure left, text right |
| `figure-right` | Text left, figure right |
| `figure-full` | Full-page figure |
| `figure-caption` | Figure with explanatory caption |
| `two-figures` | Side-by-side figures |
| `grid-figures` | Multi-panel figures |
| `table-full` | Full-page table |
| `table-summary` | Table with key findings |
| `equation-full` | Full-page mathematical derivation |
| `equation-summary` | Equations above, explanation below |
| `algorithm` | Algorithm or pseudocode |
| `pipeline` | Architecture or processing pipeline |
| `results` | Experimental results and interpretation |
| `comparison` | Method comparison |
| `conclusion` | Conclusions and future work |
| `references` | References and acknowledgments |

The template must include representative examples for each layout.

Layout components must have established spacing, typography, and content regions.

An author should primarily select layouts and supply content rather than repeatedly modifying CSS.

Overflow inspection is a Slidev-specific template feature and must remain outside Templator's generator core.

It should identify overflowing slide content without automatically shrinking fonts or altering the intended design.

## 10. Native Build and Export

All generated projects must document their original build commands.

Examples:

| Workflow | Native command |
|---|---|
| Slidev development | `slidev` |
| Slidev HTML | `slidev build --out .build/html` |
| Slidev PDF | `slidev export --format pdf --output .build/slides.pdf` |
| Slidev PPTX | `slidev export --format pptx --output .build/slides.pptx` |
| LaTeX PDF | `latexmk -pdf "-outdir=.build" main.tex` |
| XeLaTeX PDF | `latexmk -xelatex "-outdir=.build" main.tex` |
| Pandoc PDF | `pandoc --defaults defaults/pdf.yaml` |
| Pandoc DOCX | `pandoc --defaults defaults/docx.yaml` |
| Python plots | `python plots/example.py` |
| Draw.io exports | Native desktop export or Draw.io CLI |
| Excalidraw exports | Native editor or supported external CLI |

Slidev commands may be exposed through native npm scripts using project-local dependencies.

Editable PPTX may be included when supported by the pinned Slidev version, with its rendering limitations documented separately.

The corresponding `.vscode/tasks.json` may expose these commands for convenient invocation.

VS Code tasks must invoke native tools directly or use the toolchain's own standard project scripts.

Do not require:

- Templator at build time.
- Make or Just.
- A shared Python build wrapper.
- Docker.
- A custom cross-workflow build engine.

## 11. Environment Checking

Environment checking is informational and read-only.

Checks must be scoped to the selected template or explicitly selected output target.

Supported checks should remain limited to:

- Executable availability.
- Installed version reporting.
- Required native resource availability.
- Required font availability where a reliable native check exists.

Examples:

| Toolchain | Checks |
|---|---|
| LaTeX | `latexmk`, selected TeX engine, required classes via `kpsewhich` |
| Slidev | Node.js, npm, project-local dependencies when present |
| Pandoc | Pandoc and the selected PDF engine, if applicable |
| Matplotlib | Python and Matplotlib availability in the selected environment |
| Draw.io | Native executable availability where discoverable |
| Excalidraw | Applicable local editor or explicitly selected CLI |

All checks must run without installing dependencies, modifying configuration, or accessing package repositories.

Probe commands must use executable-plus-argument invocation rather than arbitrary shell evaluation.

External templates containing executable probes must be treated as trusted user-supplied configuration.

Environment results must distinguish:

- Available.
- Missing.
- Not yet initialized.
- Unable to verify.

Project-local dependencies that have not yet been installed must not be reported as broken global installations.

Environment checks do not guarantee that a project can compile successfully.

Actual compilation is a separate responsibility of template validation and downstream native tooling.

## 12. Agent-Friendly Authoring

Generated projects should be easy to use with coding agents without introducing an agent-management framework.

Each workspace contains a concise README describing:

- The primary content entry file.
- Available layouts or document components.
- Native build commands.
- Expected artifact locations.
- Relevant design resources.

Design definitions should be isolated from content wherever practical.

For example:

- Slidev content is authored in `slides.md`.
- LaTeX content is authored in `main.tex` and `sections/`.
- Pandoc content is authored in `document.md`.
- Scientific figures are authored through their native source files.

The agent should be able to work directly with these files using an explicitly supplied task prompt.

Do not generate AGENTS.md files, agent hierarchies, mandatory skills, instruction registries, or agent orchestration infrastructure.

## 13. Implementation

### 13.1 Technology Stack

- Language: Go.
- Interactive wizard: Charm Huh.
- CLI argument parsing: Go standard library.
- Embedded resources: `embed`.
- Manifest format: TOML.
- Initialization-time substitution: `text/template`.
- Filesystem operations: `os`, `io/fs`, `path/filepath`.
- Environment probes: `os/exec`.
- Testing: Go standard `testing` package.

Keep dependencies limited to functionality directly required by the application.

### 13.2 Repository Structure

The layout below is the proposed structure. For the current packages, test files, and documentation, see the [development guide](README.md).

    templator/
      go.mod
      go.sum
      main.go
      internal/
        cli/
        wizard/
        catalog/
        generator/
        doctor/
      assets/
        embed.go
        templates/
          presentations/
          documents/
          figures/
        palettes/
      tests/
        fixtures/
        golden/
      README.md
      LICENSE

The core implementation should remain compact.

Do not introduce service containers, databases, event systems, dependency injection frameworks, plugin execution runtimes, or unnecessary abstraction layers.

## 14. Validation Strategy

### 14.1 Generator Validation

Validate the generator independently using small fixture templates.

Required tests:

- Built-in template discovery.
- External template discovery.
- Manifest validation.
- Duplicate ID detection.
- Palette compatibility.
- Correct file copying.
- Restricted configuration substitution.
- Binary file preservation.
- Destination collision detection.
- Deterministic output.
- Identical generation behavior across interactive and non-interactive modes.
- Successful generation when the native toolchain is absent.

These tests must not require any document rendering environment.

### 14.2 Template Validation

Validate each starter template independently using its actual native toolchain.

Required validation:

- Native source opens correctly.
- Declared build commands work.
- Declared output formats are produced.
- Design configurations are applied correctly.
- Fonts and assets resolve.
- Representative examples render correctly.
- Layouts do not exhibit unintended clipping or overflow.
- Workspaces remain functional after being moved to another directory.
- No generated workspace requires Templator to remain installed.

Visual acceptance must be performed on the starter template itself before embedding it in a release.

Generator correctness and template quality are separate acceptance criteria.

## 15. Implementation Roadmap

### Phase 1 — Minimal Generator

Implement:

- CLI argument parsing.
- Embedded template catalog.
- TOML manifest parsing.
- Template copying.
- Restricted file substitution.
- Destination validation.
- Deterministic generation tests.

Use a minimal fixture template.

Do not begin by implementing the full starter template catalog.

### Phase 2 — TUI and Environment Checking

Implement:

- Three-stage interactive wizard.
- Template descriptions.
- Compatible palette selection.
- Color previews.
- Read-only environment checking.
- Final project summary.

Verify that the TUI and CLI use the same generation core.

### Phase 3 — Reference Templates

Develop and validate one representative template for each backend family:

- `slidev-scholarly`.
- `beamer-academic`.
- `latex-math-note`.
- `pandoc-eisvogel`.
- `plotting-matplotlib`.
- `diagram-drawio`.
- `diagram-excalidraw`.

These templates establish native configuration conventions and verify that the manifest schema can support different toolchains without backend-specific generator logic.

### Phase 4 — Starter Pack Expansion

Complete the remaining template catalog.

Add curated palette definitions, layout libraries, example documents, scientific plotting presets, and native reference assets.

Do not modify the generator merely to accommodate the visual requirements of an individual template.

### Phase 5 — Distribution

Produce standalone release binaries for supported platforms.

Include:

- Windows EXE.
- Linux executable.
- macOS executable.
- Version information.
- Third-party license attribution.
- Installation instructions.
- Template catalog documentation.

Release builds must contain the validated built-in starter pack.

## 16. Non-goals

Templator explicitly does not provide:

- Document compilation.
- Universal rendering.
- Package installation.
- Environment configuration.
- Dependency provisioning.
- Project lifecycle management.
- Automatic template updates.
- Cloud synchronization.
- Remote template marketplaces.
- Universal styling engines.
- Content generation.
- Agent orchestration.
- Automatic document layout optimization.

These features are outside the project scope and must not be implemented as part of the generator.

## 17. Definition of Done

Templator is complete when a user can:

1. Obtain the standalone executable.
2. Place it in a user-selected directory and make it available through PATH.
3. Launch the initialization wizard.
4. Select a project location, template, and compatible design scheme.
5. Receive informational environment warnings.
6. Generate a complete native workspace.
7. Edit, compile, export, and collaborate using the original toolchain without invoking Templator again.

The generator must also pass the following independence test:

**Deleting the Templator executable immediately after workspace generation must have no effect on the generated project's functionality.**
