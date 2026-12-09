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
	"slices"
	"strconv"
	"sync"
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

	s := newSolver(p)
	if !s.prune() {
		s.solve()
	}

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

func (p *puzzle) narrow(i int) uint8 {
	m := p.masks[i]

	for k, neighbor := range p.adj[i] {
		j := int(neighbor)
		nxt := uint8(0)
		if j >= 0 {
			nxt = p.masks[j]
		}

		m &= allowed[k][nxt]
	}

	return m
}

func (p *puzzle) deduce() {
	var s scratch
	p.deduceOne(0, p.h, 0, p.h, &s)
}

type scratch struct {
	queue  []int32
	queued []bool
}

func (p *puzzle) deduceOne(start, end, lower, upper int, buf *scratch) {
	n := len(p.masks)
	lox, upx := lower*p.w, upper*p.w

	if cap(buf.queue) < n {
		buf.queue = make([]int32, 0, n)
	}

	if cap(buf.queued) < n {
		buf.queued = make([]bool, n)
	} else {
		buf.queued = buf.queued[:n]
		clear(buf.queued)
	}

	queue := buf.queue[:0]
	queued := buf.queued
	for i := start * p.w; i < end*p.w; i++ {
		if !p.known[i] {
			queue = append(queue, int32(i))
			queued[i] = true
		}
	}

	for head := 0; head < len(queue); head++ {
		i := int(queue[head])
		queued[i] = false

		m := p.narrow(i)
		if m == p.masks[i] {
			continue
		}

		p.masks[i] = m

		for _, neighbor := range p.adj[i] {
			j := int(neighbor)
			if j >= 0 && j >= lox && j < upx && !p.known[j] && !queued[j] {
				queue = append(queue, int32(j))
				queued[j] = true
			}
		}

	}
	buf.queue = queue[:0]
}

