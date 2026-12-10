# A single-column scientific figure

Run `python plots/example.py` from this directory with NumPy and Matplotlib available. The script writes `.build/line.png`, `.build/line.pdf`, and `.build/line.svg` headlessly. You can place this entire workspace in a paper’s figures directory and use those exports by relative path.

Edit `readings` in the script to change the measurements. The curve gives the mean squared error of each constant estimate, and the dot marks the minimum. Edit axis labels and units together when changing the measured quantity. In `plots/publication.mplstyle`, the figure size is 3.5 × 2.4 inches, with 9-point type and a 1.4-point line. At 300 dpi the PNG measures 1050 × 720 pixels. PDF and SVG retain vector lines and text outlines or embedded fonts.

The palette in `plots/colors.mplstyle` controls the line cycle. Select `wide.mplstyle` in the script for a 7 × 3 inch panel. The native selection uses Matplotlib’s default colors and bundled DejaVu Sans. Adapted from the Matplotlib 3.10.0 line-plot example. See `LICENSE`. [Upstream example](https://github.com/matplotlib/matplotlib/blob/v3.10.0/galleries/examples/lines_bars_and_markers/simple_plot.py)
