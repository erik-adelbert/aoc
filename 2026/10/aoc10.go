// aoc10.go --
// advent of code 2026 day 10
//
// https://adventofcode.com/2026/day/10
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-10: initial commit

package main

import (
	"bytes"
	"io"
	"math/bits"
	"os"
	"strconv"
	"sync"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	acc1, acc2 := solve(in)
	print(acc1, acc2)
}

func solve(input []byte) (int, int) {
	mazes := bytes.Split(input, []byte{'\n', '\n'})
	res := make([][2]int, len(mazes))

	var wg sync.WaitGroup

	last := len(mazes) - 1

	// parallelize solving all but the last maze
	for i, maze := range mazes[:last] {
		wg.Go(func() {
			board := parse(maze)
			p1, p2 := board.solve()
			res[i] = [2]int{p1, p2}
		})
	}

	// solve the last maze separately in the main goroutine
	board := parse(mazes[last])
	p1, p2 := board.solve()
	res[last] = [2]int{p1, p2}

	wg.Wait() // fence

	acc1, acc2 := 1, 1
	for _, result := range res {
		acc1 *= result[0]
		acc2 *= result[1]
	}

	return acc1, acc2
}

type puzzle struct {
	board []byte
	robot []int
	w     int
}

func parse(input []byte) puzzle {
	const bufsz = 12

	lines := bytes.Split(input, []byte{'\n'})
	width := len(lines[0])

	board := make([]byte, 0, width*len(lines))
	robots := make([]int, 0, bufsz)

	for _, line := range lines {
		for x, char := range line {
			if char == '@' {
				robots = append(robots, len(board)+x)
			}
		}
		board = append(board, line...)
	}

	return puzzle{board: board, robot: robots, w: width}
}

func (p puzzle) solve() (int, int) {
	total := 0
	paths := p.paths()

	for _, path := range paths {
		total += path.dist[0]
	}

	return total, all(paths)
}

type path struct {
	next [][4]int
	dist []int
	goal int
}

func (p puzzle) paths() []path {
	paths := make([]path, len(p.robot))
	dirs := [4]int{-p.w, 1, p.w, -1}
	index := make([]int, len(p.board)) // Zero marks unseen; indices are stored plus one.

	for r, start := range p.robot {
		index[start] = 1
		cells := []int{start}
		path := &paths[r]
		path.goal = -1

		for head := 0; head < len(cells); head++ {
			i := cells[head]

			if p.board[i] == 'S' {
				path.goal = head
			}

			path.next = append(path.next, [4]int{})

			for d, step := range dirs {
				j := i + step

				if p.board[j] == '#' {
					path.next[head][d] = head
					continue
				}

				if index[j] == 0 {
					index[j] = len(cells) + 1
					cells = append(cells, j)
				}

				path.next[head][d] = index[j] - 1
			}
		}

		for _, c := range cells {
			index[c] = 0
		}

		path.dist = make([]int, len(cells))
		for i := range path.dist {
			path.dist[i] = -1
		}

		path.dist[path.goal] = 0
		queue := []int{path.goal}

		for head := 0; head < len(queue); head++ {
			i := queue[head]

			for _, j := range path.next[i] {
				if path.dist[j] < 0 {
					path.dist[j] = path.dist[i] + 1
					queue = append(queue, j)
				}
			}
		}
	}

	return paths
}

type route struct {
	next []int
	dir  []byte
	dist []int
	goal int
}

func (p path) route() route {
	r := route{
		next: make([]int, len(p.next)),
		dir:  make([]byte, len(p.next)),
		dist: p.dist,
		goal: p.goal,
	}

	for i, moves := range p.next {
		for d, n := range moves {
			if p.dist[n] == p.dist[i]-1 {
				r.next[i], r.dir[i] = n, byte(d)
			}
		}
	}

	return r
}

// cell holds everything known about a pair of positions: the cached
// supersequence bound and, during search, the best move count to reach it.
// Keeping both side by side costs one cache miss per state instead of two.
// Both are stored plus one so that zero marks an unknown value.
type cell struct {
	hint, best uint16
}

// scs represents the shortest common supersequence of two routes.
type scs struct {
	a, b  int
	w     int
	left  route
	right route
	dist  []cell
}

func newSCS(a, b int, routes []route) *scs {
	left, right := routes[a], routes[b]
	w := len(right.next)

	return &scs{a, b, w, left, right, make([]cell, len(left.next)*w)}
}

// Passing the cache index keeps the hit path small enough to inline.
func (s *scs) cached(a, b, i int) int {
	if d := s.dist[i].hint; d != 0 {
		return int(d - 1)
	}

	return s.remaining(a, b)
}

