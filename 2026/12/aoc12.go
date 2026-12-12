// aoc12.go --
// advent of code 2026 day 12
//
// https://adventofcode.com/2026/day/12
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-12: initial commit

package main

import (
	"bytes"
	"container/heap"
	"io"
	"os"
	"strconv"
	"sync"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	print(solve(in))
}

const (
	up = iota
	right
	down
	left
)

type room struct {
	recursive []byte
	mundane   []byte
}

type workshop struct {
	width int
	names []byte
	rooms [256]room
}

type distances [4][4]int64

func solve(input []byte) int64 {
	return shortest(parse(input), 8)
}

func parse(input []byte) workshop {
	var w workshop

	fields := bytes.Fields(input)

	for i := 0; i < len(fields); {
		name := fields[i+1][1]
		n := len(fields[i+2])

		w.width = n

		r := room{
			recursive: make([]byte, 0, n*n),
			mundane:   make([]byte, 0, n*n),
		}

		for _, line := range fields[i+2 : i+2+n] {
			r.recursive = append(r.recursive, line...)
		}

		for _, line := range fields[i+2+n : i+2+2*n] {
			r.mundane = append(r.mundane, line...)
		}

		w.names = append(w.names, name)
		w.rooms[name] = r
		i += 2 + 2*n
	}

	return w
}

func shortest(w workshop, expansions int) int64 {
	var cur [256]distances

	res := make([]distances, len(w.names))

	var wg sync.WaitGroup

	for i, name := range w.names {
		wg.Go(func() {
			res[i] = mundane(w.rooms[name].mundane, w.width)
		})
	}

	wg.Wait()

	for i, name := range w.names {
		cur[name] = res[i]
	}

	var paths [256]routes
	var cached [256]bool

	rebuild := true
	// Room T is already recursive before the requested expansions.
	for level := range expansions + 1 {
		if rebuild {
			for _, name := range w.names {
				wg.Go(func() {
					paths[name], cached[name] = findRoutes(w.rooms[name].recursive, w.width, &cur)
				})
			}
			wg.Wait()
			rebuild = false
		}

		if level == expansions {
			if cached['T'] {
				return paths['T'].expand(&cur)[left][right]
			}

			return expand(w.rooms['T'].recursive, w.width, &cur)[left][right]
		}

		var nxt [256]distances

		for i, name := range w.names {
			wg.Go(func() {
				if cached[name] {
					res[i] = paths[name].expand(&cur)
				} else {
					res[i] = expand(w.rooms[name].recursive, w.width, &cur)
				}
			})
		}

		wg.Wait()

		for i, name := range w.names {
			nxt[name] = res[i]

			for a := range 4 {
				for b := range 4 {
					if (cur[name][a][b] >= 0) != (nxt[name][a][b] >= 0) {
						rebuild = true
					}
				}
			}
		}

		cur = nxt
	}

	panic("unreachable")
}

func mundane(grid []byte, n int) distances {
	doors := [4]int{n / 2, n/2*n + n - 1, (n-1)*n + n/2, n / 2 * n}

	var res distances

	dists := make([]int, n*n)
	queue := make([]int, 0, n*n)

	for direction, start := range doors {
		for i := range dists {
			dists[i] = -1
		}

		dists[start] = 0
		queue = append(queue[:0], start)

		for head := 0; head < len(queue); head++ {
			i := queue[head]
			x, y := i%n, i/n

			for _, step := range [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
				nx, ny := x+step[0], y+step[1]
				if nx < 0 || nx >= n || ny < 0 || ny >= n {
					continue
				}

				j := ny*n + nx
				if grid[j] == '.' && dists[j] < 0 {
					dists[j] = dists[i] + 1
					queue = append(queue, j)
				}
			}
		}

		for other, end := range doors {
			res[direction][other] = int64(dists[end])
		}
	}

	return res
}

type hop struct {
	room, from, to byte
}

type route struct {
	steps int64
	hops  []hop
}

type routes [4][4]route

func (r routes) expand(prev *[256]distances) distances {
	var res distances

	for a := range 4 {
		for b := range 4 {
			path := r[a][b]
			res[a][b] = path.steps

			if path.steps < 0 {
				continue
			}

			for _, h := range path.hops {
				res[a][b] += prev[h.room][h.from][h.to]
			}
		}
	}

	return res
}

