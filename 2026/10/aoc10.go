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
	"encoding/binary"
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

func solve(input []byte) (int, int) {
	mazes := bytes.Split(bytes.Trim(input, "\n"), []byte{'\n', '\n'})
	res := make([][2]int, len(mazes))

	var wg sync.WaitGroup

	last := len(mazes) - 1

	// parallelize solving all but the last maze
	for i, maze := range mazes[:last] {
		board := parse(maze)

		wg.Go(func() {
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

	lines := bytes.Split(bytes.Trim(input, "\n"), []byte{'\n'})
	width := len(lines[0])

	stride := width + 2

	board := make([]byte, stride*(len(lines)+2))
	for i := range board {
		board[i] = '#'
	}

	robots := make([]int, 0, bufsz)

	for y, line := range lines {
		for x, char := range line {
			i := (y+1)*stride + x + 1

			if char == '@' {
				robots = append(robots, i)
			}

			board[i] = char
		}
	}

	return puzzle{board: board, robot: robots, w: stride}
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

		for _, cell := range cells {
			index[cell] = 0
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

func (p path) route() (route, bool) {
	r := route{
		next: make([]int, len(p.next)),
		dir:  make([]byte, len(p.next)),
		dist: p.dist,
		goal: p.goal,
	}

	edges := 0
	for i, moves := range p.next {
		for d, n := range moves {
			if n != i {
				edges++
			}

			if p.dist[n] == p.dist[i]-1 {
				r.next[i], r.dir[i] = n, byte(d)
			}
		}
	}

	return r, edges == 2*(len(p.next)-1)
}

// scs represents the shortest common supersequence of two routes.
type scs struct {
	a, b  int
	w     int
	left  route
	right route
	dist  []int32
}

func newSCS(a, b int, routes []route) scs {
	left, right := routes[a], routes[b]
	w := len(right.next)

	return scs{a, b, w, left, right, make([]int32, len(left.next)*w)}
}

// Each tree's unique route to its shelter must occur in the shared moves.
func (s *scs) remaining(a, b int) int {
	i := a*s.w + b
	if s.dist[i] != 0 {
		return int(s.dist[i] - 1)
	}

	var d int

	switch {
	case a == s.left.goal:
		d = s.right.dist[b]
	case b == s.right.goal:
		d = s.left.dist[a]
	case s.left.dir[a] == s.right.dir[b]:
		d = 1 + s.remaining(s.left.next[a], s.right.next[b])
	default:
		d = 1 + min(s.remaining(s.left.next[a], b), s.remaining(a, s.right.next[b]))
	}

	s.dist[i] = int32(d + 1)
	return d
}

type pair struct {
	a, b int
	w    int
	dist []int32
}

func dist(a, b int, paths []path) pair {
	left, right := &paths[a], &paths[b]
	width := len(right.next)

	dist := make([]int32, len(left.next)*width)
	for i := range dist {
		dist[i] = -1
	}

	goal := left.goal*width + right.goal
	dist[goal] = 0
	queue := make([]int, 1, len(dist))
	queue[0] = goal
	// A predecessor can move in or stay against a wall; both staying is a self-loop.
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		x, y := i/width, i%width
		nextDist := dist[i] + 1

		for d := range 4 {
			a, b := left.next[x][(d+2)%4], right.next[y][(d+2)%4]
			if a != x {
				if b != y {
					prev := a*width + b
					if dist[prev] < 0 {
						dist[prev] = nextDist
						queue = append(queue, prev)
					}
				}
				if right.next[y][d] == y {
					prev := a*width + y
					if dist[prev] < 0 {
						dist[prev] = nextDist
						queue = append(queue, prev)
					}
				}
			}
			if b != y && left.next[x][d] == x {
				prev := x*width + b
				if dist[prev] < 0 {
					dist[prev] = nextDist
					queue = append(queue, prev)
				}
			}
		}
	}

	return pair{a: a, b: b, w: width, dist: dist}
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

type buckets struct {
	base, min, size int
	items           [][]state[int]
	heap            queue[int]
	fallback        bool
}

func (q *buckets) push(s state[int]) {
	if q.fallback {
		q.heap.push(s)
		return
	}

	i := s.cost - q.base

	if i < 0 || i >= 1024 {
		// Avoid allocating a large sparse bucket array.
		q.fallback = true

		for _, bucket := range q.items {
			for _, item := range bucket {
				q.heap.push(item)
			}
		}

		q.items = nil
		q.heap.push(s)

		return
	}

	if i >= len(q.items) {
		q.items = append(q.items, make([][]state[int], i+1-len(q.items))...)
	}

	if q.size == 0 || i < q.min {
		q.min = i
	}

	q.items[i] = append(q.items[i], s)
	q.size++
}

func (q *buckets) pop() state[int] {
	if q.fallback {
		return q.heap.pop()
	}

	for len(q.items[q.min]) == 0 {
		q.min++
	}

	bucket := q.items[q.min]
	s := bucket[len(bucket)-1]
	q.items[q.min] = bucket[:len(bucket)-1]
	q.size--

	return s
}

func search(left, right path, hint *scs) int {
	mincmd := func(a, b int) int {
		if hint != nil {
			return hint.remaining(a, b)
		}
		return max(left.dist[a], right.dist[b])
	}

	width := len(left.next)

	// Pair positions share a flat index; zero marks an unseen state.
	best := make([]int, width*len(right.next))
	best[0] = 1

	initial := mincmd(0, 0)

	q := buckets{base: initial}
	q.push(state[int]{cost: initial})

	for {
		cur := q.pop()

		if best[cur.key] != cur.moves+1 {
			continue
		}

		a, b := cur.key%width, cur.key/width
		if a == left.goal && b == right.goal {
			return cur.moves
		}

		for d := range 4 {
			x, y := left.next[a][d], right.next[b][d]

			id, moves := x+y*width, cur.moves+1

			if best[id] != 0 && int(best[id]) <= moves+1 {
				continue
			}

			best[id] = moves + 1

			q.push(state[int]{id, moves, moves + mincmd(x, y)})
		}
	}
}

func all(paths []path) int {
	var routes []route

	if len(paths) == 2 || len(paths) == 3 {
		routes = make([]route, len(paths))

		for i, path := range paths {
			var tree bool

			routes[i], tree = path.route()

			if !tree {
				routes = nil
				break
			}
		}
	}

	if len(paths) == 2 {

		if routes != nil {
			hint := newSCS(0, 1, routes)
			return search(paths[0], paths[1], &hint)
		}

		return search(paths[0], paths[1], nil)
	}

	pairs := make([]pair, 0, len(paths)*(len(paths)-1)/2)

	var bounds []scs
	for a := range paths {
		for b := a + 1; b < len(paths); b++ {
			if routes != nil {
				bounds = append(bounds, newSCS(a, b, routes))
			} else {
				pairs = append(pairs, dist(a, b, paths))
			}
		}
	}

	heuristic := func(state []byte) int {
		best := 0
		for i, path := range paths {
			pos := binary.LittleEndian.Uint32(state[4*i : 4*i+4])
			best = max(best, path.dist[pos])
		}

		// Each pair's exact remaining distance is a lower bound for all robots.
		for _, pair := range pairs {
			a := binary.LittleEndian.Uint32(state[4*pair.a : 4*pair.a+4])
			b := binary.LittleEndian.Uint32(state[4*pair.b : 4*pair.b+4])
			d := pair.dist[int(a)*pair.w+int(b)]
			if d < 0 {
				return -1
			}
			best = max(best, int(d))
		}

		for i := range bounds {
			bound := &bounds[i]
			a := binary.LittleEndian.Uint32(state[4*bound.a : 4*bound.a+4])
			b := binary.LittleEndian.Uint32(state[4*bound.b : 4*bound.b+4])
			best = max(best, bound.remaining(int(a), int(b)))
		}
		return best
	}

	next := make([]byte, 4*len(paths))
	start := string(next)
	h := heuristic(next)

	open := queue[string]{{key: start, cost: h}}
	best := map[string]int{start: 0}

	for {
		cur := open.pop()
		if best[cur.key] != cur.moves {
			continue
		}

		if cur.cost == cur.moves {
			return cur.moves
		}

		for dir := range 4 {
			copy(next, cur.key)

			for i, path := range paths {
				pos := binary.LittleEndian.Uint32(next[4*i : 4*i+4])
				binary.LittleEndian.PutUint32(next[4*i:4*i+4], uint32(path.next[pos][dir]))
			}

			moves := cur.moves + 1

			if old, ok := best[string(next)]; ok && old <= moves {
				continue
			}

			h := heuristic(next)
			if h < 0 {
				continue
			}

			key := string(next)
			best[key] = moves
			open.push(state[string]{key: key, moves: moves, cost: moves + h})
		}
	}
}

func print(a, b int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(b), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
