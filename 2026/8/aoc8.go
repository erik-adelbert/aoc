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
	"io"
	"math"
	"os"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	p1, p2 := solve(in)
	print(p1, p2)
}

func solve(input []byte) (string, string) {
	fields := words(input)

	seed := fields[1]

	start1 := int64(atoi(fields[4]))
	start2 := start1 + 100_000_000_000_000

	length := atoi(fields[7])

	pre := prefix(seed, max(64, len(seed)))

	p1 := sub(seed, pre, start1, length)
	p2 := sub(seed, pre, start2, length)

	return p1, p2
}

// prefix materializes at least size bytes of the infinite sequence.
func prefix(seed []byte, size int) []byte {
	// last appended block may overshoot by up to k-1 ~ sqrt(2*size)
	buf := make([]byte, len(seed), size+int(math.Sqrt(float64(2*size)))+1)
	copy(buf, seed)

	for k := 1; len(buf) < size; k++ {
		// step k appends T_{k-1}[k-1:2k-1] reversed
		for i := 2*k - 2; i >= k-1; i-- {
			buf = append(buf, buf[i])
		}
	}

	return buf
}

// sub returns the substring of the infinite sequence starting at
// (1-indexed) position start with the given length.
func sub(seed, pre []byte, start int64, length int) string {
	n, m := int64(len(seed)), int64(len(pre))

	lo, hi := start, start+int64(length)-1
	rev := false

	// descend the whole range at once: each reversal maps a contiguous
	// range to a contiguous range in the previous part, flipping its
	// orientation
	for hi > m {
		k := kmin(hi, n)
		base := n + (k-1)*k/2 // klen(k-1)

		if lo <= base {
			break // range straddles a block boundary: finish per char
		}

		c := 2*k + base
		lo, hi = c-hi, c-lo
		rev = !rev
	}

	buf := make([]byte, length)

	for i := range length {
		j := i

		if rev {
			j = length - 1 - i
		}

		buf[j] = chr(seed, pre, lo+int64(i))
	}

	return string(buf)
}

// chr returns the byte at 1-indexed position p (p >= 1).
func chr(seed, pre []byte, p int64) byte {
	n, m := int64(len(seed)), int64(len(pre))

	for p > m {
		k := kmin(p, n)
		base := n + (k-1)*k/2 // klen(k-1)

		off := p - base // 1..k
		p = 2*k - off   // 1-indexed into T_{k-1}
	}

	return pre[p-1]
}

// kmin returns the smallest k >= 0 such that length of T_k >= p.
func kmin(p, n int64) int64 {
	if p <= n {
		return 0
	}

	d := p - n

	// estimate k
	k := int64((math.Sqrt(float64(1+8*d)) - 1) / 2)

	// fix rounding errors
	for k*(k+1)/2 < d {
		k++
	}

	for k > 0 && (k-1)*k/2 >= d {
		k--
	}

	return k
}

func words(input []byte) (words [8][]byte) {
	var i, n int

	insz, wdsz := len(input), len(words)

	for i < insz && n < wdsz {
		if input[i] == ' ' || input[i] == '\n' {
			i++
			continue
		}

		start := i

		for i < insz && input[i] != ' ' && input[i] != '\n' {
			i++
		}

		words[n] = input[start:i]
		n++
	}

	return words
}

func print(a, b string) {
	var out []byte

	out = append(out, a...)
	out = append(out, ' ')
	out = append(out, b...)
	out = append(out, '\n')

	os.Stdout.Write(out)
}

func atoi(s []byte) (n int) {
	for i := range s {
		n = 10*n + int(s[i]-'0')
	}

	return
}
