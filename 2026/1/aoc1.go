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

	insz := len(in)

	switch {
	case insz%16 == 0: // fixed width 3-digit IDs with newline
		for i := 0; i < insz; i += 16 {
			// unroll 4 IDs per 16-byte block: 0-2, 4-6, 8-10, 12-14
			blk := in[i : i+16]

			a, b, c := ctoi(blk[0]), ctoi(blk[1]), ctoi(blk[2])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(blk[4]), ctoi(blk[5]), ctoi(blk[6])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(blk[8]), ctoi(blk[9]), ctoi(blk[10])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(blk[12]), ctoi(blk[13]), ctoi(blk[14])
			hst[a*100+b*10+c]++
		}
	case insz%8 == 0: // fixed width 3-digit IDs with newline
		for i := 0; i < insz; i += 8 {
			// unroll 2 IDs per 8-byte block
			blk := in[i : i+8]

			a, b, c := ctoi(blk[0]), ctoi(blk[1]), ctoi(blk[2])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(blk[4]), ctoi(blk[5]), ctoi(blk[6])
			hst[a*100+b*10+c]++
		}
	case insz%4 == 0: // fixed width 3-digit IDs with newline
		for i := 0; i < insz; i += 4 {
			blk := in[i : i+4]

			a, b, c := ctoi(blk[0]), ctoi(blk[1]), ctoi(blk[2])
			hst[a*100+b*10+c]++
		}
	default: // fixed width 2-digit IDs with newline
		for i := 0; i < insz; i += 3 {
			blk := in[i : i+3]

			a, b := ctoi(blk[0]), ctoi(blk[1])
			hst[a*10+b]++
		}
	}

	type id struct{ i, n uint32 } // ID and its frequency

	var (
		mx [3]id // top 3 max freq IDs

		mn = [3]id{ // top 3 min freq IDs
			{0, math.MaxUint32},
			{0, math.MaxUint32},
			{0, math.MaxUint32},
		}
	)

	// find top 3 max and min freq IDs
	for i := range hst {
		n := hst[i]

		if n == 0 {
			continue
		}

		i := uint32(i)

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
