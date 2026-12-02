// aoc2.go --
// advent of code 2026 day 2
//
// https://adventofcode.com/2026/day/2
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-2: initial commit

package main

import (
	"io"
	"os"
	"strconv"
)

func main() {
	// read input from stdin
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(in []byte) (int, int) {
	d1, d2 := 0, 0

	var hst [255]int // histogram of color visits

	var cur byte = 'r'
	for i := range in[:len(in)-1] {
		nxt := in[i]

		d1 += int(dist[cur][nxt]) // sum of distances for part 1

		cur = nxt
		hst[cur]++
	}

	d2 = 6 * (len(in) - 1) // maximum possible distance for part 2
	for i := 5; i > 0; i-- {
		if hst["rvbgyo"[i]] > 0 {
			d2 -= i // subtract the index of the last visited color
			break
		}
	}

	return d1, d2
}

var dist = [255][255]byte{
	'r': {'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
	'o': {'r': 5, 'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4},
	'y': {'r': 4, 'o': 5, 'y': 6, 'g': 1, 'b': 2, 'v': 3},
	'g': {'r': 3, 'o': 4, 'y': 5, 'g': 6, 'b': 1, 'v': 2},
	'b': {'r': 2, 'o': 3, 'y': 4, 'g': 5, 'b': 6, 'v': 1},
	'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6},
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
