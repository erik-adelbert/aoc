// aoc3.go --
// advent of code 2026 day 3
//
// https://adventofcode.com/2026/day/3
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-3: initial commit

package main

import (
	"bytes"
	"io"
	"math/bits"
	"os"
	"runtime"
	"strconv"
	"sync"
	"sync/atomic"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(in []byte) (int, int) {
	const pointsz = 1400

	type point struct{ r, c int }

	w := bytes.IndexByte(in, '\n')
	if w <= 0 {
		return 0, 0
	}

	stride := w + 1
	h := (len(in) + 1) / stride

	// Each line of the grid is stored as a bitset three times, so that for a
	// fixed first corner a and row offset δr, bit δc of each line tells
	// whether one of the three other corners exists:
	//
	//	b = (a.r+δr, a.c+δc)          rows, read from a.c
	//	d = (a.r-δc, a.c+δr)          columns bottom up, read from h-1-a.r
	//	c = (a.r+δr-δc, a.c+δr+δc)    anti-diagonals, read from a.c+δr
	//
	// Out-of-grid corners are bits that are never set.
	wpl := 2*max(w, h)>>6 + 2 // words per line: offsets and δc are below max(w, h)

	lines := make([]uint64, (h+w+h+w-1)*wpl)

	set := func(i, bit int) {
		lines[i*wpl+bit>>6] |= 1 << (bit & 63)
	}

	rows, cols, anti := 0, h, h+w // line offsets

	points := make([]point, 0, pointsz)

	for r := range h {
		for c, ch := range in[r*stride : r*stride+w] {
			if ch == '#' {
				points = append(points, point{r, c})

				set(rows+r, c)
				set(cols+c, h-1-r)
				set(anti+r+c, c)
			}
		}
	}

	squaner := func(start, end int) (int, int) {
		nalign, nsquare := 0, 0 // part 1 and part 2 counts
		for _, a := range points[start:end] {
			// exactly one directed edge per square has δr > 0 and δc >= 0.
			for δr := 1; δr < h-a.r; δr++ {
				// b, c and d stay in the grid: δc <= a.r and a.c+δr+δc < w.
				δcmax := min(a.r, w-1-a.c-δr)
				if δcmax < 0 {
					break
				}

				// line starts, in bits
				B, D, C := (rows+a.r+δr)*wpl<<6, (cols+a.c+δr)*wpl<<6, (anti+a.r+a.c+2*δr)*wpl<<6
				ob, od, oc := B+a.c, D+h-1-a.r, C+a.c+δr

				m := word(lines, ob) & word(lines, od) & word(lines, oc)
				nalign += int(m & 1) // δc == 0

				for o := 64; o <= δcmax; o += 64 {
					nsquare += bits.OnesCount64(m)
					m = word(lines, ob+o) & word(lines, od+o) & word(lines, oc+o)
				}

				nsquare += bits.OnesCount64(m)
			}
		}

		return nalign, nsquare
	}

	type counts struct{ nalign, nsquare int }

	nworker := min(6, runtime.GOMAXPROCS(0))

	res := make([]counts, nworker)

	const chksz = 4

	var nxt atomic.Int64
	chunker := func(id int) {
		var acc counts

		for {
			start := int(nxt.Add(chksz)) - chksz
			if start >= len(points) {
				break
			}

			end := min(start+chksz, len(points))

			nalign, nsquare := squaner(start, end)

			acc.nalign += nalign
			acc.nsquare += nsquare
		}

		res[id] = acc
	}

	var wg sync.WaitGroup

	// map
	for id := range nworker - 1 {
		wg.Go(func() {
			chunker(id)
		})
	}
	chunker(nworker - 1) // run the last chunk in the main goroutine

	wg.Wait()

	// reduce
	nalign, nsquare := 0, 0
	for i := range res {
		x := res[i]

		nalign += x.nalign
		nsquare += x.nsquare
	}

	return nalign, nsquare
}

// word returns the 64 bits of set starting at bit off.
func word(set []uint64, off int) uint64 {
	i, s := off>>6, uint(off&63)
	return set[i]>>s | set[i+1]<<(64-s) // a 64-bit shift yields 0
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
