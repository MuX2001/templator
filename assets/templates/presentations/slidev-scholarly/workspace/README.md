# Scholarly presentation

Edit the title, author, and introduction in `slides.md`. Its frontmatter selects the Scholarly theme and uses local font fallbacks for offline export. Add local overrides in `style.css`. With Node.js 20.19.x or 22.12+ and pnpm 9.15.9, use `pnpm install --frozen-lockfile` to prepare the pinned dependencies. PDF and PPTX export also require Playwright Chromium. Use `npm run dev` to preview.

- `npm run build` writes `.build/html/index.html`. Serve `.build/html` with a static HTTP server.
- `npm run export:pdf` writes `.build/slides.pdf`.
- `npm run export:pptx` writes `.build/slides.pptx` with slides rendered as images.

Upstream source and revision — https://github.com/jxpeng98/slidev-theme-scholarly (README, Quick Start) (slidev-theme-scholarly 0.3.5 and Slidev 52.9.1). Redistribution terms — MIT (see LICENSE).
