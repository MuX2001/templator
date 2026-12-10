# Technical design note

Edit `document.md`. Replace the chart in `assets/` and keep the equation and table consistent with your measurements. PDF headings use `style/headings.tex`. Word reads the pre-authored reference selected in `defaults/docx.yaml`.

Run each command from the workspace root.

- `pandoc --defaults defaults/pdf.yaml` writes `.build/document.pdf` using XeLaTeX.
- `pandoc --defaults defaults/docx.yaml` writes `.build/document.docx` using Pandoc.
- `pandoc --defaults defaults/markdown.yaml` writes `.build/document.md` with relative image links.

The reference file comes from Pandoc 3.6.4. See the notices under `templates/`. The two derived references change the title and heading styles to the selected palette’s primary color.
