---
title: "Choosing a constant calibration value"
author: "Measurement group"
lang: en
---

# Calibration loss

A logger stores one voltage estimate for three readings of 8, 10, and 12 mV.
For a candidate value $c$ in millivolts, the mean squared error is

$$
L(c) = \frac{(8-c)^2 + (10-c)^2 + (12-c)^2}{3}.
$$

| Estimate (mV) | Residuals (mV) | Mean squared error (mV²) |
|--------------:|:---------------|-------------------------:|
|            10 | −2, 0, 2       |                     2.67 |
|            11 | −3, −1, 1      |                     3.67 |

Table: Errors at the sample mean and one millivolt above it.

![Error across candidate estimates. The dot marks the sample mean.](assets/loss.png){width=65%}

The symmetric curve shows that moving either way from 10 mV adds the
same penalty. A one-millivolt shift adds 1 mV² to the loss. The remaining
8/3 mV² at the minimum comes from variation among the readings.
