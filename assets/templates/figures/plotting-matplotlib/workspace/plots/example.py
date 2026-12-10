"""Compare constant estimates of three voltage readings."""
from pathlib import Path

import numpy as np
from matplotlib import style
from matplotlib.figure import Figure

PLOTS = Path(__file__).resolve().parent
readings = np.array([8.0, 10.0, 12.0])
candidates = np.linspace(readings.min() - 1, readings.max() + 1, 121)
loss = ((candidates[:, None] - readings) ** 2).mean(axis=1)
best = readings.mean()

with style.context([PLOTS / "publication.mplstyle", PLOTS / "colors.mplstyle"]):
    figure = Figure(layout="constrained")
    axes = figure.subplots()
    axes.plot(candidates, loss)
    axes.plot(best, readings.var(), "ko", markersize=4)
    axes.annotate("Mean fit", (best, readings.var()), xytext=(0, 10),
                  textcoords="offset points", ha="center")
    axes.set(xlabel="Constant estimate (mV)", ylabel="Mean squared error (mV²)")
    axes.set_ylim(bottom=0)
    output = PLOTS.parent / ".build"
    output.mkdir(exist_ok=True)
    for extension in ("png", "pdf", "svg"):
        figure.savefig(output / f"line.{extension}")
