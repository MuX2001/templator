# Scholarly research talk

Edit the matching example in `slides.md`. Each slide shows one layout. Copy its frontmatter and slot markers to add another. The figures show the readings, residuals, loss curve, and cost of three candidate estimates. Replace the image and its alt text together.

| Layout | Example | Extra slots |
|---|---|---|
| `cover` | The cost of a biased reading | Default body |
| `section` | One record per batch | Default body |
| `content` | Three readings, one estimate | Default body |
| `two-column` | Two views of the same batch | right, heading |
| `figure-left` | A bowl-shaped loss | right, heading |
| `figure-right` | Where does the spread come from? | right, heading |
| `figure-full` | The minimum and its neighborhood | Default body |
| `figure-caption` | Voltage at each sample | caption |
| `two-figures` | From measurements to loss | right, heading |
| `grid-figures` | Measurements and model | right, heading |
| `table-full` | Two candidate estimates | Default body |
| `table-summary` | The cost of rounding up | summary |
| `equation-full` | Remove the cross term | Default body |
| `equation-summary` | Scatter and bias | summary |
| `algorithm` | Compute one stable record | Default body |
| `pipeline` | From probe to recorder | Default body |
| `results` | The mean wins on both checks | summary |
| `comparison` | Two storage policies | right, heading |
| `conclusion` | Store the mean | Default body |
| `references` | Sources and acknowledgments | Default body |

The frontmatter selects Scholarly and local font fallbacks. With a supported Node version (20.19.x or 22.12+) and pnpm 9.15.9, prepare dependencies with `pnpm install --frozen-lockfile`. PDF and PPTX export also require the matching Playwright Chromium. Preview with `npm run dev`.

- `npm run build` writes `.build/html/index.html`. Serve the output directory with a static HTTP server.
- `npm run export:pdf` writes `.build/slides.pdf`.
- `npm run export:pptx` writes `.build/slides.pptx`. Each slide is an image. Edit the Markdown and rebuild for content changes.

Adapted from the Scholarly Quick Start, theme 0.3.5 and Slidev 52.9.1. See `LICENSE`. [Upstream theme](https://github.com/jxpeng98/slidev-theme-scholarly)

## Inspect overflow

With the preview running, run `npm run inspect:overflow` in a second terminal. It opens each slide in the presentation view, reports slide numbers that exceed the canvas or clip their content, and exits with status 1 on overflow. For a different port, pass the preview URL after `--`. Resolve overflow by editing the slide content or choosing another layout.
