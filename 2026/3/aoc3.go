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
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

const (
	PointSizeHint = 1400
)

func solve(in []byte) (int, int) {
	type point struct{ r, c int }

	points := make([]point, 0, PointSizeHint)

	w := bytes.IndexByte(in, '\n')
	if w < 0 {
		return 0, 0
	}

	stride := w + 1

	r := 0
	for o := 0; o < len(in); o = o + stride {
		row := in[o : o+w]

		for c, ch := range row {
			if ch == '#' {
				points = append(points, point{r, c})
			}
		}

		r++
	}

	cell := func(p point) byte {
		return in[p.r*stride+p.c]
	}

	nalign, nsquare := 0, 0    // part 1: aligned squares, part 2: total squares
	for i, a := range points { // first corner of the square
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

			if d.r < 0 || c.c >= w {
				continue
			}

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

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
