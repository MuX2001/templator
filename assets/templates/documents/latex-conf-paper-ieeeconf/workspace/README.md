# Robotics and control conference paper

Edit `root.tex` for the title, affiliation, and abstract. The two-column text, equation, figure, and table live in `sections/measurement.tex`. Edit references in `references.bib`.

From the workspace directory, run `latexmk -pdf "-outdir=.build" root.tex`. Open `.build/root.pdf`. pdfLaTeX uses the local `ieeeconf.cls` with US Letter and 10 pt type. BibTeX uses the bundled unsorted `IEEEtran.bst`. The kit also includes `IEEEtranS.bst` for sorted bibliographies.

Consult the target conference's current submission instructions before submitting. [Kit provenance and licenses](SOURCES.md)
