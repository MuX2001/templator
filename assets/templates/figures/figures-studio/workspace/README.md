# Scientific figure studio

Edit `plots/example.py` for the calibration curve, `diagrams/rollout.drawio` for the feature decision, and `diagrams/mean.excalidraw` for the reduction diagram. Change readings or move a node directly in its native source. The selected palette applies to plots. Use `plots/wide.mplstyle` for a two-column plot.

**Render plot**

```sh
python plots/example.py
```

**Export SVG (drawio)**

```sh
draw.io --export --format svg --output .build/rollout.svg diagrams/rollout.drawio
```

**Export PNG (drawio)**

```sh
draw.io --export --format png --output .build/rollout.png diagrams/rollout.drawio
```

**Export PDF (drawio)**

```sh
draw.io --export --format pdf --output .build/rollout.pdf diagrams/rollout.drawio
```

**Export SVG (excalidraw)**

Open diagrams/mean.excalidraw in Excalidraw and use Export image → SVG → .build/mean.svg

**Export PNG (excalidraw)**

Open diagrams/mean.excalidraw in Excalidraw and use Export image → PNG → .build/mean.png

Plot outputs are `.build/line.png`, `.build/line.pdf`, and `.build/line.svg`. Keep native sources alongside your exports. See `licenses/` for the three source notices.
