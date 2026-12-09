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

	p.solve()

	return p1, p.score()
}

const shapes = "|-F7LJ"

var ends = [6]uint8{0b0101, 0b1010, 0b0110, 0b1100, 0b0011, 0b1001}
var costs = [6]int{2, 3, 5, 7, 11, 13}

var allowed = func() (table [4][64]uint8) {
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
	adj   [][4]int32
}

func parse(input []byte) *puzzle {
	lines := bytes.Split(bytes.TrimSpace(input), []byte{'\n'})

	p := &puzzle{w: len(lines[0]), h: len(lines)}
	n := p.w * p.h

	p.masks = make([]uint8, n)
	p.known = make([]bool, n)
	p.adj = make([][4]int32, n)

	for y, line := range lines {
		for x, c := range line {
			i := y*p.w + x
			p.adj[i] = [4]int32{-1, -1, -1, -1}

			if y > 0 {
				p.adj[i][0] = int32(i - p.w)
			}

			if x+1 < p.w {
				p.adj[i][1] = int32(i + 1)
			}

			if y+1 < p.h {
				p.adj[i][2] = int32(i + p.w)
			}

			if x > 0 {
				p.adj[i][3] = int32(i - 1)
			}

			switch c {
			case '.':
				p.masks[i] = 63
			case '#':
				p.known[i] = true
			default:
				s := bytes.IndexByte([]byte(shapes), c)
				p.masks[i] = 1 << s
				p.known[i] = true
			}
		}
	}

	return p
}

func (p *puzzle) propagate() {
	var todo []int

	for i, m := range p.masks {
		if p.known[i] {
			todo = append(todo, i)
			continue
		}

		for k, neighbor := range p.adj[i] {
			if neighbor < 0 {
				m &= allowed[k][0]
			}
		}

		p.masks[i] = m
		if m&(m-1) == 0 {
			todo = append(todo, i)
		}
	}

	for len(todo) > 0 {
		i := todo[len(todo)-1]
		todo = todo[:len(todo)-1]

		for k, neighbor := range p.adj[i] {
			if neighbor < 0 {
				continue
			}

			j := int(neighbor)

			m := p.masks[j]
			if m == 0 || m&(m-1) == 0 {
				continue
			}

			m &= allowed[(k+2)%4][p.masks[i]]

			p.masks[j] = m
			if m&(m-1) == 0 {
				todo = append(todo, j)
			}
		}
	}
}

func (p *puzzle) solve() {
	n := len(p.masks)
	seen := make([]int, n)
	for i := range seen {
		seen[i] = -1
	}
	// Only the two endpoints of a trace need up-to-date pair IDs.
	var pairs [][2]int
	trace := func(start, direction, id int) int {
		i, k := start, direction
		for {
			seen[i] = id
			nxt := int(p.adj[i][k])
			if nxt < 0 || p.masks[nxt] == 0 {
				return -1
			}

			m := p.masks[nxt]
			if m&(m-1) != 0 {
				return i
			}

			if commons[m]&(1<<((k+2)%4)) == 0 || seen[nxt] >= 0 {
				return -1
			}

			i = nxt
			e := commons[m] &^ (1 << ((k + 2) % 4))
			if bits.OnesCount8(e) != 1 {
				return -1
			}

			k = bits.TrailingZeros8(e)
		}
	}

	for i, m := range p.masks {
		if m == 0 || m&(m-1) != 0 || seen[i] >= 0 {
			continue
		}

		e := commons[m]
		k1 := bits.TrailingZeros8(e)
		k2 := bits.TrailingZeros8(e & (e - 1))
		id := len(pairs)

		first := trace(i, k1, id)

		seen[i] = -1
		second := trace(i, k2, id)

		seen[first], seen[second] = id, id
		pairs = append(pairs, [2]int{first, second})
	}

	var todo []int
	for i, m := range p.masks {
		if m&(m-1) != 0 {
			todo = append(todo, i)
		}
	}

	pending, ncomp := len(todo), len(pairs)
	for len(todo) > 0 {
		i := todo[0]
		todo = todo[1:]
		m := p.masks[i]
		progress := false

		if m&(m-1) == 0 {
			for k, neighbor := range p.adj[i] {
				if neighbor < 0 {
					continue
				}

				j := int(neighbor)
				old := p.masks[j]
				if old == 0 || old&(old-1) == 0 {
					continue
				}

				next := old & allowed[(k+2)%4][m]

				p.masks[j] = next
			}

			seen[i] = len(pairs)
			pairs = append(pairs, [2]int{i, i})
			ncomp++
			for e := commons[m]; e != 0; e &= e - 1 {
				k := bits.TrailingZeros8(e)

				j := int(p.adj[i][k])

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
			pending--
			progress = true
		} else {
			for _, k := range [2]int{1, 2} {
				neighbor := p.adj[i][k]
				if neighbor < 0 {
					continue
				}

				j := int(neighbor)
				nm := p.masks[j]
				if nm == 0 || nm&(nm-1) == 0 {
					continue
				}

				matched := false
				for a, first := range p.adj[i] {
					if a == k || first < 0 || seen[first] < 0 {
						continue
					}

					if commons[p.masks[first]]&(1<<((a+2)%4)) == 0 {
						continue
					}

					for b, second := range p.adj[j] {
						if b == (k+2)%4 || second < 0 || seen[second] != seen[first] {
							continue
						}
						if commons[p.masks[second]]&(1<<((b+2)%4)) != 0 {
							matched = true
						}
					}
				}

				if matched {
					newM := m & allowed[k][0]
					newN := nm & allowed[(k+2)%4][0]

					progress = progress || newM != m || newN != nm
					m, p.masks[i], p.masks[j] = newM, newM, newN
				}
			}
			todo = append(todo, i)
		}

		// Stop after a complete pass without narrowing or fixing a tile.
		if progress {
			pending = len(todo)
		} else {
			pending--
		}
	}
}

func (p *puzzle) score() int {
	score := 0
	for i, m := range p.masks {
		if m != 0 && m&(m-1) == 0 {
			score += costs[bits.TrailingZeros8(m)] * (1 + i/p.w + 1000*(i%p.w))
		}
	}
	return score
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
