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

		op := op{id: raw[0], vmax: 9999}

		switch op.id {
		case 'b':
			// nothing to do for backspace
		case 'o':
			op.vmax = 4095
		case '*':
			op.a = raw[1] - '0'
			op.vmax /= int16(op.a)
		case '/':
			op.a = raw[1] - '0'
		default: // 0-9
			op.id -= '0' // convert ASCII digit to value
			op.vmax = 999

			if len(raw) > 1 { // replace digit
				op.a = raw[3] - '0'
				op.vmax = 9999
			}
		}

		ops[i] = op
	}

	const nstate = 10000

	var acc1, acc2 int

	var (
		seen [nstate]bool
		buf  [nstate]int16
	)

	seen[0] = true
	todo := buf[:1]

	cur := 0
	for depth := 0; cur < len(todo); depth++ {
		nxt := len(todo)

		for _, op := range ops {
			for i := cur; i < nxt; i++ {
				v := todo[i]

				if v > op.vmax {
					continue
				}

				n := op.eval(v)

				if seen[n] {
					continue
				}

				seen[n] = true
				todo = append(todo, n)

				acc2 += int(n)
				if depth < 3 {
					acc1 += int(n)
				}
			}
		}

		cur = nxt
	}

	return acc1, acc2
}

type op struct {
	vmax  int16
	id, a byte
}

func (o op) eval(v int16) int16 {
	switch o.id {
	case 'b':
		return v / 10 // backspace
	case 'o': // octal
		a := v & 7
		b := (v >> 3) & 7
		c := (v >> 6) & 7
		d := (v >> 9) & 7

		return a + b*10 + c*100 + d*1000
	case '*':
		return v * int16(o.a)
	case '/':
		return v / int16(o.a)

	default: // 0-9
		if o.vmax == 9999 { // A->B
			return replace(v, &reps[o.id][o.a])
		}

		return v*10 + int16(o.id) // append digit
	}
}

func replace(v int16, lut *replut) int16 {
	hi, lo := v/100, v%100

	if hi == 0 {
		return lut.normal[lo]
	}

	return lut.normal[hi]*100 + lut.padded[lo]
}

type replut struct {
	normal [100]int16
	padded [100]int16
}

var reps [10][10]replut

func init() {
	for from := range reps {
		for to := range reps[from] {
			tab := &reps[from][to]

			for v := range tab.normal {
				tab.normal[v] = rep(v, from, to)
				tab.padded[v] = tab.normal[v]

				if v < 10 && from == 0 {
					tab.padded[v] += int16(to) * 10
				}
			}
		}
	}
}

func rep(v, from, to int) int16 {
	if v == 0 {
		return int16(to & ((from - 1) >> 15))
	}

	res, place := 0, 1

	for v > 0 {
		d := v % 10
		if d == from {
			d = to
		}

		res += d * place

		v /= 10
		place *= 10
	}

	return int16(res)
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