// Each connected set of a child room's doors is represented by a component node.
// The resulting graph is assumed to be acyclic.
func findRoutes(tiles []byte, n int, base *[256]distances) (routes, bool) {
	ndoor := 4 * n * n

	graph := make([][4]uint16, 2*ndoor)
	degree := make([]uint8, len(graph))

	connect := func(a, b int) {
		graph[a][degree[a]] = uint16(b)
		graph[b][degree[b]] = uint16(a)

		degree[a]++
		degree[b]++
	}

	node := func(x, y, direction int) int {
		return (y*n+x)*4 + direction
	}

	for y := range n {
		for x := range n {
			tile := y*n + x
			d := base[tiles[tile]]

			for a := range 4 {
				group := a

				for b := range a {
					if d[a][b] >= 0 {
						group = b
						break
					}
				}

				connect(tile*4+a, ndoor+tile*4+group)
			}

			if x > 0 {
				connect(node(x-1, y, right), node(x, y, left))
			}

			if y > 0 {
				connect(node(x, y-1, down), node(x, y, up))
			}
		}
	}

	doors := [4]int{
		node(n/2, 0, up),
		node(n-1, n/2, right),
		node(n/2, n-1, down),
		node(0, n/2, left),
	}

	var res routes

	parent := make([]int32, len(graph))
	todo := make([]uint16, 0, len(graph))

	for a, start := range doors {
		for i := range parent {
			parent[i] = -1
		}

		parent[start] = int32(start)
		todo = append(todo[:0], uint16(start))

		for head := 0; head < len(todo); head++ {
			i := int(todo[head])

			for _, neighbor := range graph[i][:degree[i]] {
				j := int(neighbor)

				if parent[j] < 0 {
					parent[j] = int32(i)
					todo = append(todo, uint16(j))
				}
			}
		}

		for b, end := range doors {
			if parent[end] < 0 {
				res[a][b].steps = -1
				continue
			}

			path := &res[a][b]
			for i := end; i != start; {
				j := int(parent[i])
				if j < ndoor {
					path.steps++
					i = j
				} else {
					j = int(parent[j])

					h := hop{tiles[i/4], byte(i % 4), byte(j % 4)}
					path.hops = append(path.hops, h)

					i = j
				}
			}
		}
	}

	return res, true
}

type edge struct {
	to   int
	cost int64
}

type item struct {
	node int
	dist int64
}

type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

// Large room graphs use this fallback when their indices do not fit in uint16.
func expand(tiles []byte, n int, previous *[256]distances) distances {
	graph := make([][]edge, 4*n*n)

	node := func(x, y, direction int) int {
		return (y*n+x)*4 + direction
	}

	connect := func(a, b int, cost int64) {
		graph[a] = append(graph[a], edge{b, cost})
		graph[b] = append(graph[b], edge{a, cost})
	}

	for y := range n {
		for x := range n {
			d := previous[tiles[y*n+x]]

			for a := range 4 {
				for b := a + 1; b < 4; b++ {
					if d[a][b] >= 0 {
						connect(node(x, y, a), node(x, y, b), d[a][b])
					}
				}
			}

			if x > 0 {
				connect(node(x-1, y, right), node(x, y, left), 1)
			}

			if y > 0 {
				connect(node(x, y-1, down), node(x, y, up), 1)
			}
		}
	}

	doors := [4]int{
		node(n/2, 0, up),
		node(n-1, n/2, right),
		node(n/2, n-1, down),
		node(0, n/2, left),
	}

	var res distances
	for dir, start := range doors {
		d := dijkstra(graph, start)

		for other, end := range doors {
			res[dir][other] = d[end]
		}
	}

	return res
}

func dijkstra(graph [][]edge, start int) []int64 {
	dists := make([]int64, len(graph))
	for i := range dists {
		dists[i] = -1
	}

	dists[start] = 0

	q := queue{{start, 0}}
	for q.Len() > 0 {
		cur := heap.Pop(&q).(item)

		if cur.dist != dists[cur.node] {
			continue
		}

		for _, e := range graph[cur.node] {
			nxt := cur.dist + e.cost

			if dists[e.to] < 0 || nxt < dists[e.to] {
				dists[e.to] = nxt
				heap.Push(&q, item{e.to, nxt})
			}
		}
	}

	return dists
}

func print(a int64) {
	var out []byte

	out = strconv.AppendInt(out, a, 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
