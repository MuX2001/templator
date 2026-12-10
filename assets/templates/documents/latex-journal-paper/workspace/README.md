# IEEE journal paper

Edit the title, authors, affiliations, and abstract in `main.tex`. The equation, editable LaTeX figure, and table are in `sections/measurement.tex`. Edit the cited book in `references.bib`. latexmk runs pdfLaTeX and BibTeX using the installed IEEEtran class and bibliography style.

Adapted from Michael Shell’s `bare_jrnl.tex` V1.4b (2015-08-26), distributed with IEEEtran 1.8b under LPPL 1.3. This workspace uses the class’s journal mode and native typography. [Upstream source and license](https://ctan.org/pkg/ieeetran)

Build from this directory with `latexmk -pdf "-outdir=.build" main.tex`. Open `.build/main.pdf` to review the result.
