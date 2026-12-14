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
	"os"
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in, 2026)
	print(acc1, acc2)
}

func solve(input []byte, target int) (int, int) {
	const hintsz = 180

	input = bytes.TrimRight(input, "\n")

	ops := make([]op, 0, hintsz)
	bound, acc := target, target

	for line := range bytes.SplitSeq(input, []byte{'\n'}) {
		var fields [9][]byte

		n := 0
		for field := range bytes.FieldsSeq(line) {
			// if n == len(fields) { // not exercized in the input
			// 	break
			// }

			fields[n] = field
			n++
		}

		o := op{sign: -1, c: atoi(fields[2])}

		if fields[2][0] == 'a' {
			o.sign = 1
			o.c = atoi(fields[4])
		}

		if n > 5 {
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

	return acc, count(ops, bound, target)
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

func count(ops []op, bound, target int) int {
	type δ struct {
		pos, count int
	}

	δs := make([]δ, 2, 2*len(ops)+2)
	δs[0] = δ{-bound, 1}
	δs[1] = δ{bound + 1, -1}

	for _, o := range ops {
		sum := 0

		for i := range δs {
			d := &δs[i]

			switch o.mode {
			case '<':
				if d.pos >= o.y {
					continue
				}

				sum += d.count
			case '>':
				if d.pos <= o.y {
					sum += d.count
					continue
				}
			}

			d.pos += o.c
			if o.sign < 0 {
				d.pos = 2*o.c + 1 - d.pos
				d.count = -d.count
			}
		}

		// Restore the cut boundary and add its transformed counterpart.
		if sum != 0 {
			switch o.mode {
			case '<':
				δs = append(δs, δ{o.y, sum})
				if o.sign < 0 {
					δs = append(δs, δ{o.c - o.y + 1, sum})
				} else {
					δs = append(δs, δ{o.y + o.c, -sum})
				}
			case '>':
				δs = append(δs, δ{o.y + 1, -sum})
				if o.sign < 0 {
					δs = append(δs, δ{o.c - o.y, -sum})
				} else {
					δs = append(δs, δ{o.y + 1 + o.c, sum})
				}
			}
		}
	}

	count := 0
	for _, d := range δs {
		if d.pos <= target {
			count += d.count
		}
	}

	return count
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
