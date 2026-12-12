import matplotlib.pyplot as plt

# Data
days = ["8", "2", "1", "6", "11", "4", "7", "5", "3", "9", "12", "10", "total"]
times = [0.2, 0.3, 2.3, 20.2, 22.6, 61.0, 66.8, 92.0, 162.8, 413.6, 574.3, 1329.0, 2745.1]

# Colors and text color
bar_color = "#808080"  # medium gray bars
text_color = "#808080"  # medium gray text

# Create figure
fig, ax = plt.subplots(figsize=(10, 6))

# Horizontal bar chart
bars = ax.barh(days, times, color=bar_color)

# Add labels on bars
for bar in bars:
    width = bar.get_width()
    ax.text(
        width + 10,
        bar.get_y() + bar.get_height() / 2,
        f"{width}",
        va="center",
        ha="left",
        color=text_color,
    )

# Style axes
ax.set_xlabel("Time (μs)", color=text_color)
ax.set_ylabel("Day", color=text_color)
ax.tick_params(colors=text_color)  # axis tick labels
ax.spines["top"].set_visible(False)
ax.spines["right"].set_visible(False)
ax.spines["left"].set_color(text_color)
ax.spines["bottom"].set_color(text_color)

# Transparent background
fig.patch.set_alpha(0.0)
ax.patch.set_alpha(0.0)

# Invert y-axis for descending order like a typical bar chart
ax.invert_yaxis()

plt.tight_layout()
plt.savefig("images/barchart.png", transparent=True)
plt.show()
