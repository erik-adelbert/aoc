# Summary

This repository contains optimized solutions for Advent of Code 2026, implemented in [Go](https://en.wikipedia.org/wiki/Go_(programming_language)) with a focus on performance and educational value. Each day is solved in a single, dependency-free [Go](https://go.dev) file.

## Quick Navigation

### Daily Visual Index

<table>
  <tr>
    <td><a href="#day-1-dusty-shed-"><img src="./images/trainshed.png" alt="Day 1" width="80"/></a></td>
  </tr>
  <tr>
    <td align="center">Day 1</td>
  </tr>
</table>

- [Timings](#timings-) - Performance metrics and hardware specs
- [Installation and Benchmark](#installation-and-benchmark-) - Setup and testing instructions
- [Day 1:](#day-1-dusty-shed-) Dusty Shed

## Timings [↑](#summary)

<div align="center">
  <img src="./images/barchart.png" alt="The barchart of the table below" width="100%" />
</div>

| Day                                | Time (μs) | % of Total  |
| ---------------------------------- | --------: | ----------: |
| [day 1](#day-1-dusty-shed-)        |       2.7 |     100.00% |
| **Total**                          |   **2.7** |  **100.00%**|

fastest of 100 runs for input parsing and part1&2 in μs - mbair M4/24GB - darwin 24.6.0 - go1.27.0 darwin/arm64 - 2026-12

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

Hi everyone!

The first 2026 challenges are classic "keep it fast, keep it simple" problems: I went with a fully linear O(n) solution across all dimensions.

That said, today's code exploits the input format to squeeze out an extra μs or two.

This year, I'll be using Go benchmarks to measure average runtimes. With an average overall runtime of 2.7μs, today's solution is the fastest published — even 2,4x faster than the Rust solutions reporting 1μs (since they don't account for parsing).
