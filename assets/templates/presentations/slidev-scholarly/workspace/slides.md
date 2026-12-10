---
theme: scholarly
fonts:
  webfonts: []
favicon: false
colorSchema: light
layout: cover
---

# The cost of a biased reading

A three-measurement calibration study

Measurement group · Research seminar

---
layout: section
---

# One record per batch

From a voltage trace to a stored estimate

---
layout: content
---

# Three readings, one estimate

- Sample three times at a fixed interval.
- Store one voltage in the log.
- Evaluate the choice against every reading.

---
layout: two-column
---

## Instrument

The sensor reports 8, 10, and 12 mV.

::right::

## Recorder

Memory permits a single estimate per batch.

::heading::

# Two views of the same batch

---
layout: figure-left
---

![Loss versus estimate](./assets/loss.png)

::right::

## Minimum at 10 mV

Each point on the curve averages three squared residuals.

::heading::

# A bowl-shaped loss

---
layout: figure-right
---

## A symmetric sample

Two readings sit equally far from the center.

::right::

![Three measured voltages](./assets/readings.png)

::heading::

# Where does the spread come from?

---
layout: figure-full
---

# The minimum and its neighborhood

![Loss versus estimate](./assets/loss.png)

---
layout: figure-caption
---

# Voltage at each sample

![Three measured voltages](./assets/readings.png)

::caption::

The first and third readings differ by 4 mV.

---
layout: two-figures
---

![Three measured voltages](./assets/readings.png)

::right::

![Loss versus estimate](./assets/loss.png)

::heading::

# From measurements to loss

---
layout: grid-figures
---

![Voltage readings by sample](./assets/readings.png)

![Residuals about the batch mean](./assets/residuals.png)

::right::

![Loss versus estimate](./assets/loss.png)

![Cost of three stored estimates](./assets/estimates.png)

::heading::

# Measurements and model

---
layout: table-full
---

# Two candidate estimates

| Estimate (mV) | Mean squared error (mV²) |
| --- | --- |
| 10 | 2.67 |
| 11 | 3.67 |

---
layout: table-summary
---

# The cost of rounding up

| Estimate (mV) | Mean squared error (mV²) |
| --- | --- |
| 10 | 2.67 |
| 11 | 3.67 |

::summary::

Storing 11 mV adds exactly 1 mV² to the mean squared error.

---
layout: equation-full
---

# Remove the cross term

$$
\begin{aligned}
L(10+d)&=\tfrac13[(-2-d)^2+d^2+(2-d)^2]\\
       &=\tfrac13(8+3d^2)\\
       &=\tfrac83+d^2 .
\end{aligned}
$$

---
layout: equation-summary
---

# Scatter and bias

$$
L(10+d) = \tfrac83 + d^2 . 
$$

::summary::

The first term is the scatter already present. The second is the price of shifting the stored value.

---
layout: algorithm
---

# Compute one stable record

~~~text
read a complete batch
estimate ← sum(batch) / count(batch)
loss ← mean((sample − estimate)² for sample in batch)
write timestamp, estimate, loss
~~~

---
layout: pipeline
---

# From probe to recorder

1. **Sample** three voltages.
2. **Accumulate** their sum and count.
3. **Record** the mean and timestamp.

---
layout: results
---

# The mean wins on both checks

| Estimate (mV) | Mean squared error (mV²) |
| --- | --- |
| 10 | 2.67 |
| 11 | 3.67 |

::summary::

Reversing the sample order leaves both estimates’ losses unchanged.

---
layout: comparison
---

## Mean

Keeps the center of each batch. Residuals sum to zero.

::right::

## Latest sample

Stores 12 mV for this batch. Its 2 mV offset adds 4 mV² of loss.

::heading::

# Two storage policies

---
layout: conclusion
---

# Store the mean

- Use the mean when squared error is the criterion.
- Record sample count to catch incomplete batches.
- Test the rule on batches with a drifting baseline.

---
layout: references
---

# Sources and acknowledgments

Gilbert Strang, *Introduction to Linear Algebra*, fifth edition (2016). Least-squares approximation.

Figures use the three readings shown in this talk. Presentation styling builds on Jiaxin Peng’s Scholarly theme.
