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

func solve(in []byte) (int, int) {
	var hst [maxID]int // id histogram

	ctoi := func(c byte) int { return int(c - '0') }

	switch {
	case len(in)%4 == 0: // fixed width 3-digit IDs with newline
		for i := 0; i < len(in); i += 8 {
			// unroll 2 IDs per 8-byte block
			a, b, c := ctoi(in[i]), ctoi(in[i+1]), ctoi(in[i+2])
			hst[a*100+b*10+c]++

			a, b, c = ctoi(in[i+4]), ctoi(in[i+5]), ctoi(in[i+6])
			hst[a*100+b*10+c]++
		}
	default: // fixed width 2-digit IDs with newline
		for i := 0; i < len(in); i += 3 {
			a, b := ctoi(in[i]), ctoi(in[i+1])
			hst[a*10+b]++
		}
	}

	var (
		mxi [3]int // top 3 max IDs
		mni [3]int // top 3 min IDs

		mxn [3]int    // top 3 max counts
		mnn = [3]int{ // top 3 min counts
			math.MaxInt,
			math.MaxInt,
			math.MaxInt,
		}
	)

	// find top 3 max and min IDs
	for i := range hst {
		n := hst[i]

		if n == 0 {
			continue
		}

		// update top 3 max freq IDs: mxn[0] >= mxn[1] >= mxn[2]
		switch {
		case n > mxn[0]:
			mxi[2], mxi[1], mxi[0] = mxi[1], mxi[0], i
			mxn[2], mxn[1], mxn[0] = mxn[1], mxn[0], n
		case n > mxn[1]:
			mxi[2], mxi[1] = mxi[1], i
			mxn[2], mxn[1] = mxn[1], n
		case n > mxn[2]:
			mxi[2] = i
			mxn[2] = n
		}

		// update top 3 min freq IDs: mnn[0] <= mnn[1] <= mnn[2]
		switch {
		case n < mnn[0]:
			mni[2], mni[1], mni[0] = mni[1], mni[0], i
			mnn[2], mnn[1], mnn[0] = mnn[1], mnn[0], n
		case n < mnn[1]:
			mni[2], mni[1] = mni[1], i
			mnn[2], mnn[1] = mnn[1], n
		case n < mnn[2]:
			mni[2] = i
			mnn[2] = n
		}
	}

	return mxi[0] * mxi[1] * mxi[2], mni[0] * mni[1] * mni[2]
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
