# Summary

This repository contains optimized solutions for Advent of Code 2026, implemented in [Go](https://en.wikipedia.org/wiki/Go_(programming_language)) with a focus on performance and educational value. Each day is solved in a single, dependency-free [Go](https://go.dev) file.

## Quick Navigation

### Daily Visual Index

<table>
  <tr>
    <td><a href="#day-1-dusty-shed-"><img src="./images/trainshed.png" alt="Day 1" width="80"/></a></td>
    <td><a href="#day-2-fulminating-farmland-"><img src="./images/gps.png" alt="Day 1" width="80"/></a></td>
    <td><a href="#day-3-foggy-forest-"><img src="./images/forest.png" alt="Day 1" width="80"/></a></td>
  </tr>
  <tr>
    <td align="center">Day 1</td>
    <td align="center">Day 2</td>
    <td align="center">Day 3</td>
  </tr>
</table>

- [Timings](#timings-) - Performance metrics and hardware specs
- [Installation and Benchmark](#installation-and-benchmark-) - Setup and testing instructions
- [Day 1:](#day-1-dusty-shed-) Dusty Shed
- [Day 2:](#day-2-fulminating-farmland-) Fulminating Farmland
- [Day 3:](#day-3-foggy-forest-) Foggy Forest

## Timings [↑](#summary)

<div align="center">
  <img src="./images/barchart.png" alt="The barchart of the table below" width="100%" />
</div>

| Day                                          | Time (μs) | % of Total  |
| -------------------------------------------- | --------: | ----------: |
| [day 2](#day-2-fulminating-farmland-)        |       0.3 |       0.10% |
| [day 1](#day-1-dusty-shed-)                  |       2.3 |       0.74% |
| [day 3](#day-3-foggy-forest-)                |     310.3 |      99.17% |
| **Total**                                    | **312.9** |  **100.00%**|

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

Today's solution runs in under **280ns**! It uses a bitset, a lookup table and loop unrolling, which gives it the extra boost needed to jump ahead of the runtime pack.

Part 1 is really just an excuse to keep track of colors that Part 2 then uses greedily to maximize the distance.

The algorithm runs in O(n) time and uses O(1) space: one pass over the input, followed by a near closed form compution. The lookup table (64KB) is fixed size.

The result is so neat!

## Day 3: [Foggy Forest](https://adventofcode.com/2026/day/3) [↑](#summary)

<div align="center">
  <img src="./images/forest.png" alt="" width="60%" />
</div>

How about using a quadratic solution to solve a problem about squares? I don't see how to improve the program's runtime complexity today, so instead let's be mechanics!

There's not much to say about the technique: today's program brute-forces each pair of points, and that's it—it's O(K^2), with K being the point count. Hence, I've decided to unleash Go's *parallelism*, stepping slightly outside the usual model. The resulting program runs in 310μs and accounts for over 99% of the overall computing budget.
