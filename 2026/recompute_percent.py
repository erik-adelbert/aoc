#!/usr/bin/env python3
"""
recompute_percent.py -- update percent column in AoC timings table

Reads a Markdown table from stdin, recalculates the percent column based on the Time column,
and writes the updated table to stdout, preserving original formatting and line endings.
"""

import re
import sys


def parse_table(lines):
    """
    Parse the Markdown table lines and extract (day, time, original_line) tuples.
    Only lines matching the table row format are included.
    """
    table = []
    for line in lines:
        m = re.match(r"\|\s*([^|]+)\|\s*(\d+)\s*\|", line)
        if m:
            day = m.group(1).strip()
            time = int(m.group(2))
            table.append((day, time, line))
    return table


def update_table(table):
    """
    Given a table of (day, time, original_line), compute the percent column for each row
    and return the updated lines with the new percent values, preserving formatting.
    """
    total = sum(row[1] for row in table if not row[0].lower().startswith("total"))
    updated = []
    for day, time, line in table:
        if day.lower().startswith("total"):
            percent = "100.00%"
        else:
            percent = f"{time/total*100:.2f}%"
        updated_line = re.sub(
            r"\|\s*\d+\s*\|\s*[^|]+\|$", f"| {time:8d} | {percent:>10} |", line
        )
        updated.append(updated_line)
    return updated


def main():
    """
    Main entry point: reads lines from stdin, updates the percent column in the table,
    and writes the result to stdout, preserving all non-table lines and formatting.
    """
    lines = sys.stdin.readlines()
    table = parse_table(lines)
    updated = update_table(table)
    for line in lines:
        if any(orig == line for _, _, orig in table):
            idx = next(i for i, (_, _, orig) in enumerate(table) if orig == line)
            # Preserve original line ending
            end = "" if line.endswith("\n") else "\n"
            print(updated[idx], end=end)
        else:
            print(line, end="")


if __name__ == "__main__":
    main()
