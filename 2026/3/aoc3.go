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

	r := 0 // row index
	for o := 0; o < len(in); o = o + stride {
		row := in[o : o+w]

		for c, ch := range row { // column index and character
			if ch == '#' {
				points = append(points, point{r, c})
			}
		}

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

			for _, b := range points[i+1:] { // second corner of the square
				δr := b.r - a.r

				if δr > δmax {
					break
				}

				δc := b.c - a.c

				// exactly one directed edge per square has δr > 0 and δc >= 0.
				if δr == 0 || δc < 0 {
					continue
				}

				c := point{r: b.r - δc, c: b.c + δr} // third corner of the square
				d := point{r: a.r - δc, c: a.c + δr} // fourth corner of the square

				// check if the third and fourth corners are within bounds
				if d.r < 0 || c.c >= w {
					continue
				}

				// check for squares
				if cell(c) == '#' && cell(d) == '#' {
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