// Each tree's unique route to its shelter must occur in the shared moves.
func (s *scs) remaining(a, b int) int {
	i := a*s.w + b
	if d := s.dist[i].hint; d != 0 {
		return int(d - 1)
	}

	var d int

	switch {
	case a == s.left.goal:
		d = s.right.dist[b]
	case b == s.right.goal:
		d = s.left.dist[a]
	case s.left.dir[a] == s.right.dir[b]:
		x, y := s.left.next[a], s.right.next[b]
		d = 1 + s.cached(x, y, x*s.w+y)
	default:
		x, y := s.left.next[a], s.right.next[b]
		d = 1 + min(s.cached(x, b, x*s.w+b), s.cached(a, y, a*s.w+y))
	}

	s.dist[i].hint = uint16(d + 1)
	return d
}

type pair struct {
	a, b int
	w    int
	dist []int32
}

type reverse struct {
	from int
	stay bool
}

func reverseMoves(paths []path) [][][4]reverse {
	tables := make([][][4]reverse, len(paths))

	for i, path := range paths {
		tables[i] = make([][4]reverse, len(path.next))

		for pos, moves := range path.next {
			for d := range 4 {
				from := moves[(d+2)%4]
				if from == pos {
					from = -1
				}

				tables[i][pos][d] = reverse{from, moves[d] == pos}
			}
		}
	}

	return tables
}

func dist(a, b int, paths []path, reverse [][][4]reverse, queue []int) (pair, []int) {
	left, right := &paths[a], &paths[b]
	width := len(right.next)

	dist := make([]int32, len(left.next)*width)
	for i := range dist {
		dist[i] = -1
	}

	goal := left.goal*width + right.goal
	dist[goal] = 0
	if cap(queue) < len(dist) {
		queue = make([]int, 0, len(dist))
	}
	queue = append(queue[:0], goal)
	// A predecessor can move in or stay against a wall; both staying is a self-loop.
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		x, y := i/width, i%width
		next := dist[i] + 1

		for d := range 4 {
			a, b := reverse[a][x][d], reverse[b][y][d]

			if a.from >= 0 {
				if b.from >= 0 {
					prev := a.from*width + b.from

					if dist[prev] < 0 {
						dist[prev] = next
						queue = append(queue, prev)
					}
				}

				if b.stay {
					prev := a.from*width + y

					if dist[prev] < 0 {
						dist[prev] = next
						queue = append(queue, prev)
					}
				}
			}

			if b.from >= 0 && a.stay {
				prev := x*width + b.from

				if dist[prev] < 0 {
					dist[prev] = next
					queue = append(queue, prev)
				}
			}
		}
	}

	return pair{a: a, b: b, w: width, dist: dist}, queue[:0]
}

type state[K any] struct {
	key         K
	moves, cost int
}

func (s state[K]) less(other state[K]) bool {
	if s.cost != other.cost {
		return s.cost < other.cost
	}

	return s.moves > other.moves
}

type queue[K any] []state[K]

func (q *queue[K]) push(s state[K]) {
	*q = append(*q, s)

	for i := len(*q) - 1; i > 0; {
		parent := (i - 1) / 2
		if !(*q)[i].less((*q)[parent]) {
			break
		}

		(*q)[i], (*q)[parent] = (*q)[parent], (*q)[i]
		i = parent
	}
}

func (q *queue[K]) pop() state[K] {
	s := (*q)[0]
	(*q)[0] = (*q)[len(*q)-1]
	*q = (*q)[:len(*q)-1]

	for i := 0; ; {
		a, b := 2*i+1, 2*i+2
		if a >= len(*q) {
			break
		}

		if b < len(*q) && (*q)[b].less((*q)[a]) {
			a = b
		}

		if !(*q)[a].less((*q)[i]) {
			break
		}

		(*q)[i], (*q)[a] = (*q)[a], (*q)[i]
		i = a
	}

	return s
}

// entry is a queued state; its cost is implied by its bucket.
type entry struct {
	key, moves int32
}

type buckets struct {
	base, min, size int
	items           [][]entry
	spare           [][]entry // drained buckets, recycled for higher costs
}

func (q *buckets) push(s state[int]) {
	i := s.cost - q.base

	for i >= len(q.items) {
		var bucket []entry

		if n := len(q.spare); n > 0 {
			bucket, q.spare = q.spare[n-1], q.spare[:n-1]
		}

		q.items = append(q.items, bucket)
	}

	if q.size == 0 || i < q.min {
		q.min = i
	}

	q.items[i] = append(q.items[i], entry{int32(s.key), int32(s.moves)})
	q.size++
}

