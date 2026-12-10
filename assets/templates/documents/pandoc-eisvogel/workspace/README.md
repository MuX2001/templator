# Technical report with Eisvogel

Edit `document.md` to change the metadata, equation, table, or figure caption. The local figure in `assets/loss.png` plots the three readings in the report using Matplotlib’s native style. Replace it with your own image and keep the Markdown link relative.

Run the native commands from the workspace root.

- `pandoc --defaults defaults/pdf.yaml` writes `.build/document.pdf` using XeLaTeX and `templates/eisvogel.latex`.
- `pandoc --defaults defaults/docx.yaml` writes `.build/document.docx` using Word styles from `templates/reference.docx`.
- `pandoc --defaults defaults/markdown.yaml` writes `.build/document.md`. Its Pandoc image filter adjusts local image links for the output directory.

Keep `assets/` with the workspace when moving it. The exported Markdown refers to `../assets/loss.png`. The Word and Markdown outputs require only Pandoc.

The PDF design comes from Eisvogel 3.2.0. The Word reference is Pandoc 3.6.4’s default. See the licenses and resource hashes in `templates/`. [Upstream Eisvogel example](https://github.com/Wandmalfarbe/pandoc-latex-template/tree/v3.2.0/examples/basic-example)
