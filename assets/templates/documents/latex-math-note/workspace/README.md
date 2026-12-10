# Mathematical note

Edit `main.tex`. The example derives the squared-error cost of shifting a sample mean, then checks the result on three readings. The preamble selects KOMA-Script’s `scrartcl`, 11-point Latin Modern, and the AMS math and theorem environments.

To add a result, copy the `theorem` and `proof` blocks into the body before `\end{document}`. Give each theorem a unique `\label{thm:...}` and cite it with `Theorem~\ref{thm:...}`. For one equation number across several lines, put `aligned` inside `equation`, align on `&=`, and place a unique `\label{eq:...}` in the equation. Refer to it with `\eqref{eq:...}`. Numbering updates on rebuild.

Run `latexmk -pdf "-outdir=.build" main.tex` from this directory and open `.build/main.pdf`. TeX Live supplies the class, fonts, and AMS packages.

Derived from Markus Kohm’s KOMA-Script 3.48 margin-note example. The math example and layout adaptations are local. See `lppl.txt`. [Upstream KOMA-Script](https://ctan.org/pkg/koma-script)
