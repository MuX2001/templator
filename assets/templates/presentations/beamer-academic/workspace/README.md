# Academic conference talk

Edit the title block and the two content frames in `main.tex`. The model frame introduces a sensor measurement and an equation. The result frame aligns the derivation and reveals three interpretations in sequence. Copy a `frame` for a new slide. Use `<2->` to reveal a bullet on the second overlay. The preamble selects the upstream Warsaw theme and Latin Modern fonts.

From the workspace root run `latexmk -pdf "-outdir=.build" main.tex`. Open `.build/main.pdf` and advance through the result frame to check the overlay sequence.

Adapted from Till Tantau’s Beamer 3.76 conference talk. See the permission notice in `main.tex` and `gpl-2.0.txt`. [Upstream talk](https://github.com/josephwright/beamer/blob/v3.76/doc/solutions/conference-talks/conference-ornate-20min.en.tex)
