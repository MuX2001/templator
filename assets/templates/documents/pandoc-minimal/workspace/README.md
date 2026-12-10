# Minimal Markdown document

Edit `document.md`. The Word output uses `templates/native.docx`. The PDF uses Pandoc’s native LaTeX template.

Run each command from the workspace root.

- `pandoc --defaults defaults/pdf.yaml` writes `.build/document.pdf` using XeLaTeX.
- `pandoc --defaults defaults/docx.yaml` writes `.build/document.docx` using Pandoc.
- `pandoc --defaults defaults/markdown.yaml` writes `.build/document.md` with relative image links.

The reference file comes from Pandoc 3.6.4. See the notices under `templates/`.
