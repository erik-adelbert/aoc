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

func shortest(w workshop, expansions uint) int64 {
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

	rebuild := true
	// Room T is already recursive before the requested expansions.
	for level := uint(0); ; level++ {
		if rebuild {
			for _, name := range w.names {
				wg.Go(func() {
					paths[name] = findRoutes(w.rooms[name].recursive, w.width, &cur)
				})
			}

			wg.Wait()
			rebuild = false
		}

		if level == expansions {
			return paths['T'].expand(&cur)[left][right]
		}

		var nxt [256]distances

		for i, name := range w.names {
			wg.Go(func() {
				res[i] = paths[name].expand(&cur)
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

// The room graph is assumed to be acyclic.
func findRoutes(tiles []byte, n int, base *[256]distances) routes {
	// A tile can be represented by one node when it has at most one
	// connected group containing multiple doors.
	var masks [256]uint8
	var seen [256]bool

	for _, name := range tiles {
		if seen[name] {
			continue
		}
		seen[name] = true

		d := base[name]
		for a := range 4 {

			var group uint8

			for b := range 4 {
				if d[a][b] >= 0 {
					group |= 1 << b
				}
			}

			if group&(group-1) != 0 {
				if masks[name] != 0 && masks[name] != group {
					return findRoutesByDoor(tiles, n, base)
				}
				masks[name] = group
			}
		}
	}

	doors := [4]int{n / 2, n/2*n + n - 1, (n-1)*n + n/2, n / 2 * n}

	var res routes

	parent := make([]int32, len(tiles))
	todo := make([]uint16, 0, len(tiles))

	steps := [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

	for a, start := range doors {
		for b := range 4 {
			if a != b {
				res[a][b].steps = -1
			}
		}

		for i := range parent {
			parent[i] = -1
		}

		parent[start] = int32(start)
		todo = append(todo[:0], uint16(start))
		for head := 0; head < len(todo); head++ {
			i := int(todo[head])
			x, y := i%n, i/n

			for dir, step := range steps {
				if masks[tiles[i]]&(1<<dir) == 0 {
					continue
				}

				nx, ny := x+step[0], y+step[1]
				if nx < 0 || nx >= n || ny < 0 || ny >= n {
					continue
				}

				j := ny*n + nx
				if masks[tiles[j]]&(1<<((dir+2)%4)) != 0 && parent[j] < 0 {
					parent[j] = int32(i)
					todo = append(todo, uint16(j))
				}
			}
		}

		startOpen := masks[tiles[start]]&(1<<a) != 0
		for b, end := range doors {
			if a == b || !startOpen || parent[end] < 0 || masks[tiles[end]]&(1<<b) == 0 {
				continue
			}

			path := &res[a][b]
			path.steps = 0

			i, to := end, b
			for i != start {
				j := int(parent[i])
				from := 0

				switch j {
				case i - n:
					from = up
				case i + 1:
					from = right
				case i + n:
					from = down
				case i - 1:
					from = left
				}

				path.hops = append(path.hops, hop{tiles[i], byte(from), byte(to)})
				path.steps++

				i, to = j, (from+2)%4
			}
			path.hops = append(path.hops, hop{tiles[i], byte(a), byte(to)})
		}
	}

	return res
}

// Each connected set of a child room's doors is represented by a component node.
func findRoutesByDoor(tiles []byte, n int, base *[256]distances) routes {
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

	return res
}

func print(a int64) {
	var out []byte

	out = strconv.AppendInt(out, a, 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
