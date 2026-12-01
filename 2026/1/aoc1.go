// aoc1.go --
// advent of code 2026 day 1
//
// https://adventofcode.com/2026/day/1
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-1: initial commit

package main

import (
	"io"
	"math"
	"os"
	"strconv"
)

const maxID = 1000

func main() {
	// read input from stdin
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(in []byte) (uint32, uint32) {
	var hst [maxID]uint32 // id histogram

	ctoi := func(c byte) int { return int(c - '0') }

	switch {
	case len(in)%16 == 0: // fixed width 3-digit IDs with newline
		for i := 0; i < len(in); i += 16 {
			// unroll 4 IDs per 16-byte block: 0-2, 4-6, 8-10, 12-14
			a, b, c := ctoi(in[i]), ctoi(in[i+1]), ctoi(in[i+2])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(in[i+4]), ctoi(in[i+5]), ctoi(in[i+6])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(in[i+8]), ctoi(in[i+9]), ctoi(in[i+10])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(in[i+12]), ctoi(in[i+13]), ctoi(in[i+14])
			hst[a*100+b*10+c]++
		}
	case len(in)%8 == 0: // fixed width 3-digit IDs with newline
		for i := 0; i < len(in); i += 8 {
			// unroll 2 IDs per 8-byte block
			a, b, c := ctoi(in[i]), ctoi(in[i+1]), ctoi(in[i+2])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(in[i+4]), ctoi(in[i+5]), ctoi(in[i+6])
			hst[a*100+b*10+c]++
		}
	case len(in)%4 == 0: // fixed width 2-digit IDs with newline
		for i := 0; i < len(in); i += 4 {
			a, b, c := ctoi(in[i]), ctoi(in[i+1]), ctoi(in[i+2])
			hst[a*100+b*10+c]++
		}
	default: // fixed width 2-digit IDs with newline
		for i := 0; i < len(in); i += 3 {
			a, b := ctoi(in[i]), ctoi(in[i+1])
			hst[a*10+b]++
		}
	}

	type id struct{ i, n uint32 } // ID and its frequency

	var (
		mx [3]id

		mn = [3]id{
			{0, math.MaxUint32},
			{0, math.MaxUint32},
			{0, math.MaxUint32},
		}
	)

	// find top 3 max and min IDs
	for i := range hst {
		i := uint32(i)
		n := hst[i]

		if n == 0 {
			continue
		}

		// update top 3 max freq IDs: mx[0] >= mx[1] >= mx[2]
		switch {
		case n > mx[0].n:
			mx[2], mx[1], mx[0] = mx[1], mx[0], id{i, n}
		case n > mx[1].n:
			mx[2], mx[1] = mx[1], id{i, n}
		case n > mx[2].n:
			mx[2] = id{i, n}
		}

		// update top 3 min freq IDs: mn[0] <= mn[1] <= mn[2]
		switch {
		case n < mn[0].n:
			mn[2], mn[1], mn[0] = mn[1], mn[0], id{i, n}
		case n < mn[1].n:
			mn[2], mn[1] = mn[1], id{i, n}
		case n < mn[2].n:
			mn[2] = id{i, n}
		}
	}

	return mx[0].i * mx[1].i * mx[2].i, mn[0].i * mn[1].i * mn[2].i
}

func print(a, b uint32) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