func (q *buckets) pop() state[int] {
	for len(q.items[q.min]) == 0 {
		if bucket := q.items[q.min]; cap(bucket) > 0 {
			q.spare = append(q.spare, bucket)
			q.items[q.min] = nil
		}

		q.min++
	}

	bucket := q.items[q.min]
	e := bucket[len(bucket)-1]
	q.items[q.min] = bucket[:len(bucket)-1]
	q.size--

	return state[int]{key: int(e.key), moves: int(e.moves), cost: q.base + q.min}
}

// compact holds one robot's tree renumbered so that its route from the start
// (0) to its shelter (d) is 0..d; the other cells follow.
type compact struct {
	next [][4]int32
	to   []int32 // next cell towards the shelter
	dir  []byte  // move towards the shelter
	// dist []int32 // not exercized in the input
	d int
}

func renumber(p path) compact {
	n := len(p.next)
	perm := make([]int32, n)
	for i := range perm {
		perm[i] = -1
	}

	d := p.dist[0]
	c := compact{
		next: make([][4]int32, n),
		to:   make([]int32, n),
		dir:  make([]byte, n),
		// dist: make([]int32, n), // not exercized in the input
		d: d,
	}

	for i, k := 0, 0; ; k++ {
		perm[i] = int32(k)
		if i == p.goal {
			break
		}
		for _, j := range p.next[i] {
			if p.dist[j] == p.dist[i]-1 {
				i = j
				break
			}
		}
	}

	k := int32(d + 1)
	for i := range perm {
		if perm[i] < 0 {
			perm[i] = k
			k++
		}
	}

	for i, moves := range p.next {
		x := perm[i]
		// c.dist[x] = int32(p.dist[i]) // not exercized in the input
		for dd, j := range moves {
			y := perm[j]
			c.next[x][dd] = y
			if p.dist[j] == p.dist[i]-1 {
				c.to[x], c.dir[x] = y, byte(dd)
			}
		}
	}

	return c
}

type duo struct {
	l, r compact
	bw   int      // block width: r.d+1
	hb   []uint16 // on-route supersequence bounds
	rows [][]cell // lazily allocated, one per left cell
	w    int
}

func (s *duo) row(a int) []cell {
	row := s.rows[a]
	if row == nil {
		row = make([]cell, s.w)
		s.rows[a] = row
	}
	return row
}

func (s *duo) h(a, b int) int {
	if a <= s.l.d && b <= s.r.d {
		return int(s.hb[a*s.bw+b])
	}
	return s.slow(a, b)
}

func (s *duo) slow(a, b int) int {
	row := s.row(a)
	if v := row[b].hint; v != 0 {
		return int(v - 1)
	}

	var d int
	switch {
	// not exercized in the input:
	// case a == s.l.d:
	// 	d = int(s.r.dist[b])
	// case b == s.r.d:
	// 	d = int(s.l.dist[a])
	case s.l.dir[a] == s.r.dir[b]:
		d = 1 + s.h(int(s.l.to[a]), int(s.r.to[b]))
	default:
		d = 1 + min(s.h(int(s.l.to[a]), b), s.h(a, int(s.r.to[b])))
	}

	row[b].hint = uint16(d + 1)
	return d
}

func search(left, right path) int {
	s := &duo{l: renumber(left), r: renumber(right)}
	s.w = len(s.r.next)
	s.rows = make([][]cell, len(s.l.next))

	d0, d1 := s.l.d, s.r.d
	bw := d1 + 1
	s.bw = bw
	hb := make([]uint16, (d0+1)*bw)
	s.hb = hb

	last := hb[d0*bw:]
	for b := range last {
		last[b] = uint16(d1 - b)
	}

	rdir := s.r.dir[:d1]
	for a := d0 - 1; a >= 0; a-- {
		cur, nxt := hb[a*bw:(a+1)*bw], hb[(a+1)*bw:(a+2)*bw]
		cur[d1] = uint16(d0 - a)
		da := s.l.dir[a]
		for b := d1 - 1; b >= 0; b-- {
			v := nxt[b+1]
			if rdir[b] != da {
				v = min(nxt[b], cur[b+1])
			}
			cur[b] = v + 1
		}
	}

	width := s.w
	s.row(0)[0].best = 1

	initial := s.h(0, 0)
	q := buckets{base: initial, items: make([][]entry, 0, 64)}
	q.push(state[int]{cost: initial})

	for {
		cur := q.pop()
		a, b := cur.key/width, cur.key%width

		if int(s.rows[a][b].best) != cur.moves+1 {
			continue
		}

		if a == d0 && b == d1 {
			return cur.moves
		}

		for d := range 4 {
			x, y := int(s.l.next[a][d]), int(s.r.next[b][d])
			moves := cur.moves + 1

			c := &s.row(x)[y]
			if best := c.best; best != 0 && int(best) <= moves+1 {
				continue
			}
			c.best = uint16(moves + 1)

			q.push(state[int]{x*width + y, moves, moves + s.h(x, y)})
		}
	}
}

