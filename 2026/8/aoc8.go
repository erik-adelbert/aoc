// aoc8.go --
// advent of code 2026 day 8
//
// https://adventofcode.com/2026/day/8
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-8: initial commit

package main

import (
	"bytes"
	"io"
	"math"
	"os"
	"strings"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	p1, p2 := solve(in)
	print(p1, p2)
}

func solve(input []byte) (string, string) {
	fields := bytes.Fields(input)

	seed := fields[1]

	start1 := atoi[int64](fields[4])
	start2 := start1 + 100_000_000_000_000

	length := atoi[int](fields[7])

	p1 := sub(seed, start1, length)
	p2 := sub(seed, start2, length)

	return p1, p2
}

// sub returns the substring of the infinite sequence starting at
// (1-indexed) position start with the given length.
func sub(seed []byte, start int64, length int) string {
	var sb strings.Builder

	sb.Grow(length)

	for i := range length {
		i := int64(i)
		sb.WriteByte(chr(seed, start+i))
	}

	return sb.String()
}

// chr returns the byte at 1-indexed position p (p >= 1).
func chr(seed []byte, p int64) byte {
	n := int64(len(seed))

	klen := func(k int64) int64 {
		return n + k*(k+1)/2
	}

	for {
		k := kmin(n, p)
		if k == 0 {
			// p is within the original seed
			return seed[p-1]
		}

		// if p is in the previous part, loop again with smaller k
		if p <= klen(k-1) {
			continue
		}

		off := p - klen(k-1) // 1..k
		p = 2*k - off        // 1-indexed into T_{k-1}
	}
}

// kmin returns the smallest k >= 0 such that length of T_k >= p.
func kmin(n, p int64) int64 {
	if p <= n {
		return 0
	}

	d := p - n

	k := int64((math.Sqrt(float64(1+8*d)) - 1) / 2)

	for k*(k+1)/2 < d {
		k++
	}

	for k > 0 && (k-1)*k/2 >= d {
		k--
	}

	return k
}

func print(a, b string) {
	var out []byte

	out = append(out, a...)
	out = append(out, ' ')
	out = append(out, b...)
	out = append(out, '\n')

	os.Stdout.Write(out)
}

func atoi[T ~int | int64](s []byte) (n T) {
	for i := range s {
		n = 10*n + T(s[i]-'0')
	}

	return
}
