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
	// parse input into ops
	fields := bytes.Fields(input)

	ops := make([]op, len(fields))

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

	// part 1: compute all reachable values for at most 3 presses
	var bufs [2][10000]int16
	var seens [2][10000]bool

	todos := [2][]int16{bufs[0][:1], bufs[1][:0]}
	seens[0][0] = true
	for depth := range 3 {
		cur, nxt := depth&1, (depth+1)&1
		clear(seens[nxt][:])

		todos[nxt] = todos[nxt][:0]
		for _, v := range todos[cur] {
			for _, op := range ops {
				n := op.apply(v)

				if seens[nxt][n] {
					continue
				}

				seens[nxt][n] = true
				todos[nxt] = append(todos[nxt], n)
			}

			if seens[nxt][v] {
				continue
			}

			seens[nxt][v] = true
			todos[nxt] = append(todos[nxt], v)

		}
	}

	for _, v := range todos[1] {
		acc1 += int(v)
	}

	// part 2: compute all reachable values for unlimited presses
	seen := seens[0][:]

	clear(seen)
	seen[0] = true

	stack := todos[0][:1]
	stack[0] = 0
	for len(stack) > 0 {
		v := stack[len(stack)-1] // pop last
		stack = stack[:len(stack)-1]

		for _, op := range ops {
			if v > op.vmax {
				continue
			}

			n := op.apply(v)

			if seen[n] {
				continue
			}

			stack = append(stack, n)
			seen[n] = true
		}
	}

	for i, ok := range seen {
		if !ok {
			continue
		}

		acc2 += i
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
	var res int16

	t16, f16 := int16(to), int16(from)

	if v == 0 {
		return t16 & ((f16 - 1) >> 15)
	}

	q := v / 10
	d := v - q*10
	if d == f16 {
		d = t16
	}
	res += d

	if q == 0 {
		return res
	}

	v = q
	q = v / 10
	d = v - q*10
	if d == f16 {
		d = t16
	}
	res += d * 10

	if q == 0 {
		return res
	}

	v = q
	q = v / 10
	d = v - q*10
	if d == f16 {
		d = t16
	}
	res += d * 100

	if q == 0 {
		return res
	}

	v = q
	q = v / 10
	d = v - q*10
	if d == f16 {
		d = t16
	}
	res += d * 1000

	if q == 0 {
		return res
	}

	d = q
	if d == f16 {
		d = t16
	}
	res += d * 10000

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
