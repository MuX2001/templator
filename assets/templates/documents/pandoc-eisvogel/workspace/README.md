# Eisvogel report

Edit the frontmatter, sections, code block, and equation in `document.md`. Each output has its own Pandoc defaults file.

- `pandoc --defaults defaults/pdf.yaml` writes `.build/document.pdf` using XeLaTeX and `templates/eisvogel.latex`.
- `pandoc --defaults defaults/docx.yaml` writes `.build/document.docx` using the paragraph and character styles from `templates/reference.docx`.
- `pandoc --defaults defaults/markdown.yaml` writes `.build/document.md`.

Run the commands from this directory. The Word and Markdown outputs require only Pandoc. The upstream equation uses display math delimiters here so all three writers can render it.

Upstream source and revision — https://github.com/Wandmalfarbe/pandoc-latex-template/tree/v3.2.0/examples/basic-example and Pandoc 3.6.4 default reference.docx (Eisvogel 3.2.0 and Pandoc 3.6.4). Redistribution terms — BSD-3-Clause (Eisvogel) and Pandoc distribution notices in templates/.
