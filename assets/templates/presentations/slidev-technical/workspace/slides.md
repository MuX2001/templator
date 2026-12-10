---
theme: scholarly
fonts:
  webfonts: []
favicon: false
colorSchema: light
layout: cover
---

# Inside the calibration logger

Design review · Measurement systems

---
layout: pipeline
---

# Signal path

1. **Sampler** captures three voltages.
2. **Accumulator** verifies the count.
3. **Writer** commits one record.

---
layout: algorithm
---

# Commit a complete batch

~~~python
def summarize(samples):
    if len(samples) != 3:
        raise ValueError("Incomplete batch")
    return sum(samples) / len(samples)
~~~

---
layout: table-full
---

# Bench acceptance cases

| Input (mV) | Expected record |
| --- | --- |
| 8, 10, 12 | 10 mV |
| 12, 10, 8 | 10 mV |
| 8, 10 | Batch rejected |
