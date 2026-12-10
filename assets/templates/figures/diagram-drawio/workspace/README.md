# Feature rollout

Open `starter.drawio` in Draw.io. Trace an incoming request to the beta-tester decision. The Yes branch opens the preview interface and the No branch keeps the standard interface. Double-click an outcome to rename it. Drag the node to reposition it and the attached branch will follow. Double-click an edge label to change the decision text.

Save the editable diagram, then use **File → Export as** to create `.build/diagram.svg`, `.build/diagram.png`, or `.build/diagram.pdf`. With the desktop CLI run `draw.io --export --format svg --output .build/diagram.svg starter.drawio`. Substitute `png` or `pdf` for both the format and extension. Outputs are relative to this directory, including when it lives inside a paper.

This redrawing adapts the feature-toggle scenario from jgraph’s diagram collection. It uses Draw.io’s native shape styles. See `LICENSE`. [Upstream example and revision](https://github.com/jgraph/drawio-diagrams/blob/844e04e13de45dec8e5c57b503b66ef859517bca/blog/feature-flag-toggle.drawio)
