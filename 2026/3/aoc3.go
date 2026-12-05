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

	points := make([]point, 0, pointsz)

	w := bytes.IndexByte(in, '\n')
	if w < 0 {
		return 0, 0
	}

	stride := w + 1
	index := make([]int, 0, len(in)+1)

	r := 0 // row index
	for o := 0; o < len(in); o += stride {
		row := in[o : o+w]

		for c, ch := range row { // column index and character
			index = append(index, len(points))
			if ch == '#' {
				points = append(points, point{r, c})
			}
		}

		index = append(index, len(points))
		r++
	}

	squaner := func(start, end int) (int, int) {
		cell := func(p point) byte {
			return in[p.r*stride+p.c]
		}

		nalign, nsquare := 0, 0 // part 1 and part 2 counts
		for i := start; i < end; i++ {
			a := points[i] // first corner of the square
			δmax := w - 1 - a.c

			// exactly one directed edge per square has δr > 0 and δc >= 0.
			for br := a.r + 1; br < r && br-a.r <= δmax; br++ {
				δr := br - a.r
				from := index[br*stride+a.c]
				// bound δc so the other corners stay above and to the right of a.
				to := index[br*stride+min(w-δr, a.c+a.r+1)]

				for _, b := range points[from:to] { // second corner
					δc := b.c - a.c

					c := point{r: b.r - δc, c: b.c + δr} // third corner
					d := point{r: a.r - δc, c: a.c + δr} // fourth corner

					if cell(c) != '#' || cell(d) != '#' {
						continue
					}

					nsquare++
					if δc == 0 {
						nalign++
					}
				}
			}
		}

		return nalign, nsquare
	}

	type counts struct{ nalign, nsquare int }

	nwork := runtime.GOMAXPROCS(0)

	res := make([]counts, nwork)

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
	for id := range nwork - 1 {
		wg.Go(func() {
			chunker(id)
		})
	}
	chunker(nwork - 1) // run the last chunk in the main goroutine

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

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
