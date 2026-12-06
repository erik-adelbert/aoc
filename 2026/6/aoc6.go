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
	"io"
	"os"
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

	type node struct {
		neighs [4]int
		n      int
	}

	const maxid = 2048

	// parse the input into the grid adjacency list
	grid := make([]node, maxid)
	for i := 0; i < len(input); {
		if input[i] <= ' ' {
			i++
			continue
		}

		from := 0
		for i < len(input) && input[i] != '-' {
			from = from*10 + int(input[i]-'0')
			i++
		}
		i++

		for {
			to := 0
			for i < len(input) && '0' <= input[i] && input[i] <= '9' {
				to = to*10 + int(input[i]-'0')
				i++
			}

			// if n := max(from, to) + 1; n > len(grid) { // expand
			// 	grid = append(grid, make([]node, n-len(grid))...)
			// }

			// add the edge to the adjacency list if it doesn't already exist
			a, b := &grid[from], &grid[to]
			// exist := slices.Contains(a.neighs[:a.n], to) // dedup

			// if !exist {
			a.neighs[a.n] = to
			a.n++

			b.neighs[b.n] = from
			b.n++
			// }

			if i == len(input) || input[i] != ',' {
				break
			}
			i++
		}
	}

	corner := 0
	for id, node := range grid {
		if node.n == 2 {
			corner = id
			break
		}
	}

	seen := make([]bool, len(grid))
	layout := make([]int, 0, len(grid))

	cur := corner
	seen[cur] = true
	layout = append(layout, cur)

	// follow the boundary to an adjacent corner to establish the first row
	for {
		for _, nxt := range grid[cur].neighs[:grid[cur].n] {
			if !seen[nxt] && grid[nxt].n <= 3 {
				cur = nxt
				break
			}
		}

		seen[cur] = true
		layout = append(layout, cur)

		if grid[cur].n == 2 {
			break
		}
	}

	side := len(layout)
	for len(layout) < side*side {
		above := layout[len(layout)-side]

		for _, nxt := range grid[above].neighs[:grid[above].n] {
			if !seen[nxt] {
				seen[nxt] = true
				layout = append(layout, nxt)
				break
			}
		}
	}

	center := layout[(side/2)*side+side/2]
	var base, p2, p3, p point

	for i, id := range layout {
		pos := point{i % side, i / side}

		switch id {
		case 1:
			base = pos
		case 2:
			p2 = pos
		case 3:
			p3 = pos
		case target:
			p = pos
		}
	}

	// express the target relative to the two anchor vectors, then apply those
	// same coefficients to the vectors in the desired orientation.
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
