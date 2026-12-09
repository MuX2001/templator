"""
=========
Line plot
=========

Create a basic line plot.
"""

from pathlib import Path

import numpy as np
from matplotlib.figure import Figure

# Data for plotting
t = np.arange(0.0, 2.0, 0.01)
s = 1 + np.sin(2 * np.pi * t)

fig = Figure()
ax = fig.subplots()
ax.plot(t, s)

ax.set(xlabel='time (s)', ylabel='voltage (mV)',
       title='About as simple as it gets, folks')
ax.grid()

output = Path(__file__).resolve().parents[1] / ".build"
output.mkdir(exist_ok=True)
for extension in ("png", "pdf", "svg"):
    fig.savefig(output / f"line.{extension}")
