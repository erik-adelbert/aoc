// aoc11.go --
// advent of code 2026 day 11
//
// https://adventofcode.com/2026/day/11
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-11: initial commit

package main

import (
	"bytes"
	"io"
	"math"
	"os"
	"slices"
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(input []byte) (int, int) {
	var ops []op
	bound, acc := 2026, 2026

	for line := range bytes.SplitSeq(input, []byte{'\n'}) {
		if len(line) == 0 {
			continue
		}

		fields := bytes.Fields(line)

		o := op{sign: 1}

		if fields[2][0] == 'a' {
			o.c = atoi(fields[4])
		} else {
			o.sign = -1
			o.c = atoi(fields[2])
		}

		if len(fields) > 5 {
			o.mode = fields[7][0]
			o.y = atoi(fields[8])
		}

		ops = append(ops, o)

		bound += o.c
		if o.c < 0 {
			bound -= 2 * o.c
		}

		acc = o.eval(acc)
	}

	return acc, count(ops, bound, 2026)
}

type op struct {
	sign, c int
	mode    byte
	y       int
}

func (o op) eval(x int) int {
	if o.mode == '<' && x >= o.y || o.mode == '>' && x <= o.y {
		return x
	}

	return o.sign*x + o.c
}

type span struct {
	lo, hi int
	count  int
}

func count(ops []op, bound, target int) int {
	spans := []span{{-bound, bound, 1}}

	var skip, run, nxt []span

	for _, o := range ops {
		skip, run, nxt = skip[:0], run[:0], nxt[:0]

		for _, s := range spans {
			lo, hi := s.lo, s.hi

			switch o.mode {
			case '<':
				skip = add(skip, max(lo, o.y), hi, s.count)
				hi = min(hi, o.y-1)
			case '>':
				skip = add(skip, lo, min(hi, o.y), s.count)
				lo = max(lo, o.y+1)
			}

			if lo <= hi {
				run = append(run, span{o.sign*lo + o.c, o.sign*hi + o.c, s.count})
			}
		}

		// reverse the run spans if the operation has a negative sign
		if o.sign < 0 {
			slices.Reverse(run)

			for i := range run {
				run[i].lo, run[i].hi = run[i].hi, run[i].lo
			}
		}

		nxt = merge(skip, run, nxt)
		spans, nxt = nxt, spans
	}

	// find the span containing the target
	for _, s := range spans {
		if s.lo <= target && target <= s.hi {
			return s.count
		}
	}

	return 0 // unreached
}

func add(spans []span, lo, hi, count int) []span {
	if lo > hi || count == 0 {
		return spans
	}

	n := len(spans)
	if n > 0 && spans[n-1].count == count && spans[n-1].hi+1 == lo {
		spans[n-1].hi = hi
		return spans
	}

	return append(spans, span{lo, hi, count})
}

func merge(left, right, out []span) []span {
	l, r := 0, 0       // indices for spans
	cur := math.MaxInt // current position in the merged spans

	if len(left) > 0 {
		cur = left[0].lo
	}

	if len(right) > 0 {
		cur = min(cur, right[0].lo)
	}

	for l < len(left) || r < len(right) {
		lmatch := l < len(left) && left[l].lo <= cur
		rmatch := r < len(right) && right[r].lo <= cur

		if !lmatch && !rmatch {
			switch {
			case l == len(left):
				cur = right[r].lo
			case r == len(right):
				cur = left[l].lo
			default:
				cur = min(left[l].lo, right[r].lo)
			}

			continue
		}

		nxt := math.MaxInt
		count := 0

		if l < len(left) {
			if lmatch {
				nxt = min(nxt, left[l].hi)
				count += left[l].count
			} else {
				nxt = min(nxt, left[l].lo-1)
			}
		}

		if r < len(right) {
			if rmatch {
				nxt = min(nxt, right[r].hi)
				count += right[r].count
			} else {
				nxt = min(nxt, right[r].lo-1)
			}
		}

		out = add(out, cur, nxt, count)
		cur = nxt + 1

		if lmatch && left[l].hi == nxt {
			l++ // move to the next left span
		}

		if rmatch && right[r].hi == nxt {
			r++ // move to the next right span
		}
	}

	return out
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}

func atoi(s []byte) int {
	sign := 1

	if s[0] == '-' {
		sign = -1
		s = s[1:]
	}

	n := 0
	for i := range s {
		n = n*10 + int(s[i]-'0')
	}

	return sign * n
}