func (p *puzzle) propagate() {
	const nstrip, padding = 3, 2

	if p.h < 10*nstrip {
		p.deduce()
		return
	}

	type rows struct{ start, end int }

	var parts [nstrip]rows
	var bands [nstrip - 1]rows
	var scratch [nstrip]scratch

	inner, y := p.h-(nstrip-1)*padding, 0

	for i := range nstrip {
		length := inner*(i+1)/nstrip - inner*i/nstrip
		parts[i] = rows{y, y + length}
		y += length

		if i < len(bands) {
			bands[i] = rows{y, y + padding}
			y += padding
		}
	}

	for _, band := range bands {
		p.deduceOne(band.start, band.end, band.start, band.end, &scratch[0])
	}

	var wg sync.WaitGroup

	for i, part := range parts {
		wg.Go(func() {
			p.deduceOne(part.start, part.end, part.start, part.end, &scratch[i])
		})
	}

	wg.Wait()

	for _, band := range bands {
		p.deduceOne(band.start, band.end, 0, p.h, &scratch[0])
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

func label(p *puzzle) [][]int {
	var cells, starts, todo []int
	seen := make([]bool, len(p.masks))

	for i, m := range p.masks {
		if m == 0 || m&(m-1) == 0 || seen[i] {
			continue
		}

		seen[i] = true
		starts = append(starts, len(cells))

		todo = append(todo, i)

		for len(todo) > 0 {
			j := todo[len(todo)-1]
			todo = todo[:len(todo)-1]

			cells = append(cells, j)
			for _, neighbor := range p.adj[j] {
				if neighbor < 0 || seen[neighbor] {
					continue
				}

				q := int(neighbor)
				if p.masks[q] != 0 && p.masks[q]&(p.masks[q]-1) != 0 {
					seen[q] = true
					todo = append(todo, q)
				}
			}
		}
	}

	areas := make([][]int, len(starts))

	for i, lo := range starts {

		hi := len(cells)
		if i+1 < len(starts) {
			hi = starts[i+1]
		}

		areas[i] = cells[lo:hi:hi]
	}

	return areas
}

type change struct {
	kind, i, old int
}

type solver struct {
	p      *puzzle
	links  []uint8
	other  []int
	pieces int
	trail  []change
	queue  []int
	queued []bool
}

func newSolver(p *puzzle) *solver {
	n := len(p.masks)
	s := &solver{
		p:      p,
		links:  make([]uint8, n),
		other:  make([]int, n),
		queued: make([]bool, n),
	}

	for i, m := range p.masks {
		s.other[i] = i

		if m == 0 {
			continue
		}

		s.pieces++
		s.links[i] = (commons[m] >> 1) & 3
	}

	for i := range n {
		for bit, j := range [2]int{i + 1, i + p.w} {
			if s.links[i]&(1<<bit) == 0 || s.other[i] == j {
				continue
			}

			a, b := s.other[i], s.other[j]
			s.other[a], s.other[b] = b, a
			s.pieces--
		}
	}

	return s
}

func (s *solver) edge(i, k int) (int, uint8) {
	switch k {
	case 0:
		return i - s.p.w, 2
	case 1:
		return i, 1
	case 2:
		return i, 2
	default:
		return i - 1, 1
	}
}

func (s *solver) link(i, k int) bool {
	e, bit := s.edge(i, k)

	if s.links[e]&bit != 0 {
		return true
	}

	s.trail = append(s.trail, change{1, e, int(s.links[e])})

	s.links[e] |= bit
	j := e + 1
	if bit == 2 {
		j = e + s.p.w
	}

	if s.other[e] == j {
		return s.pieces == 1
	}

	a, b := s.other[e], s.other[j]

	s.trail = append(s.trail, change{2, a, s.other[a]}, change{3, b, s.other[b]})
	s.other[a], s.other[b] = b, a
	s.pieces--

	return true
}

func (s *solver) unloop(i int, m uint8) uint8 {
	result := m

	for sh := range 6 {
		if m&(1<<sh) == 0 {
			continue
		}

		var nxt [2]int

		n := 0
		for k := range 4 {
			if ends[sh]&(1<<k) == 0 {
				continue
			}

			e, bit := s.edge(i, k)
			if s.links[e]&bit != 0 {
				continue
			}

			nxt[n] = int(s.p.adj[i][k])
			n++
		}

		if (n == 1 && s.other[i] == nxt[0] && s.pieces != 1) ||
			(n == 2 && s.other[nxt[0]] == nxt[1] && s.pieces != 2) {
			result &^= 1 << sh
		}
	}

	return result
}

func (s *solver) prune() bool {
	for {
		changed, open := false, false

		for i, m := range s.p.masks {
			if bits.OnesCount8(m) <= 1 {
				continue
			}

			open = true
			free := s.unloop(i, m)
			if free == m {
				continue
			}

			_ = s.set(i, free)
			_ = s.propagate()

			s.trail = s.trail[:0]
			changed = true
		}
		if !changed {
			return !open
		}
	}
}

func (s *solver) set(i int, m uint8) bool {
	s.trail = append(s.trail, change{0, i, int(s.p.masks[i])})
	s.p.masks[i] = m
	if m == 0 {
		return false
	}

	for edges := commons[m]; edges != 0; edges &= edges - 1 {
		if !s.link(i, bits.TrailingZeros8(edges)) {
			return false
		}
	}

	for _, neighbor := range s.p.adj[i] {
		j := int(neighbor)
		if j >= 0 && !s.p.known[j] && !s.queued[j] {
			s.queue = append(s.queue, j)
			s.queued[j] = true
		}
	}

	return true
}

func (s *solver) propagate() bool {
	ok := true
	for len(s.queue) > 0 {
		i := s.queue[len(s.queue)-1]
		s.queue = s.queue[:len(s.queue)-1]

		s.queued[i] = false

		if !ok {
			continue
		}

		m := s.p.narrow(i)

		if m != s.p.masks[i] && !s.set(i, m) {
			ok = false
		}
	}

	return ok
}

func (s *solver) undo(mark int) {
	for len(s.trail) > mark {
		c := s.trail[len(s.trail)-1]
		s.trail = s.trail[:len(s.trail)-1]

		switch c.kind {
		case 0:
			s.p.masks[c.i] = uint8(c.old)
		case 1:
			s.links[c.i] = uint8(c.old)
		case 2:
			s.other[c.i] = c.old
		case 3:
			s.other[c.i] = c.old
			s.pieces++
		}
	}
}

func (s *solver) search(open []int, i, limit int, count *int, first *[]uint8) {
	for i < len(open) {
		cell := open[i]
		m := s.p.masks[cell]

		if bits.OnesCount8(m) < 2 {
			i++
			continue
		}

		free := s.unloop(cell, m)
		if free == m {
			break
		}

		if !s.set(cell, free) || !s.propagate() {
			return
		}
	}

	if i == len(open) {
		(*count)++
		if *count == 1 {
			*first = make([]uint8, len(open))

			for j, cell := range open {
				(*first)[j] = s.p.masks[cell]
			}
		}

		return
	}

	cell := open[i]
	mark := len(s.trail)
	for left := s.p.masks[cell]; left != 0 && *count < limit; left &= left - 1 {
		if s.set(cell, left&-left) && s.propagate() {
			s.search(open, i, limit, count, first)
		}

		s.undo(mark)
	}
}

func (s *solver) settle(cells []int, fill []uint8) {
	for i, cell := range cells {
		s.p.masks[cell] = fill[i]

		for edges := commons[fill[i]]; edges != 0; edges &= edges - 1 {
			_ = s.link(cell, bits.TrailingZeros8(edges))
		}
	}
}

func (s *solver) solve() {
	areas := label(s.p)

	todo := make([]int, len(areas))
	for i := range todo {
		todo[i] = i
	}

	for settled := true; settled && len(todo) > 0; {
		settled = false

		keep := todo[:0]

		for _, id := range todo {
			mark := len(s.trail)

			var count int
			var first []uint8

			s.search(areas[id], 0, 2, &count, &first)
			s.undo(mark)

			switch count {
			case 1:
				s.settle(areas[id], first)
				settled = true
			default:
				keep = append(keep, id)
			}
		}

		todo = keep
	}

	var open []int

	for _, id := range todo {
		open = append(open, areas[id]...)
	}

	slices.Sort(open)

	var count int
	var first []uint8

	s.search(open, 0, 1, &count, &first)
	s.settle(open, first)
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
