# Logger design review

Edit the four examples in `slides.md` to describe your system, pipeline, algorithm, and acceptance cases. Duplicate the corresponding layout block to add a slide. The selected palette is in `design/palette.css`.

The frontmatter selects Scholarly and local font fallbacks. With a supported Node version (20.19.x or 22.12+) and pnpm 9.15.9, prepare dependencies with `pnpm install --frozen-lockfile`. PDF and PPTX export also require the matching Playwright Chromium. Preview with `npm run dev`.

- `npm run build` writes `.build/html/index.html`. Serve the output directory with a static HTTP server.
- `npm run export:pdf` writes `.build/slides.pdf`.
- `npm run export:pptx` writes `.build/slides.pptx`. Each slide is an image. Edit the Markdown and rebuild for content changes.

Adapted from the Scholarly Quick Start, theme 0.3.5 and Slidev 52.9.1. See `LICENSE`. [Upstream theme](https://github.com/jxpeng98/slidev-theme-scholarly)
