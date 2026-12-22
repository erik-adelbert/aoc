<a id="summary"></a>

# Summary

This repository contains optimized solutions for [Advent of Code 2026](https://adventofcode.com/2026), implemented in [Go](https://en.wikipedia.org/wiki/Go_(programming_language)) with a focus on performance and educational value. Each day's solution is implemented in a single [Go](https://go.dev) source file, without external dependencies. All timings are measured on an Apple MacBook Air M4 (24GB), using Go 1.27.0 on Darwin/arm64. They cover input parsing and all puzzle parts.

<table align="center">
  <tr>
    <td align="center"><i>
      Go, sharp and focused,<br>
      Zero bloat, pure attitude,<br>
      Runtime in a blink.
    </i></td>
  </tr>
</table>

## Quick Navigation

<p>
  <a href="#timings-"><img src="./images/stopwatch.svg" alt="Timings" width="48"/></a>
  <a href="#-dusty-shed-"><img src="./images/day-1.svg" alt="December 1" width="48"/></a>
  <a href="#-fulminating-farmland-"><img src="./images/day-2.svg" alt="December 2" width="48"/></a>
  <a href="#-foggy-forest-"><img src="./images/day-3.svg" alt="December 3" width="48"/></a>
  <a href="#-perilous-pier-"><img src="./images/day-4.svg" alt="December 4" width="48"/></a>
  <a href="#how-is-it-going-"><img src="./images/coffee.svg" alt="How is it going?" width="48"/></a>
  <a href="#-rhythmic-factory-"><img src="./images/day-5.svg" alt="December 5" width="48"/></a>
  <a href="#-obscured-airfield-"><img src="./images/day-6.svg" alt="December 6" width="48"/></a>
  <a href="#on-the-6th-day"><img src="./images/hourglass.svg" alt="On the 6th day" width="48"/></a>
  <a href="#-lava-flows-"><img src="./images/day-7.svg" alt="December 7" width="48"/></a>
  <a href="#-word-pass-"><img src="./images/day-8.svg" alt="December 8" width="48"/></a>
  <a href="#-peaceful-parlor-"><img src="./images/day-9.svg" alt="December 9" width="48"/></a>
  <a href="#-icy-expanse-"><img src="./images/day-10.svg" alt="December 10" width="48"/></a>
  <a href="#-sprawling-warehouse-"><img src="./images/day-11.svg" alt="December 11" width="48"/></a>
  <a href="#-unfathomable-workshop-"><img src="./images/day-12.svg" alt="December 12" width="48"/></a>
  <a href="#how-was-it-"><img src="./images/station.svg" alt="How was it?" width="48"/></a>
  <a href="#more-metrics-"><img src="./images/bars.svg" alt="More Metrics" width="48"/></a>
</p>

- [Timings](#timings-)
- [Installation and Benchmark](#installation-and-benchmark-)
- [Day 1:](#-dusty-shed-) Dusty Shed
- [Day 2:](#-fulminating-farmland-) Fulminating Farmland
- [Day 3:](#-foggy-forest-) Foggy Forest
- [Day 4:](#-perilous-pier-) Perilous Pier
- [How is it going?](#how-is-it-going-)
- [Day 5:](#-rhythmic-factory-) Rhythmic Factory
- [Day 6:](#-obscured-airfield-) Obscured Airfield
- [On the 6th day](#on-the-6th-day)
- [Day 7:](#-lava-flows-) Lava Flows
- [Day 8:](#-word-pass-) Word Pass
- [Day 9:](#-peaceful-parlor-) Peaceful Parlor
- [Day 10:](#-icy-expanse-) Icy Expanse
- [Day 11:](#-sprawling-warehouse-) Sprawling Warehouse
- [Day 12:](#-unfathomable-workshop-) Unfathomable Workshop
- [How was it?](#how-was-it-)
- [More Metrics](#more-metrics-)

<a id="timings-"></a>

## <img src="./images/stopwatch.svg" alt="Stopwatch" width="32" /> Timings [↑](#summary)

<div align="center">
  <img src="./images/barchart.png" alt="The barchart of the table below" width="100%" />
</div>

| Day                                          |  Time (μs) | % of Total  |
| -------------------------------------------- | ---------: | ----------: |
| [day 8](#-word-pass-)                        |        0.2 |       0.01% |
| [day 2](#-fulminating-farmland-)             |        0.3 |       0.02% |
| [day 1](#-dusty-shed-)                       |        2.3 |       0.13% |
| [day 6](#-obscured-airfield-)                |       20.2 |       1.12% |
| [day 11](#-sprawling-warehouse-)             |       22.6 |       1.25% |
| [day 4](#-perilous-pier-)                    |       49.3 |       2.73% |
| [day 7](#-lava-flows-)                       |       64.9 |       3.60% |
| [day 3](#-foggy-forest-)                     |       82.8 |       4.59% |
| [day 5](#-rhythmic-factory-)                 |       92.0 |       5.10% |
| [day 12](#-unfathomable-workshop-)           |      251.8 |      13.96% |
| [day 9](#-peaceful-parlor-)                  |      357.3 |      19.81% |
| [day 10](#-icy-expanse-)                     |      860.0 |      47.68% |
| **Total**                                    | **1803.7** | **100.00%** |

Go benchmark for input parsing and solutions in μs - mbair M4/24GB - darwin 24.6.0 - go1.27.0 darwin/arm64 - 2026-12

<a id="installation-and-benchmark-"></a>

## Installation and benchmark [↑](#summary)

0. optionally install [gocyclo](https://github.com/fzipp/gocyclo)
1. `git clone` this repository
2. `export` envar `$SESSION` with your AoC `session` value (get it from the cookie stored in your browser)
3. `$ cd 2026`
4. `$ make`
5. `$ make run`
6. `$ make bench` to run Go benchmarks for all days (or run it in a day directory)
7. `$ make test` to run Go tests for all days (or run it in a day directory)
8. `$ make loc` to count Go source lines, excluding tests
9. `$ make cyclo` to measure Go source complexity, excluding tests
10. explore the other `Makefile` goals

<a id="-dusty-shed-"></a>

## [<img src="./images/day-1.svg" alt="December 1" width="32" /> Dusty Shed](https://adventofcode.com/2026/day/1) [↑](#summary)

Hi everyone!

The first 2026 challenges are classic "keep it fast, keep it simple" problems: I went with a fully linear O(n) solution across all dimensions.

That said, today's code exploits the input format to squeeze out an extra μs or two.

This year, I'll be using Go benchmarks to measure average runtimes. At an average runtime of 2.3 μs, today's solution is already remarkably fast.

Happy coding!

<div align="center">
  <a href="https://en.wikipedia.org/wiki/Karskaya_railway_station"><img src="./images/karskaya.jpeg" alt="northernmost train station" width="60%" /></a>
</div>

[View the code](./1/aoc1.go)

<a id="-fulminating-farmland-"></a>

## [<img src="./images/day-2.svg" alt="December 2" width="32" /> Fulminating Farmland](https://adventofcode.com/2026/day/2) [↑](#summary)

Today's solution runs in under **280ns**! It uses a bitset, a lookup table and loop unrolling, which gives it the extra boost needed to jump ahead of the runtime pack.

Part 1 is really just an excuse to keep track of colors that Part 2 then uses greedily to maximize the distance.

The algorithm runs in O(n) time and uses O(1) space: one pass over the input, followed by a near closed form computation. The lookup table (64KB) is fixed size and only a small portion is accessed for valid input.

The result is so neat!

```C
func solve(in []byte) (int, int) {
    var d1 int

    n := len(in) - 1 // discard trailing newline

    cur := byte('r')
    seen := color[cur] // r is always seen

    for _, nxt := range in[:n] {
        d1 += int(dist[cur][nxt])

        seen |= color[nxt]

        cur = nxt
    }

    d2 := 6*n - (bits.Len8(seen) - 1) // u/vubik suggestion

    return d1, d2
}
```

[View the code](./2/aoc2.go)

<a id="-foggy-forest-"></a>

## [<img src="./images/day-3.svg" alt="December 3" width="32" /> Foggy Forest](https://adventofcode.com/2026/day/3) [↑](#summary)

How about using a quadratic solution to solve a problem about squares? I don't see how to improve the program's runtime complexity today, so instead let's be mechanics!

The program checks candidate pairs of points in parallel. A reverse lookup table narrows each row to points whose other square corners fit in the grid. The work partitioning, atomic chunk allocation, local accumulation, and final reduction are worth having a look.

With row-index pruning, a local benchmark measured 162–165 μs.

**EDIT** The grid is now stored 3 times as bitsets (rows, columns bottom-up, anti-diagonals) in one flat []uint64. squaner ANDs the three bitsets and counts the set bits, covering 64 values of δc per step. Part 1 is bit 0. word() is now split with line being inlined. The memory is divided by 3 and the new timing is 82.8 μs.

[View the code](./3/aoc3.go)

<a id="-perilous-pier-"></a>

## [<img src="./images/day-4.svg" alt="December 4" width="32" /> Perilous Pier](https://adventofcode.com/2026/day/4) [↑](#summary)

We are tasked with finding the shortest period with wildcards for various patterns. As of yesterday, I brute-forced the search: for each candidate period k, the program checks whether characters at positions with the same remainder modulo k are compatible.

I believe the worst case to be O(n²): aaaaaaab. Every candidate period below the full length fails. For many candidates, it scans much of the word before bailing out. The best case, obviously, is O(n): a?a? will succeed after one scan.

Anyway, I'll call it a day for now — ~~118~~ ~~75.2~~ ~~61~~ 49 μs is perfectly fine.

**EDIT:** Both parts now reuse one color-mask buffer with line-end offsets.
Each color is one bit, and a wildcard allows all six colors. The period search
intersects eight byte lanes at a time; a zero byte rejects the candidate period.
Both parts run sequentially. This technique has been published by [`u/p88h`](https://www.reddit.com/r/adventofcode/s/Lyf5seaMNf)

<div align="center">
  <img src="./images/aoc4.png" alt="" width="40%" />
</div>

[View the code](./4/aoc4.go)

<a id="how-is-it-going-"></a>

## <img src="./images/coffee.svg" alt="Coffee break" width="32" /> How is it going? [↑](#summary)

Every year, as we work through the challenges, we discover a common technical thread running throughout the journey: a recurring data structure, a programming technique, or some clever trick that can make your day.

This year, not only are characters the stars of the show, but there's also a [fifth glyph](https://fr.wikipedia.org/wiki/La_Disparition) with a spirit of its own: sometimes letters are missing, sometimes they're not; sometimes we count them, sometimes we don't. Just have a look at today's solution and tell me: where are they?

I find this year's theme truly poetic. Kudos to u/topaz2078 — it's an absolute ton of fun!

**EDIT:** The [day 8 solution](#-word-pass-) even has us contemplate hundreds of trillions of characters — without ever materializing them in the machine! And [why not crossing](https://www.reddit.com/r/adventofcode/s/Jf75Fq2Uiu) a workshop containing 104 sextillion ([19¹⁸](https://en.wikipedia.org/wiki/Go_equipment#Board)) cells on [day 12](#-unfathomable-workshop-) ?

<details>
<summary>Spoiler</summary>

There's an invisible Easter egg in Day 6: You have to print it, otherwise it'll remain buried in the computation. Just spot it near the surface on the way back.

On day 7 we use the Gaussian elimination technique, and on day 8 the triangular number formula — which, although it doesn't bear the name, is also connected to Karl Gauss.

</details>

<div align="center">
  <a href="https://fr.wikipedia.org/wiki/Train_fantôme"><img src="./images/ghost.jpeg" alt="Ghost train attraction" width="60%" /></a>
  <br>
  <sup><a href="https://commons.wikimedia.org/wiki/File:WienGeisterbahnRoterAdler.jpg">Extrawurst assumed.</a>, <a href="http://creativecommons.org/licenses/by-sa/3.0/">CC BY-SA 3.0</a>, via Wikimedia Commons</sup>
</div>

<a id="-rhythmic-factory-"></a>

## [<img src="./images/day-5.svg" alt="December 5" width="32" /> Rhythmic Factory](https://adventofcode.com/2026/day/5) [↑](#summary)

This solution is also brute-fortish. The microwave is a small state graph: each displayed value is a state, and each button is a transition. The transitions are precomputed, then a single BFS finds each reachable value at its minimum press count, summing values discovered within three presses for part1 and all values for part2.

Precomputation and search take O(VB) time and O(VB) space, where B is the number of buttons and V is 10,000 the displayable values.

[View the code](./5/aoc5.go)

<a id="-obscured-airfield-"></a>

## [<img src="./images/day-6.svg" alt="December 6" width="32" /> Obscured Airfield](https://adventofcode.com/2026/day/6) [↑](#summary)

I’m in awe. Today's challenge is fantastic! The solution is akin to a jigsaw puzzle-solving strategy. First it finds a corner (two neighbors), follows the boundary to an adjacent corner, then fills the grid row by row. The center is the middle cell; the three anchors orient and translate the grid coordinates.

It solves in O(L + M) time and O(M) space, where L is the input length and M the largest node ID. Grid reconstruction is linear in the number of lights.

**EDIT:** Some [visualizations](https://www.reddit.com/r/adventofcode/s/Kx3sxJoMun) are insanely good.

I have been asked about the vector math in the solution: it uses [Cramer's rule](https://en.wikipedia.org/wiki/Cramer%27s_rule). For `A x = b`, the coefficient matrix `A` has columns `u` and `v`, and `b` is `w`. Each coefficient is `xᵢ = det(Aᵢ) / det(A)`, where `Aᵢ` replaces column `i` of `A` with `b`. In the code, `Δ = det(A)`, `a = det(A₁)` and `b = det(A₂)`; the coefficients are `a/Δ` and `b/Δ`.

[View the code](./6/aoc6.go)

<a id="on-the-6th-day"></a>

## <img src="./images/hourglass.svg" alt="Hourglass" width="32" /> On the 6th day [↑](#summary)

Surely, this year my collection is more about achieving the smallest runtime than anything else. I believe studying these solutions will benefit the most for fairly experienced coders.

But all is not lost: `u/maneatingape` is putting together [beautiful Rust solutions](https://github.com/maneatingape/advent-of-code-rust) that I find more accessible than mine this year.

Anyway, with a total runtime of 338.6 μs across 895 LoC, things are looking good. However, the trade-offs are reflected in the cyclomatic complexity scores: an average of 5 is really ok but the main solutions fall in the 10–26 range.

```bash
❯ make loc
      97 ./4/aoc4.go
      99 ./2/aoc2.go
     137 ./1/aoc1.go
     160 ./3/aoc3.go
     179 ./6/aoc6.go
     223 ./5/aoc5.go
     895 total

❯ make cyclo
26 main solve 6/aoc6.go:33:1
25 main solve 5/aoc5.go:27:1
16 main solve 3/aoc3.go:30:1
16 main solve 1/aoc1.go:30:1
10 main period 4/aoc4.go:57:1
Average: 4.96
```

<div align="center">
  <a href="https://en.wikipedia.org/wiki/Orient_Express"><img src="./images/orientexpress.jpeg" alt="Orient Express" width="60%" /></a>
  <br>
  <sup><a href="https://commons.wikimedia.org/wiki/File:Orient_Express_Buchs.jpg">Murdockcrc</a>, <a href="https://creativecommons.org/licenses/by-sa/4.0">CC BY-SA 4.0</a>, via Wikimedia Commons</sup>
</div>

<a id="-lava-flows-"></a>

## [<img src="./images/day-7.svg" alt="December 7" width="32" /> Lava Flows](https://adventofcode.com/2026/day/7) [↑](#summary)

As many coders have noticed, the problem describes a system of linear equations that we are tasked with [solving for two variables](https://youtu.be/4_J2EsfVAv0). Although intermediate coordinates can be fractional, I bet (and won) that a lightweight float64 implementation would do the job just as well as say a big.Rat one.

This is the first time this year I've used a map. Since strings are slow and memory-heavy as keys, I've interned them and use uint32 hashes instead. Efficiency also comes from the equation representation, which embeds a sorted collection of terms.

With P the point count, R the constraint count, K the known point and L the input length. LLMs told me that parsing is O(L + P log P), gauss O((K + R)P³) in time and O(L + (K + R)P). I must admit it sounds silly and I believe it's not really useful because of implementation-specific bounds.

There may still be room for improvement in the parsing, but I'm happy with the 134 μs for now.
With today's solution I've passed the 1K LoC (1192) milestone.

**EDIT:** The code preallocates storage for the equations it runs in under 123 μs now. I have interned the point id to limit the map access new timing is 89.5 μs. I had a useless call in the core loop, now it clocks in at 72.3μs. The code exceeds my expectations, when composing a program that turns out like this one, I kinda have the privilege of seing it first.

Byte-based parsing brings it to 66.8 μs.

[View the code](./7/aoc7.go)

<a id="-word-pass-"></a>

## [<img src="./images/day-8.svg" alt="December 8" width="32" /> Word Pass](https://adventofcode.com/2026/day/8) [↑](#summary)

What happened today in the [solution thread](https://www.reddit.com/r/adventofcode/comments/1yfoqla/2026_day_8_solutions/) is a shame. The only thing I know for sure is that every solution I see out there that has a `charAt()` function and a so-called fast integer `isqrt64()` is parroted: Claude obviously knew about today's problem. Well, I didn't already but I was figuring it out. Eventually, I would have found and built the solution but the thread has spoiled my game. I am disappointed.

**EDIT:** The optimized solution now runs in about **0.2 μs** (Claude's one runs in under 0.8 μs).
TL;DR the point is to first extend the seed to 64B and then to map both ends of the requested range through one reversal (fallback on block crossing). I believe this day to be mirrorring [day 3](#-foggy-forest-) because it's unusual to encouter a strict O(n²) and then an opposite –and even rarer– O(n log log n) problem.

[View the code](./8/aoc8.go)

<a id="-peaceful-parlor-"></a>

## [<img src="./images/day-9.svg" alt="December 9" width="32" /> Peaceful Parlor](https://adventofcode.com/2026/day/9) [↑](#summary)

Today's puzzle is a pipe loop. For me, solving it was worth solving any 3 or 4 of the previous days' puzzles: It's a small project in itself. Solvers are not my forte: they're incredible pieces of sofware with many moving parts. My solution is inspired by [`u/paul_sb76`](https://www.reddit.com/r/adventofcode/s/2NRzPooPyp) comment.

It builds a representation of the board with a one-cell wall border and solves it in two phases:

- Local Deduction – Each unknown tile starts with six possible pipe shapes. Fixed tiles and board edges eliminate incompatible shapes. Newly fixed tiles propagate their constraints. The resulting board gives Part 1.
- Trace Pairs – Each connected path of fixed tiles is represented by its two endpoints. If connecting two undecided tiles would join the endpoints of the same path prematurely, that connection is eliminated. Newly fixed tiles extend or join paths. This continues until the loop closes.

The full solve takes about 414 μs on my input.

**EDIT:** At first I tried a solution akin to [`u/p88h`](https://www.reddit.com/r/adventofcode/s/NRmxnSqtkQ)'s one. It was able to achieve 500 μs while becoming really heavy. I wasn't satisfied and tried something simpler and I can see others went the [same way](https://www.reddit.com/r/adventofcode/s/wk8j9aFYxQ).

Score loops over rows and columns now and part 2 no longer scores the whole grid again 377 μs.
seen and id are compact now, there's more preallocations and part2 queue is double-buffered now and doesnt reallocate anymore **357.3 μs**.

<div align="center">
  <img src="./images/pipe.png" alt="" width="40%" />
</div>

[View the code](./9/aoc9.go)

<a id="-icy-expanse-"></a>

## [<img src="./images/day-10.svg" alt="December 10" width="32" /> Icy Expanse](https://adventofcode.com/2026/day/10) [↑](#summary)

Today, I am a little bit disappointed. Neither I nor the sub can see any other way than BFS (part 1) and A* (part 2). I have given a lot to this solution, and a runtime of 0.86 ms is now under my secret goal of running all my programs in under a millisecond this year. Here's what I have:

| Maze |    Size | Robots |   Part 2 |
|------|--------:|-------:|---------:|
|    1 |  33 × 9 |      4 |    95 μs |
|    2 |  73 × 7 |     12 |   480 μs |
|    3 |  41 × 9 |      5 |   189 μs |
|    4 | 49 × 17 |      3 |   299 μs |
|    5 | 97 × 49 |      2 |   954 μs |

And the tip of the iceberg: the list of enhancements (x10) over a "regular" A*:

- Stronger heuristic: pairwise distances or compact cached route–supersequences estimate the remaining shared commands.
- Faster state handling: the two-robot search uses compact flat arrays and priority buckets instead of a hash map and heap.
- Precomputed transitions: robot moves and reverse moves for pairwise distances are looked up rather than recalculated.
- Queue reuse: pairwise breadth-first searches share a scratch queue.
- Parallel execution.

**EDIT**
**GCOFF=1**

- Uses a compact map key instead of string, maze 1-4: 936 μs 5: 1035 μs
- Uses a state table instead of a map,      maze 1-4: 679 μs 5: 1035 μs
- Uses a compact search for 2 robots,       maze 1-4: 679 μs 5:  860 μs

<details>
<summary>Visualize the search</summary>

[Visualize the search](https://github.com/user-attachments/assets/4e3b3c01-cb75-4c07-8724-b4e16394e9bd)

</details>

<br>
<div align="center">
  <img src="./images/mouse.png" alt="Green Giant micromouse robot" width="40%" />
  <br>
  <sup><a href="https://commons.wikimedia.org/wiki/File:Micromouse_Green_Giant_V1.3.jpg">Green Giant V1.3</a> by <a href="http://greenye.net/">Luzhou Ye</a> · <a href="https://creativecommons.org/licenses/by-sa/3.0/">CC BY-SA 3.0</a></sup>
  <br>
  <a href="https://youtu.be/ZMQbHMgK2rw">Discover Micromouse racing</a>
</div>
<br>

[View the code](./10/aoc10.go)

<a id="-sprawling-warehouse-"></a>

## [<img src="./images/day-11.svg" alt="December 11" width="32" /> Sprawling Warehouse](https://adventofcode.com/2026/day/11) [↑](#summary)

The best way to illustrate the idea solving part2 is to run it by hand with the first command of today's sample:

- First of all, each operation either leaves an `x` unchanged or transforms it into `x + c` or `c - x`. In either case, the bound changes at most by `|c|`. Across all operations, that bound can therefore decrease by at most `Σ|c|`.
To finish at 2026, a starting value must satisfy: `|start| ≤ 2026 + Σ|c|`.

- The sum of the sample's absolute constants (see below) is 22821, so the initial bound is 2026 + 22821 = 24847 and we can reach values from `[-24847..24847] x1` (exactly one time) before any command has run.

- `f: +48 if < 460` the first command, breaks the interval in 3:
    - numbers from `[-24847..459] x1` will be incremented -> `[-24799..507] x1`
    - numbers from `[460..24847] x1` will be left alone -> `[460..24847] x1`
    - in `[460..507] x2`, the overlap, every number `n` can be reached from `n-48` or already there ex. `f(460) == 460 && f(412) == 460`
    - hence the 3-way split: `[-24799..459] x1` (run), `[460..507] x2` (run+skip), `[508..24847] x1` (skip)

- We then apply each operation in the input to the current set of spans and then find the count for our target value. The code stores changes in counts at interval boundaries rather than the intervals themselves; summing the changes up to the target gives its count.



I believe [`u/p88h`](https://www.reddit.com/r/adventofcode/s/QzxCpue4ZT) are the first to have published this solution. And I can see `u/maneatingape` beat me to the speedup.

[View the code](./11/aoc11.go)

<a id="-unfathomable-workshop-"></a>

## [<img src="./images/day-12.svg" alt="December 12" width="32" /> Unfathomable Workshop](https://adventofcode.com/2026/day/12) [↑](#summary)

The solution summarizes each recursive room by the shortest distances between its four central doors. It searches a graph with one node per tile, finding unique routes once and reusing them at each level. The solver relies on the input properties that each room has at most one connected group of multiple doors, connectivity remains stable across levels, these room graphs are acyclic, their indices fit in 16 bits, and discarded boundary doors cannot connect to another boundary door. The `solve` benchmark runs in about 330 μs.

Let's declare mission complete!

**EDIT:**
I specialized the code for the real input, so it no longer supports the sample.
I also batched the computation according to the available threads 275 μs.
The hot loop in findRoute is now lighter 252 μs.

[View the code](./12/aoc12.go)

<a id="how-was-it-"></a>

## <img src="./images/station.svg" alt="Train" width="32" /> How was it? [↑](#summary)

This edition is over! It was fantastic.

I found the last few days of this year's edition pretty rough, and I was disappointed with Day 10 because even now I can see it doesn't belong. ~~Anyway, even without Day 10, I still wouldn't be able to run all my programs in about 1 ms (that was my secret goal after the 9 first days)~~. **EDIT** All days except 10 run in **966.8 μs** now! Day 10 runs in
**860 μs** with GC disabled.

I also had plenty of highs: I wrote many great pieces this year, and my favorite is Day 7. My Day 10 solution is a solid program with plenty of efficient enhancements. It's pretty rare to build a program that does something meaningful in about 250 ns, and Day 2 is proof I had fun that day.

My point stands: For predictable, compute-bound, allocation-light workloads at modest scale, tuned Go is within noise of tuned Rust/C: if one wants deterministic raw computing power, one should not allocate in the hot path.

Finally, regarding LLMs: I've been using agents to help with performance metacoding tasks this year. What's different is that I dig deeper into the specifics of our inputs when profiling and testing my solutions without wearing myself out. Here is what I found **in the context of AoC**:

I don't write the unit tests myself (I never did for AoC)—I only read them when they break to narrow my understanding of what I'm actually doing wrong or differently. I've found that unit tests are the perfect spot for LLMs to store useful progress as code in between sessions. Doing so also keeps the generative craziness outside of the solution code: I don't care if the test file is 10k LoC or named in Klingon.

Although they sometimes sneak in suggestions of their own, LLMs do not code the solution unsupervised—I do, and yes, mostly hand-typed. I'm also using smart autocompletion, which lets me confidently go for more (lookup) depth in the source code.

During optimization/tuning of the solution, I store context-free profiling/testing/data analysis tasks backed by ad-hoc tooling and/or generated one-shot scripts as the session goes, and ask for pre-digested reports. This is where LLMs shine: it's easy for them, and it really takes the load off me and enhances what I can do in a single session.

I don't have to prompt a lot, and I don't need to crunch a lot of tokens. Usually, copy-pasting a failed test error message is correctly interpreted in the context of the session and produce in return a useful artifact based on the current set of scripts—whether it's a browser with an interactive sampled profile, a table summarizing benchmark times, or even a disassembled section of source.

The one thing really different from work (except that I write most of the actual code) is that I don't debug much or at all; I mean, inputs are designed to be straightforwardly solvable. Getting a reference implementation right the first time is not so difficult anymore (smart completion again) and usually faster than prompting. I really like the results because the process feels fast and robust.

Many thanks to the AoC team!
Happy coding!

<br>
<div align="center">
  <a href="#summary"><img src="./images/calendar.png" alt="Calendar" width="60%" /></a>
</div>

<a id="more-metrics-"></a>

## <img src="./images/bars.svg" alt="Metrics" width="32" /> More Metrics [↑](#summary)

<div align="center">
  <img src="./images/metrics.png" alt="Grouped bar chart of each day's share of the 2026 totals for input size, timing and lines of code, days 1 to 12" width="100%" />
</div>

Each bar is the day's share of its own 12-day total, so input size, timing and LOC compare on one scale. Values are in the tables below and in [Timings](#timings-).

### Inputs

| Day | Lines | Chars | Type    |
|:----|------:|------:|---------|
| 1   |    3K |   10K | numbers |
| 2   |     1 |    1K | string  |
| 3   |   150 |   25K | grid    |
| 4   |    5K |   25K | strings |
| 5   |     1 |    50 | tokens  |
| 6   |    2K |   25K | graph   |
| 7   |    1K |   25K | tokens  |
| 8   |     3 |    60 | hybrid  |
| 9   |   150 |   20K | grid    |
| 10  |   100 |    7K | grids   |
| 11  |   200 |    6K | tokens  |
| 12  |    2K |   30K | hybrid  |

Rounded-up upper bounds (K = 1,000).

### LOC

Go source lines, excluding comments, blank lines, and tests.

| Day       | Go Lines |
|:----------|---------:|
| 2         |       62 |
| 4         |       70 |
| 1         |       93 |
| 8         |      105 |
| 3         |      107 |
| 6         |      123 |
| 11        |      129 |
| 5         |      167 |
| 7         |      236 |
| 12        |      241 |
| 9         |      284 |
| 10        |      445 |
| **Total** | **2062** |

```text
❯ cloc 1 2 3 4 5 6 7 8 9 10 11 12 --not-match-f='_test\.go$'
-------------------------------------------------------------------------------
Language                     files          blank        comment           code
-------------------------------------------------------------------------------
Text                            19            148              0          10420
Go                              12            641            226           2062
make                             1              0              0              1
-------------------------------------------------------------------------------
SUM:                            32            789            226          12483
-------------------------------------------------------------------------------
```

### Real-input coverage

Go statements executed by one run of each solution on its own input, excluding tests.

| Day       | Statements | Run | Coverage |
|:----------|-----------:|----:|---------:|
| 1         |         54 |  40 |    74.1% |
| 2         |         28 |  28 |   100.0% |
| 3         |         73 |  73 |   100.0% |
| 4         |         42 |  42 |   100.0% |
| 5         |         97 |  97 |   100.0% |
| 6         |         81 |  81 |   100.0% |
| 7         |        142 | 142 |   100.0% |
| 8         |         69 |  69 |   100.0% |
| 9         |        184 | 184 |   100.0% |
| 10        |        268 | 268 |   100.0% |
| 11        |         77 |  77 |   100.0% |
| 12        |        141 | 141 |   100.0% |
| **Total** | **1256** | **1242** | **98.9%** |

Day 1 has four parsing paths, one per input size, and my input only takes the 16-byte one.

```text
❯ bash scripts/coverage.sh
```

### Cyclomatic complexity over 10

Solutions only, excluding tests.

```text
34 main (*puzzle).solve 9/aoc9.go:182:1
30 main findRoutes 12/aoc12.go:208:1
26 main solve 6/aoc6.go:33:1
25 main solve 5/aoc5.go:27:1
18 main all 10/aoc10.go:490:1
16 main solve 1/aoc1.go:30:1
15 main count 11/aoc11.go:87:1
14 main (*puzzle).propagate 9/aoc9.go:126:1
13 main dist 10/aoc10.go:287:1
13 main solve 3/aoc3.go:31:1
12 main mundane 12/aoc12.go:132:1
12 main (puzzle).paths 10/aoc10.go:106:1
11 main solve 7/aoc7.go:29:1
Average: 5.2
```

<br>
<div align="center">
  <a href="https://en.wikipedia.org/wiki/Project_V150"><img src="./images/bullet.jpeg" alt="TGV world speed record train" width="60%" /></a>
  <br>
  <sup><a href="https://commons.wikimedia.org/wiki/File:TGV_World_Speed_Record_574_km_per_hour.jpg">Alain Stoll</a>, <a href="https://creativecommons.org/licenses/by-sa/2.0">CC BY-SA 2.0</a>, via Wikimedia Commons</sup>
  <br>
  <a href="https://youtu.be/fNrg11GHIik">Discover the french TGV on Youtube</a>
</div>