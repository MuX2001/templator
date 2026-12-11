# Templator

Templator creates an editable project for a paper, slide deck, report, plot, or diagram. Pick a starter and a color palette. Templator writes the project files, tells you which file to edit, and prints the command to build or export your work. The built-in starters work offline.

## Get the command

If you already have the executable, run it from its folder with `.\templator.exe` in Windows PowerShell or `./templator` on macOS and Linux. If its folder is on your `PATH`, use `templator` as in the examples below.

**Building from this repository?** With Go 1.25 or later, run the block for your system from the repository root. It puts the executable on your current terminal’s `PATH`.

**Windows PowerShell**

```powershell
go build -o .\dist\templator.exe .
$env:Path = (Resolve-Path .\dist).Path + ";" + $env:Path
templator --version
```

**macOS or Linux**

```sh
go build -o ./dist/templator .
export PATH="$PWD/dist:$PATH"
templator --version
```

A local build prints `templator dev`. Once built, the executable runs on its own. You need the starter’s native tools when you want to build its output.

## Create your first project

Open a terminal in the folder where you keep your projects and start the wizard.

```sh
templator new
```

For a first paper, choose **documents** → **Robotics and control conference paper**. Its fixed **Upstream design** is selected automatically. Choose **New directory**, enter `my-paper`, then check the full destination and select **Create project**.

Use ↑ and ↓ to browse, Enter to select, Shift+Tab to go back, and Ctrl+C to cancel. The highlighted starter’s preview lists its outputs and required tools. With `NO_COLOR=1` or `TERM=dumb`, enter numbered choices and use `:back` or `:quit` at a prompt.

To create the same project in a script, supply all three flags. Pick a fresh directory for each run.

```sh
templator new --template latex-conf-paper-ieeeconf --palette native --dir ./my-paper
```

Open `my-paper/root.tex` to change the title and authors. Inside `my-paper`, edit the body in `sections/measurement.tex` and the bibliography in `references.bib`. With latexmk, pdfLaTeX, and BibTeX available, these commands build the PDF.

```sh
cd my-paper
latexmk -pdf "-outdir=.build" root.tex
```

Open `.build/root.pdf`. Keep the quotes around `"-outdir=.build"` when using PowerShell. Each starter includes its own README with its entry file, prerequisites, and export instructions.

## Choose a starter

```sh
templator list templates
templator list palettes
```

| What you want to make | Template IDs | What you edit |
| --- | --- | --- |
| IEEE conference or journal paper | `latex-conf-paper`, `latex-journal-paper` | `main.tex` |
| Robotics or control paper using PaperCept’s class | `latex-conf-paper-ieeeconf` | `root.tex` |
| Preprint, report, math note, or CV | `latex-preprint-single`, `latex-preprint-double`, `latex-tech-report`, `latex-math-note`, `latex-academic-cv` | `main.tex` |
| Slide deck | `slidev-scholarly`, `slidev-technical` | `slides.md` |
| LaTeX presentation | `beamer-academic`, `beamer-minimal` | `main.tex` |
| Markdown document for PDF, Word, or Markdown export | `pandoc-minimal`, `pandoc-technical`, `pandoc-eisvogel` | `document.md` |
| Scientific plot or figure collection | `plotting-matplotlib`, `figures-studio` | `plots/example.py` |
| Editable diagram | `diagram-drawio`, `diagram-excalidraw` | `starter.drawio` or `starter.excalidraw` |

Every built-in starter accepts `--palette native` for its original appearance. The wizard shows the palettes that work with your chosen template. To try a Slidev talk with the Nord dark palette, return to your projects folder and run these commands.

```sh
templator new --template slidev-technical --palette nord-dark --dir ./talk
templator doctor --template slidev-technical --dir ./talk
```

## Common questions

- **A tool is missing. Can I still edit?** Yes. Templator reports missing tools and creates the workspace. Open its README for the prerequisites for your chosen output. Run `templator doctor --template ID` to check host tools, or add `--dir PATH` to check an existing project’s local dependencies. A new Slidev project reports **Not yet initialized** until its dependencies are present.
- **Can I use an existing folder?** Yes. Unrelated files can coexist with the starter. If a generated path conflicts, creation stops and the existing file is preserved. Choose a fresh destination to try another starter.
- **How do I use the CLI in a script?** Supply `--template`, `--palette`, and `--dir` to `new` when input or output is redirected. Successful creation and completed diagnostic reports exit with code 0, including reports with warnings. Errors exit with code 1.
- **Can I use my own template?** Run `templator new --templates-dir ./my-catalog` to open the wizard with a local catalog. [Local catalog guide](doc/catalogs.md)

For builds, tests, implementation details, and the roadmap, see the [development guide](doc/README.md).
