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
	"math/bits"
	"os"
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(in []byte) (int, int) {
	var d1, d2 int // part1 and part2 distances

	n := len(in) - 1 // discard trailing newline

	var (
		cur  byte  = 'r'
		seen uint8 = color[cur] // color bitmask, r is always seen
	)

	// part1 sum of distances

	// unroll loop 4 byte chunks
	for i := 0; i+3 < n; i += 4 {
		a, b, c, d := in[i], in[i+1], in[i+2], in[i+3]

		d1 += int(dist[cur][a])
		d1 += int(dist[a][b])
		d1 += int(dist[b][c])
		d1 += int(dist[c][d])

		seen |= color[a] | color[b] | color[c] | color[d] // part2 seen colors
		cur = d
	}

	// process remaining bytes
	for i := n &^ 3; i < n; i++ {
		nxt := in[i]

		d1 += int(dist[cur][nxt])

		seen |= color[nxt]
		cur = nxt
	}

	// part2 maximum possible distance minus seen colors contribution

	d2 = 6 * n                // maximum possible distance for part 2
	d2 -= bits.Len8(seen) - 1 // u/vubik suggestion

	return d1, d2
}

// color bitmasks
// bit assignment matters: it is in reverse order indices
var color = [256]uint8{
	'r': 1 << 0,
	'v': 1 << 1,
	'b': 1 << 2,
	'g': 1 << 3,
	'y': 1 << 4,
	'o': 1 << 5,
}

var dist = [256][256]byte{
	'o': {'r': 5, 'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4},
	'y': {'r': 4, 'o': 5, 'y': 6, 'g': 1, 'b': 2, 'v': 3},
	'g': {'r': 3, 'o': 4, 'y': 5, 'g': 6, 'b': 1, 'v': 2},
	'b': {'r': 2, 'o': 3, 'y': 4, 'g': 5, 'b': 6, 'v': 1},
	'v': {'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6},
	'r': {'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5},
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
