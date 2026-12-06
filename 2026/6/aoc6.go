// aoc6.go --
// advent of code 2026 day 6
//
// https://adventofcode.com/2026/day/6
// https://github.com/erik-adelbert/aoc
//
// (ɔ) Erik Adelbert - erik_AT_adelbert_DOT_fr
// -------------------------------------------
// 2026-12-6: initial commit

package main

import (
	"bytes"
	"io"
	"os"
	"slices"
	"strconv"
)

func main() {
	in, _ := io.ReadAll(os.Stdin)

	anchors := [3]point{{47, 30}, {29, 59}, {56, 35}}

	// part1 o & part2 coordinates
	o, p := solve(in, 2026, anchors)
	print(o, p.x, p.y)
}

type point struct {
	x, y int
}

func solve(input []byte, target int, anchors [3]point) (int, point) {
	const gridsz = 2048 // initial grid size, will grow if needed

	type node struct {
		neighs [4]int
		n      int
	}

	grid := make([]node, gridsz)
	for line := range bytes.FieldsSeq(input) {
		left, right, _ := bytes.Cut(line, []byte("-"))

		from := atoi(left)
		for raw := range bytes.SplitSeq(right, []byte(",")) {
			to := atoi(raw)

			if n := max(from, to) + 1; n > len(grid) {
				grid = append(grid, make([]node, n-len(grid))...)
			}

			exist := slices.Contains(grid[from].neighs[:grid[from].n], to)

			if !exist {
				grid[from].neighs[grid[from].n] = to
				grid[from].n++
				grid[to].neighs[grid[to].n] = from
				grid[to].n++
			}
		}
	}

	var corners []int

	center := 0
	for id, node := range grid {
		if node.n == 2 {
			corners = append(corners, id)
		}
	}

	queue := make([]int, 0, len(grid))
	bfs := func(c int) []int {
		dist := make([]int, len(grid))
		for i := range dist {
			dist[i] = -1
		}

		dist[c] = 0
		queue = append(queue[:0], c)

		for i := 0; i < len(queue); i++ {
			node := queue[i]

			for _, nxt := range grid[node].neighs[:grid[node].n] {
				if dist[nxt] == -1 {
					dist[nxt] = dist[node] + 1
					queue = append(queue, nxt)
				}
			}
		}

		return dist
	}

	// distances from two adj corners determine grid coordinates.
	d0 := bfs(corners[0])

	adj := 1
	for i := 2; i < len(corners); i++ {
		if d0[corners[i]] < d0[corners[adj]] {
			adj = i
		}
	}

	side := d0[corners[adj]]
	d1 := bfs(corners[adj])

	// in an odd square grid, only the center is side steps from both corners.
	for id, node := range grid {
		if node.n != 0 && d0[id] == side && d1[id] == side {
			center = id
			break
		}
	}

	pos := func(node int) point {
		a, b := d0[node], d1[node]
		return point{(a - b + side) / 2, (a + b - side) / 2}
	}

	// express the target relative to the two anchor vectors, then apply those
	// same coefficients to the vectors in the desired orientation.
	base, p2, p3, p := pos(1), pos(2), pos(3), pos(target)

	u := point{p2.x - base.x, p2.y - base.y}
	v := point{p3.x - base.x, p3.y - base.y}
	w := point{p.x - base.x, p.y - base.y}

	Δ := u.x*v.y - u.y*v.x

	a := w.x*v.y - w.y*v.x
	b := u.x*w.y - u.y*w.x

	acs := &anchors

	return center, point{
		acs[0].x + (a*(acs[1].x-acs[0].x)+b*(acs[2].x-acs[0].x))/Δ,
		acs[0].y + (a*(acs[1].y-acs[0].y)+b*(acs[2].y-acs[0].y))/Δ,
	}
}

func print(a, x, y int) {
	var out []byte

	out = strconv.AppendInt(out, int64(a), 10)
	out = append(out, ' ')
	out = strconv.AppendInt(out, int64(x), 10)
	out = append(out, ',')
	out = strconv.AppendInt(out, int64(y), 10)
	out = append(out, '\n')

	os.Stdout.Write(out)
}

// strconv.Atoi modified core loop
// s is ^\d+.*$
func atoi(s []byte) (n int) {
	for i := range s {
		n = 10*n + int(s[i]-'0')
	}

	return
}
