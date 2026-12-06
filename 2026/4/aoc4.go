// aoc4.go --
// advent of code 2026 day 4
//
// https://adventofcode.com/2026/day/4
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-4: initial commit

package main

import (
	"bytes"
	"io"
	"os"
	"strconv"
	"sync"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(in []byte) (int, int) {
	var (
		wg         sync.WaitGroup
		acc1, acc2 int
	)

	// part 2 - period length for the entire input as a single sequence
	wg.Go(func() {
		mono := make([]byte, len(in))
		n := 0
		for _, c := range in {
			mono[n] = c
			if c != '\n' {
				n++
			}
		}
		acc2 = period(mono[:n])
	})

	// part 1 - sum of period lengths for each line
	for pat := range bytes.SplitSeq(in, []byte{'\n'}) {
		acc1 += period(pat)
	}

	wg.Wait()

	return acc1, acc2
}

func period(pat []byte) int {
	plen := len(pat)

patscan:
	for k := range pat {
		k := k + 1 // 1-indexed period

		for j := range k {
			i := j
			for i < plen && (pat[i] == '?' || pat[i] == 0) {
				i += k
			}

			if i >= plen {
				continue
			}

			want := pat[i]
			for i += k; i < plen; i += k {
				if pat[i] != '?' && pat[i] != want {
					continue patscan
				}
			}
		}

		return k
	}

	return 0
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
