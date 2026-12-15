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
	"runtime"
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

// shortest computes the shortest path from the left door to the right door in room T after the requested expansions.
func shortest(w workshop, expansions uint) int64 {
	var cur [256]distances

	var wg sync.WaitGroup

	for _, name := range w.names {
		wg.Go(func() {
			cur[name] = mundane(w.rooms[name].mundane, w.width)
		})
	}

	wg.Wait()

	var paths [256]routes

	for _, name := range w.names {
		wg.Go(func() {
			paths[name] = findRoutes(w.rooms[name].recursive, w.width, &cur)
		})
	}
	wg.Wait()

	// Room T is already recursive before the requested expansions.
	var nxt [256]distances

	nworker := min(4, runtime.GOMAXPROCS(0))
	batchsz := max(1, (len(w.names)+nworker-1)/nworker)

	for range expansions {
		for i := 0; i < len(w.names); i += batchsz {
			batch := w.names[i:min(i+batchsz, len(w.names))]

			wg.Go(func() {
				for _, name := range batch {
					nxt[name] = paths[name].expand(&cur)
				}
			})
		}

		wg.Wait()
		cur = nxt
	}

	return paths['T'].expand(&cur)[left][right]
}

// mundane computes the distances between doors for a non-recursive room.
func mundane(grid []byte, n int) distances {
	doors := [4]int{n / 2, n/2*n + n - 1, (n-1)*n + n/2, n / 2 * n}

	var res distances

	dists := make([]int, n*n)
	queue := make([]int, 0, n*n)

	for dir, start := range doors {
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
			res[dir][other] = int64(dists[end])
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

// expand computes the distances between doors for the current room using the previous distances.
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

// The room graph is acyclic, and each tile has at most one group of connected doors.
func findRoutes(tiles []byte, n int, base *[256]distances) routes {
	var masks [256]uint8
	var seen [256]bool

	// Compute the door masks for each tile.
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
				masks[name] = group
			}
		}
	}

	// compute the routes between doors for each starting door
	doors := [4]int{n / 2, n/2*n + n - 1, (n-1)*n + n/2, n / 2 * n}

	var res routes

	parent := make([]int32, len(tiles))
	todo := make([]uint16, 0, len(tiles))

	for a, start := range doors {
		// init the routes for the current starting door
		for b := range 4 {
			if a != b {
				res[a][b].steps = -1
			}
		}

		for i := range parent {
			parent[i] = -1
		}

		// BFS search
		parent[start] = int32(start)
		todo = append(todo[:0], uint16(start))
		for head := 0; head < len(todo); head++ {
			i := int(todo[head])
			m := masks[tiles[i]]
			y := i / n
			x := i - y*n

			// Directions are written out: one mask load and one division per
			// tile, and a small contiguous body.
			if m&(1<<up) != 0 && y > 0 {
				todo = link(tiles, &masks, parent, todo, i, i-n, 1<<down)
			}
			if m&(1<<right) != 0 && x < n-1 {
				todo = link(tiles, &masks, parent, todo, i, i+1, 1<<left)
			}
			if m&(1<<down) != 0 && y < n-1 {
				todo = link(tiles, &masks, parent, todo, i, i+n, 1<<up)
			}
			if m&(1<<left) != 0 && x > 0 {
				todo = link(tiles, &masks, parent, todo, i, i-1, 1<<right)
			}
		}

		// trace back the path from each reachable door to the starting door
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

// link queues tile j from tile i if j opens back towards i and is unseen.
func link(tiles []byte, masks *[256]uint8, parent []int32, todo []uint16, i, j int, back uint8) []uint16 {
	if masks[tiles[j]]&back != 0 && parent[j] < 0 {
		parent[j] = int32(i)
		todo = append(todo, uint16(j))
	}
	return todo
}

func print(a int64) {
	var out []byte

	out = strconv.AppendInt(out, a, 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}
