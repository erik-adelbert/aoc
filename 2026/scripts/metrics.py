"""
metrics.py -- input size, timing and LOC per day, as shares of the year's total

Run from the 2026 directory: python3 scripts/metrics.py
Writes images/metrics.png. Keep the data below in sync with the README tables.

The three measures have unrelated units and scales, so each one is shown as
the day's share of its own 12-day total: one axis, comparable bars.
"""

import matplotlib.pyplot as plt
from matplotlib.patches import FancyBboxPatch, Rectangle

# Data, per day

# Go benchmark, μs (Timings table)
times = {
    1: 2.3,
    2: 0.3,
    3: 82.8,
    4: 49.3,
    5: 92.0,
    6: 20.2,
    7: 64.9,
    8: 0.2,
    9: 357.3,
    10: 859.982,
    11: 22.6,
    12: 251.8,
}

# Input chars, rounded-up upper bounds (More Metrics > Inputs)
chars = {
    1: 10_000,
    2: 1_000,
    3: 25_000,
    4: 25_000,
    5: 50,
    6: 25_000,
    7: 25_000,
    8: 60,
    9: 20_000,
    10: 7_000,
    11: 6_000,
    12: 30_000,
}

# Go source lines (More Metrics > LOC)
loc = {
    1: 93,
    2: 62,
    3: 107,
    4: 70,
    5: 167,
    6: 123,
    7: 236,
    8: 105,
    9: 284,
    10: 445,
    11: 129,
    12: 241,
}

# Colors and text color
text_color = "#808080"  # medium gray text, as in barchart.py


def style(ax):
    ax.tick_params(colors=text_color)  # axis tick labels
    ax.spines["top"].set_visible(False)
    ax.spines["right"].set_visible(False)
    ax.spines["left"].set_color(text_color)
    ax.spines["bottom"].set_color(text_color)
    ax.patch.set_alpha(0.0)


series = [  # categorical slots 1-3, validated on white and on #0d1117
    ("Input size", chars, "#257de0"),
    ("Timing", times, "#f47230"),
    ("LOC", loc, "#00b894"),
]

days = list(range(1, 13))

bar_w, gap = 0.22, 0.03  # in day slots: 3 bars + 2 gaps, the rest is air
radius_px = 4  # rounded data end

fig, ax = plt.subplots(figsize=(10, 4.5))
style(ax)

shares = {
    name: [100 * data[d] / sum(data.values()) for d in days] for name, data, _ in series
}
top = max(max(s) for s in shares.values())
ax.set_xlim(0.4, 12.6)
ax.set_ylim(0, top * 1.05)

ax.set_xticks(days)
ax.set_xlabel("Day", color=text_color)
ax.set_ylabel("Share of 2026 total (%)", color=text_color)
ax.yaxis.grid(True, color=text_color, alpha=0.25, linewidth=0.8)
ax.set_axisbelow(True)
ax.tick_params(axis="x", length=0)

# data units per pixel, once the layout is final, for a 4px rounding
fig.patch.set_alpha(0.0)
plt.tight_layout()
fig.canvas.draw()
bbox = ax.get_window_extent()
ux = (ax.get_xlim()[1] - ax.get_xlim()[0]) / bbox.width
uy = (ax.get_ylim()[1] - ax.get_ylim()[0]) / bbox.height

for k, (name, _, color) in enumerate(series):
    for d, h in zip(days, shares[name]):
        x = d + (k - 1) * (bar_w + gap) - bar_w / 2
        r = min(radius_px * ux, bar_w / 2, h / 2 * ux / uy)  # x units
        if r > 0:
            # rounded everywhere, then squared at the baseline
            ax.add_patch(
                FancyBboxPatch(
                    (x, 0),
                    bar_w,
                    h,
                    boxstyle=f"round,pad=0,rounding_size={r}",
                    mutation_aspect=uy / ux,
                    color=color,
                    linewidth=0,
                )
            )
            ax.add_patch(
                Rectangle((x, 0), bar_w, min(h, r * uy / ux), color=color, linewidth=0)
            )
    ax.bar(0, 0, color=color, label=name)  # legend entry only

ax.legend(loc="upper left", frameon=False, ncols=3, labelcolor=text_color)

plt.savefig("images/metrics.png", transparent=True)

plt.show()
