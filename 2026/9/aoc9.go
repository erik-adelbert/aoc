// aoc9.go --
// advent of code 2026 day 9
//
// https://adventofcode.com/2026/day/9
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-9: initial commit

package main

import (
	"bytes"
	"io"
	"math/bits"
	"os"
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(input []byte) (int, int) {
	p := parse(input)

	p.propagate()
	p1 := p.score()
	p2 := p1 + p.solve()

	return p1, p2
}

var shapes = func() (table [256]uint8) {
	for i, s := range "|-F7LJ" {
		table[s] = 1 << i
	}
	return
}()

var ends = [6]uint8{0b0101, 0b1010, 0b0110, 0b1100, 0b0011, 0b1001}
var costs = [6]int{2, 3, 5, 7, 11, 13}

var legal = func() (table [4][64]uint8) {
	for k := range 4 {
		for m := range 64 {
			inward, outward := false, m == 0

			for s := range 6 {
				if m&(1<<s) == 0 {
					continue
				}

				if ends[s]&(1<<((k+2)%4)) != 0 {
					inward = true
				} else {
					outward = true
				}
			}

			for s := range 6 {
				if (ends[s]&(1<<k) != 0 && inward) || (ends[s]&(1<<k) == 0 && outward) {
					table[k][m] |= 1 << s
				}
			}
		}
	}
	return
}()

var commons = func() (table [64]uint8) {
	for m := range 64 {
		e := uint8(15)

		for s := range 6 {
			if m&(1<<s) != 0 {
				e &= ends[s]
			}
		}

		table[m] = e
	}
	return
}()

type puzzle struct {
	w, h  int
	masks []uint8
	known []bool
}

func parse(input []byte) *puzzle {
	lines := bytes.Split(bytes.TrimSpace(input), []byte{'\n'})

	p := &puzzle{w: len(lines[0]) + 2, h: len(lines) + 2}
	n := p.w * p.h

	p.masks = make([]uint8, n)
	p.known = make([]bool, n)

	for y, line := range lines {
		for x, c := range line {
			i := (y+1)*p.w + x + 1

			switch c {
			case '.':
				p.masks[i] = 63
			case '#':
				p.known[i] = true
			default:
				m := shapes[c]

				p.masks[i] = m
				p.known[i] = true
			}
		}
	}

	return p
}

func (p *puzzle) propagate() {
	todo := make([]int, 0, (p.w-2)*(p.h-2)) // each tile is pushed at most once
	offsets := [4]int{-p.w, 1, p.w, -1}

	for y := 1; y < p.h-1; y++ {
		for x := 1; x < p.w-1; x++ {
			i := y*p.w + x
			m := p.masks[i]
			if p.known[i] {
				todo = append(todo, i)
				continue
			}

			if y == 1 {
				m &= legal[0][0]
			}
			if x == p.w-2 {
				m &= legal[1][0]
			}
			if y == p.h-2 {
				m &= legal[2][0]
			}
			if x == 1 {
				m &= legal[3][0]
			}

			p.masks[i] = m
			if m&(m-1) == 0 {
				todo = append(todo, i)
			}
		}
	}

	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]

		for k, offset := range offsets {
			j := i + offset

			m := p.masks[j]
			if m == 0 || m&(m-1) == 0 {
				continue
			}

			m &= legal[(k+2)%4][p.masks[i]]

			p.masks[j] = m
			if m&(m-1) == 0 {
				todo = append(todo, j)
			}
		}
	}
}

// solve fixes the undecided tiles and returns their total value.
func (p *puzzle) solve() (delta int) {
	n := len(p.masks)
	offsets := [4]int{-p.w, 1, p.w, -1}

	seen := make([]int32, n)
	for i := range seen {
		seen[i] = -1
	}

	trace := func(start, direction int, id int32) int {
		i, k := start, direction
		for {
			seen[i] = id
			nxt := i + offsets[k]

			m := p.masks[nxt]
			if m&(m-1) != 0 {
				return i
			}

			i = nxt
			e := commons[m] &^ (1 << ((k + 2) % 4))

			k = bits.TrailingZeros8(e)
		}
	}

	// Only the two endpoints of a trace need up-to-date pair IDs.
	var pairs [][2]int

	for i, m := range p.masks {
		if m == 0 || m&(m-1) != 0 || seen[i] >= 0 {
			continue
		}

		e := commons[m]
		k1 := bits.TrailingZeros8(e)
		k2 := bits.TrailingZeros8(e & (e - 1))
		id := int32(len(pairs))

		first := trace(i, k1, id)

		seen[i] = -1
		second := trace(i, k2, id)

		seen[first], seen[second] = id, id
		pairs = append(pairs, [2]int{first, second})
	}

	cur := make([]int, 0, n)
	for i, m := range p.masks {
		if m&(m-1) != 0 {
			cur = append(cur, i)
		}
	}

	// Undecided tiles are revisited in rounds, in the order they were queued.
	nxt := make([]int, 0, len(cur))

	ncomp := len(pairs)
	for len(cur) > 0 {
		for _, i := range cur {
			mi := p.masks[i]

			if mi&(mi-1) == 0 { // fixed tile
				if mi != 0 {
					delta += p.value(i, mi)
				}

				for k, offset := range offsets {
					j := i + offset

					old := p.masks[j]
					if old == 0 || old&(old-1) == 0 {
						continue
					}

					p.masks[j] = old & legal[(k+2)%4][mi]
				}

				seen[i] = int32(len(pairs))
				pairs = append(pairs, [2]int{i, i})

				ncomp++
				for e := commons[mi]; e != 0; e &= e - 1 {
					k := bits.TrailingZeros8(e)

					j := i + offsets[k]

					if seen[j] < 0 {
						continue
					}

					id := seen[i]

					start := pairs[id][0]
					if start == i {
						start = pairs[id][1]
					}

					other := seen[j]
					if other == id {
						continue
					}

					end := 0
					if pairs[other][0] != j {
						end = 1
					}

					seen[start] = other
					pairs[other][end] = start
					ncomp--
				}
			} else { // undecided tile
				for _, k := range [2]int{1, 2} {
					j := i + offsets[k]

					mj := p.masks[j]
					if mj == 0 || mj&(mj-1) == 0 {
						continue
					}

					matched := false

				search:
					for a, offset := range offsets {
						first := i + offset
						if a == k || seen[first] < 0 {
							continue
						}

						if commons[p.masks[first]]&(1<<((a+2)%4)) == 0 {
							continue
						}

						for b, offset := range offsets {
							second := j + offset
							if b == (k+2)%4 || seen[second] != seen[first] {
								continue
							}

							if commons[p.masks[second]]&(1<<((b+2)%4)) != 0 {
								matched = true
								break search
							}
						}
					}

					if matched {
						nmi := mi & legal[k][0]
						nmj := mj & legal[(k+2)%4][0]

						mi, p.masks[i], p.masks[j] = nmi, nmi, nmj
					}
				}

				nxt = append(nxt, i)
			}
		}

		cur, nxt = nxt, cur[:0]
	}

	return
}

func (p *puzzle) score() (n int) {
	for y := range p.h {
		for x, m := range p.masks[y*p.w : (y+1)*p.w] {
			if m != 0 && m&(m-1) == 0 {
				n += costs[bits.TrailingZeros8(m)] * (y + 1000*(x-1))
			}
		}
	}

	return
}

// value is the score of the fixed tile m at index i.
func (p *puzzle) value(i int, m uint8) int {
	return costs[bits.TrailingZeros8(m)] * (i/p.w + 1000*(i%p.w-1))
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
