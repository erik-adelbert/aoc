// aoc4.go --
// advent of code 2026 day 4
//
// https://adventofcode.com/2026/day/4
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-4: initial commit

package main

import (
	"encoding/binary"
	"io"
	"math"
	"os"
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(in []byte) (int, int) {
	const nline = 4000

	masks := make([]byte, len(in)+8)
	ends := make([]int, 0, nline+1)

	n := 0
	for _, c := range in {
		if c == '\n' {
			ends = append(ends, n)
			continue
		}

		masks[n] = colors[c]
		n++
	}

	// if len(ends) == 0 || ends[len(ends)-1] < n { // unexercised
	// 	ends = append(ends, n)
	// }

	acc1, start := 0, 0
	for _, end := range ends {
		acc1 += period(masks[start:], end-start)
		start = end
	}

	return acc1, period(masks, n)
}

var colors = func() [256]byte {
	var masks [256]byte

	for i, c := range []byte("roygbv") {
		masks[c] = 1 << i
	}

	masks['?'] = 63

	return masks
}()

// period requires eight readable padding bytes after the pattern.
func period(masks []byte, n int) int {
	const maxUint64 uint64 = math.MaxUint64

search:
	for k := 1; k < n; k++ {
		for j := 0; j < k; j += 8 {

			fits := maxUint64

			for i := j; i < n; i += k {
				mask := binary.LittleEndian.Uint64(masks[i : i+8])

				if i+8 > n {
					mask |= maxUint64 << (8 * (n - i))
				}

				fits &= mask

				// A zero byte means one residue class has no compatible color.
				if (fits-0x0101010101010101)&^fits&0x8080808080808080 != 0 {
					continue search
				}
			}
		}

		return k
	}

	// Period n always fits: each residue class holds a single position.
	return n
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
