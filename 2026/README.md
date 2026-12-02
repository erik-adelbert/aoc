# Summary

This repository contains optimized solutions for Advent of Code 2026, implemented in [Go](https://en.wikipedia.org/wiki/Go_(programming_language)) with a focus on performance and educational value. Each day is solved in a single, dependency-free [Go](https://go.dev) file.

## Quick Navigation

### Daily Visual Index

<table>
  <tr>
    <td><a href="#day-1-dusty-shed-"><img src="./images/trainshed.png" alt="Day 1" width="80"/></a></td>
    <td><a href="#day-2-fulminating-farmland-"><img src="./images/gps.png" alt="Day 1" width="80"/></a></td>
  </tr>
  <tr>
    <td align="center">Day 1</td>
     <td align="center">Day 2</td>
  </tr>
</table>

- [Timings](#timings-) - Performance metrics and hardware specs
- [Installation and Benchmark](#installation-and-benchmark-) - Setup and testing instructions
- [Day 1:](#day-1-dusty-shed-) Dusty Shed
- [Day 2:](#day-2-fulminating-farmland-) Fulminating Farmland

## Timings [↑](#summary)

<div align="center">
  <img src="./images/barchart.png" alt="The barchart of the table below" width="100%" />
</div>

| Day                                          | Time (μs) | % of Total  |
| -------------------------------------------- | --------: | ----------: |
| [day 2](#day-2-fulminating-farmland-)        |       0.8 |      25.81% |
| [day 1](#day-1-dusty-shed-)                  |       2.3 |      74.19% |
| **Total**                                    |   **3.1** |  **100.00%**|

Go benchmark for input parsing and part1&2 in μs - mbair M4/24GB - darwin 24.6.0 - go1.27.0 darwin/arm64 - 2026-12

## Installation and benchmark [↑](#summary)

0. optionally install [gocyclo](https://github.com/fzipp/gocyclo)
1. `git clone` this repository somewhere in your `$GOPATH`
2. `export` envar `$SESSION` with your AoC `session` value (get it from the cookie stored in your browser)
3. `$ cd 2026`
4. `$ make`
5. `$ make run`
6. explore the other `Makefile` goals

## Day 1: [Dusty Shed](https://adventofcode.com/2026/day/1) [↑](#summary)

<div align="center">
  <img src="./images/trainshed.png" alt="" width="60%" />
</div>

Hi everyone! Happy coding!

The first 2026 challenges are classic "keep it fast, keep it simple" problems: I went with a fully linear O(n) solution across all dimensions.

That said, today's code exploits the input format to squeeze out an extra μs or two.

This year, I'll be using Go benchmarks to measure average runtimes. With an average overall runtime of 2.3μs, today's solution seems to be the fastest published.

## Day 2: [Fulminating Farmland](https://adventofcode.com/2026/day/2) [↑](#summary)

<div align="center">
  <img src="./images/gps.png" alt="" width="60%" />
</div>

Today's solution runs in under **780ns**! It uses a lookup table, which gives it the extra boost needed to jump ahead of the runtime pack.

Part 1 is really just an excuse to build a histogram that Part 2 then uses greedily to maximize the distance.

The algorithm runs in O(n) time and uses O(1) space: one pass over the input, followed by at most 6 × 5 greedy checks. The histogram and lookup table (64KB) are fixed sizes.

Every year in AoC, I seem to find a recurring data structure. Last year, it was intervals. Let's hope this year brings us even more histograms!
