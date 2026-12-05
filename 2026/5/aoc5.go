// aoc5.go --
// advent of code 2026 day 5
//
// https://adventofcode.com/2026/day/5
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-5: initial commit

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

func solve(input []byte) (int, int) {
	fields := bytes.Fields(input)
	fsz := len(fields)

	ops := make([]op, fsz)

	for i, f := range fields {
		raw := f[1 : len(f)-1] // strip brackets

		op := op{vmax: 9999}
		switch raw[0] {
		case '*':
			op.id, op.a = raw[0], raw[1]-'0'
			op.vmax = 9999 / int16(op.a)
		case '/':
			op.id = raw[0]
			op.a = raw[1] - '0'
		case 'o':
			op.id = raw[0]
			op.vmax = 4095
		case 'b':
			op.id = raw[0]
		default: // 0-9
			op.id = raw[0] - '0'
			op.vmax = 999

			if len(raw) > 1 { // replace digit
				op.a = raw[3] - '0'
				op.vmax = 9999
			}
		}

		ops[i] = op
	}

	var acc1, acc2 int

	// part 1: compute all reachable values for 3 presses
	var cur, nxt [10000]bool

	cur[0] = true
	for range 3 {
		for v, ok := range cur {
			if !ok {
				continue
			}

			v := int16(v)
			for _, cap := range ops {
				nxt[cap.apply(v)] = true
			}

			nxt[v] = true
		}
		cur, nxt = nxt, cur
		clear(nxt[:])
	}

	for i, ok := range cur {
		if ok {
			acc1 += i
		}
	}

	// part 2: compute all reachable values for unlimited presses
	seen := nxt[:] // nxt is already cleared
	seen[0] = true

	todo := make([]int16, 1, 10000) // initialize with 0
	for len(todo) > 0 {
		v := todo[len(todo)-1] // pop last
		todo = todo[:len(todo)-1]

		for _, cap := range ops {
			n := v

			if v <= cap.vmax {
				n = cap.apply(v)
			}

			if !seen[n] {
				todo = append(todo, n)
				acc2 += int(n)

				seen[n] = true
			}
		}
	}

	return acc1, acc2
}

type op struct {
	vmax  int16
	id, a byte
}

func (o op) apply(v int16) int16 {
	switch o.id {
	case '*':
		return v * int16(o.a)
	case '/':
		return v / int16(o.a)
	case 'o':
		var oct, place int16 = 0, 1
		for v > 0 {
			oct += (v % 8) * place
			place *= 10
			v /= 8
		}
		return oct
	case 'b':
		return v / 10
	default:
		if o.a > 0 {
			return rep(v, o.id, o.a)
		}

		return v*10 + int16(o.id)
	}
}

func rep(v int16, from, to byte) int16 {
	if v == 0 {
		if from == 0 {
			return int16(to)
		}

		return 0
	}

	var res, place int16 = 0, 1

	for v > 0 {
		digit := v % 10
		if digit == int16(from) {
			digit = int16(to)
		}

		res += int16(digit) * place
		place *= 10
		v /= 10
	}

	return res
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