func all(paths []path) int {
	var routes []route

	if len(paths) == 2 {
		return search(paths[0], paths[1])
	}

	if len(paths) == 3 {
		routes = make([]route, len(paths))

		for i, path := range paths {
			routes[i] = path.route()
		}
	}

	pairs := make([]pair, 0, len(paths)*(len(paths)-1)/2)

	var revs [][][4]reverse
	if routes == nil {
		revs = reverseMoves(paths)
	}

	var bounds []*scs
	var scratch []int
	for a := range paths {
		for b := a + 1; b < len(paths); b++ {
			if routes != nil {
				bounds = append(bounds, newSCS(a, b, routes))
			} else {
				var p pair
				p, scratch = dist(a, b, paths, revs, scratch)
				pairs = append(pairs, p)
			}
		}
	}

	// Each robot's position is a fixed-width field of one 64-bit key.
	width := 0
	for i := range paths {
		width = max(width, bits.Len(uint(len(paths[i].next)-1)))
	}

	mask := uint64(1)<<width - 1

	heuristic := func(state uint64) int {
		best := 0
		// Each pair's exact remaining distance is a lower bound for all robots.
		for i := range pairs {
			pair := &pairs[i]
			a := state >> (pair.a * width) & mask
			b := state >> (pair.b * width) & mask
			best = max(best, int(pair.dist[int(a)*pair.w+int(b)]))
		}

		for _, bound := range bounds {
			a := state >> (bound.a * width) & mask
			b := state >> (bound.b * width) & mask
			best = max(best, bound.remaining(int(a), int(b)))
		}

		return best
	}

	open := make(queue[uint64], 1, 1024)
	open[0] = state[uint64]{cost: heuristic(0)}

	// Sixteen slots per robot cell, rounded up to a power of two.
	cells := 0
	for i := range paths {
		cells += len(paths[i].next)
	}

	best := newTable(uint(bits.Len(uint(16*cells - 1))))
	best.slot(0).set(0, 0)
	// best.n++ // not exercized in the input: the table never grows

	for {
		cur := open.pop()
		if int(best.slot(cur.key).moves) != cur.moves {
			continue
		}

		if cur.cost == cur.moves {
			// not exercized in the input:
			// done := true
			// for i := range paths {
			// 	if int(cur.key>>(i*width)&mask) != paths[i].goal {
			// 		done = false
			// 		break
			// 	}
			// }

			// if done {
			// 	return cur.moves
			// }

			return cur.moves
		}

		moves := cur.moves + 1

		for dir := range 4 {
			var next uint64

			for i := range paths {
				shift := i * width
				pos := cur.key >> shift & mask
				next |= uint64(paths[i].next[pos][dir]) << shift
			}

			s := best.slot(next)
			if s.key != 0 && int(s.moves) <= moves {
				continue
			}

			// not exercized in the input:
			// if s.key == 0 {
			// 	if best.n++; 2*best.n > len(best.slots) {
			// 		best.grow()
			// 		s = best.slot(next)
			// 	}
			// }

			s.set(next, moves)
			open.push(state[uint64]{key: next, moves: moves, cost: moves + heuristic(next)})
		}
	}
}

// slot keys are stored plus one so that zero marks an empty slot.
type slot struct {
	key   uint64
	moves int32
}

func (s *slot) set(key uint64, moves int) {
	s.key, s.moves = key+1, int32(moves)
}

// table is an open-addressing map from packed states to their best move count.
type table struct {
	slots []slot
	shift uint
	// n     int // not exercized in the input
}

func newTable(lg uint) *table {
	return &table{slots: make([]slot, 1<<lg), shift: 64 - lg}
}

// slot returns the slot holding key, or the empty slot where it belongs.
func (t *table) slot(key uint64) *slot {
	m := len(t.slots) - 1

	for i := int((key * 0x9e3779b97f4a7c15) >> t.shift); ; i = (i + 1) & m {
		if s := &t.slots[i]; s.key == key+1 || s.key == 0 {
			return s
		}
	}
}

// not exercized in the input:
// func (t *table) grow() {
// 	old := t.slots
//
// 	t.shift--
// 	t.slots = make([]slot, 2*len(old))
//
// 	for _, s := range old {
// 		if s.key != 0 {
// 			*t.slot(s.key - 1) = s
// 		}
// 	}
// }

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
