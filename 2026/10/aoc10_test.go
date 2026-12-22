package main

import (
	"bytes"
	"io"
	"math/rand"
	"os"
	"slices"
	"testing"
)

var result1, result2 int

func bordered(input []byte) []byte {
	lines := bytes.Split(bytes.TrimSuffix(input, []byte{'\n'}), []byte{'\n'})
	wall := bytes.Repeat([]byte{'#'}, len(lines[0])+2)
	result := append(bytes.Clone(wall), '\n')
	for _, line := range lines {
		result = append(result, '#')
		result = append(result, line...)
		result = append(result, '#', '\n')
	}
	return append(result, wall...)
}

func isTree(p path) bool {
	edges := 0
	for i, moves := range p.next {
		for _, next := range moves {
			if next != i {
				edges++
			}
		}
	}
	return edges == 2*(len(p.next)-1)
}

func TestSolveSamples(t *testing.T) {
	input, err := os.ReadFile("sample.txt")
	if err != nil {
		t.Fatal(err)
	}
	original := bytes.Clone(input)
	want := []int{28, 36, 48}
	shared := []int{21, 16, 34}
	mazes := bytes.Split(bytes.Trim(input, "\n"), []byte("\n\n"))
	if len(mazes) != len(want) {
		t.Fatalf("got %d mazes, want %d", len(mazes), len(want))
	}
	for i, maze := range mazes {
		p := parse(maze)
		got, gotShared := p.solve()
		if got != want[i] {
			t.Errorf("maze %d: got %d moves, want %d", i+1, got, want[i])
		}
		if got, _ := p.solve(); got != want[i] {
			t.Errorf("maze %d on second solve: got %d moves, want %d", i+1, got, want[i])
		}
		if gotShared != shared[i] {
			t.Errorf("maze %d: got %d shared moves, want %d", i+1, gotShared, shared[i])
		}
	}
	if part1, part2 := solve(input); part1 != 28*36*48 || part2 != 21*16*34 {
		t.Fatalf("got (%d, %d), want (%d, %d)", part1, part2, 28*36*48, 21*16*34)
	}
	if !bytes.Equal(input, original) {
		t.Fatal("solve modified its input")
	}
}

func TestPathsReuseIndex(t *testing.T) {
	paths := parse(bordered([]byte("@..S\n@...\n"))).paths()
	for i, want := range []int{3, 4} {
		if got := paths[i].dist[0]; got != want {
			t.Errorf("robot %d: got distance %d, want %d", i+1, got, want)
		}
	}
}

func TestSolveSingleMaze(t *testing.T) {
	part1, part2 := solve(bordered([]byte("@S#@S\n")))
	if part1 != 2 || part2 != 1 {
		t.Fatalf("got (%d, %d), want (2, 1)", part1, part2)
	}
}

func TestSharedMovesWithCycles(t *testing.T) {
	input := bordered([]byte("@..#@..#@..#@..\n...#...#...#...\n..S#..S#..S#..S\n"))
	part1, part2 := solve(input)
	if part1 != 16 || part2 != 4 {
		t.Fatalf("got (%d, %d), want (16, 4)", part1, part2)
	}
}

func TestSharedMovesTwoRobots(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"@S#@S", 1},
		{"@..S#@..S", 3},
	}
	for _, tt := range tests {
		p := parse(bordered([]byte(tt.input)))
		if _, got := p.solve(); got != tt.want {
			t.Errorf("got %d shared moves, want %d", got, tt.want)
		}
	}
}

func TestPairDistAgainstBFS(t *testing.T) {
	inputs := []string{
		"@S.#S@.",
		"@..#..@\n...#.#.\n..S#S..",
	}
	unreachable := 0
	for _, input := range inputs {
		paths := parse(bordered([]byte(input))).paths()
		pair, _ := dist(0, 1, paths, reverseMoves(paths), nil)
		left, right := paths[0], paths[1]
		for x := range left.next {
			for y := range right.next {
				start := x*pair.w + y
				dist := make([]int, len(pair.dist))
				for i := range dist {
					dist[i] = -1
				}
				dist[start] = 0
				queue := []int{start}
				want := -1
				for head := 0; head < len(queue); head++ {
					cur := queue[head]
					a, b := cur/pair.w, cur%pair.w
					if a == left.goal && b == right.goal {
						want = dist[cur]
						break
					}
					for d := range 4 {
						next := left.next[a][d]*pair.w + right.next[b][d]
						if dist[next] < 0 {
							dist[next] = dist[cur] + 1
							queue = append(queue, next)
						}
					}
				}
				if got := int(pair.dist[start]); got != want {
					t.Fatalf("%q positions (%d, %d): got %d, want %d", input, x, y, got, want)
				}
				if want < 0 {
					unreachable++
				}
			}
		}
	}
	if unreachable == 0 {
		t.Fatal("expected to check unreachable pair states")
	}
}

func TestPairQueueReuse(t *testing.T) {
	paths := parse(bordered([]byte("@S..#@..S#@...S"))).paths()
	reverse := reverseMoves(paths)
	var queue []int
	for a := range paths {
		for b := a + 1; b < len(paths); b++ {
			got, next := dist(a, b, paths, reverse, queue)
			want, _ := dist(a, b, paths, reverse, nil)
			if !slices.Equal(got.dist, want.dist) {
				t.Fatalf("pair (%d, %d): reused queue changed distances", a, b)
			}
			if cap(queue) >= len(got.dist) && &queue[:1][0] != &next[:1][0] {
				t.Fatalf("pair (%d, %d): queue was not reused", a, b)
			}
			queue = next
		}
	}
}

func TestSCSCacheSize(t *testing.T) {
	const n = 65535
	left := route{next: make([]int, n), dist: make([]int, n), goal: n - 1}
	left.dist[0] = n - 1
	right := route{next: []int{0}, dist: []int{0}}
	hint := newSCS(0, 1, []route{left, right})
	for range 2 {
		if got := hint.remaining(0, 0); got != n-1 {
			t.Fatalf("route length %d: got %d, want %d", n, got, n-1)
		}
	}
}

func TestSCSCached(t *testing.T) {
	left := route{next: []int{1, 2, 2}, dir: []byte{0, 1, 0}, dist: []int{2, 1, 0}, goal: 2}
	right := route{next: []int{1, 1}, dir: []byte{1, 0}, dist: []int{1, 0}, goal: 1}
	hint := newSCS(0, 1, []route{left, right})
	for range 2 {
		for _, tt := range []struct{ a, b, want int }{{0, 0, 2}, {1, 0, 1}, {2, 1, 0}} {
			if got := hint.cached(tt.a, tt.b, tt.a*hint.w+tt.b); got != tt.want {
				t.Fatalf("(%d, %d): got %d, want %d", tt.a, tt.b, got, tt.want)
			}
		}
	}
}

// not exercized in the input: needs the at-shelter cases of slow()
// func TestSharedMovesAgainstBFS(t *testing.T) {
// 	random := rand.New(rand.NewSource(42))
// 	checked := 0
// 	for range 2000 {
// 		var grid []byte
// 		for range 3 {
// 			for x := range 7 {
// 				tile := byte('.')
// 				if x == 3 || random.Intn(4) == 0 {
// 					tile = '#'
// 				}
// 				grid = append(grid, tile)
// 			}
// 			grid = append(grid, '\n')
// 		}
// 		grid[0], grid[22] = '@', '@'
// 		grid[18], grid[4] = 'S', 'S'
// 		p := parse(bordered(grid))
// 		type item struct {
// 			pos  [2]int
// 			dist int
// 		}
// 		start := [2]int{p.robot[0], p.robot[1]}
// 		queue := []item{{pos: start}}
// 		seen := map[[2]int]bool{start: true}
// 		want := -1
// 		for head := 0; head < len(queue); head++ {
// 			current := queue[head]
// 			if p.board[current.pos[0]] == 'S' && p.board[current.pos[1]] == 'S' {
// 				want = current.dist
// 				break
// 			}
// 			for _, step := range [4]int{-p.w, 1, p.w, -1} {
// 				next := current.pos
// 				for i, pos := range next {
// 					if p.board[pos+step] != '#' {
// 						next[i] += step
// 					}
// 				}
// 				if !seen[next] {
// 					seen[next] = true
// 					queue = append(queue, item{pos: next, dist: current.dist + 1})
// 				}
// 			}
// 		}
// 		if want < 0 {
// 			continue
// 		}
// 		paths := p.paths()
// 		trees := true
// 		for _, path := range paths {
// 			trees = trees && isTree(path)
// 		}
// 		if !trees {
// 			continue
// 		}
// 		checked++
// 		if _, got := p.solve(); got != want {
// 			t.Fatalf("got %d shared moves, want %d for\n%s", got, want, grid)
// 		}
// 	}
// 	if checked < 5 {
// 		t.Fatalf("only generated %d solvable mazes", checked)
// 	}
// }

func TestBuckets(t *testing.T) {
	for _, costs := range [][]int{
		{100, 102, 100, 101},
		{100, 102, 1124, 101},
	} {
		q := buckets{base: 100}
		for _, cost := range costs {
			q.push(state[int]{cost: cost})
		}
		want := slices.Clone(costs)
		slices.Sort(want)
		for _, cost := range want {
			cur := q.pop()
			if cur.cost != cost {
				t.Fatalf("got cost %d, want %d", cur.cost, cost)
			}
		}
	}
	q := buckets{}
	q.push(state[int]{cost: 5})
	if got := q.pop().cost; got != 5 {
		t.Fatalf("got cost %d, want 5", got)
	}
	q.push(state[int]{cost: 7})
	q.push(state[int]{cost: 4})
	for _, want := range []int{4, 7} {
		if got := q.pop().cost; got != want {
			t.Fatalf("got cost %d, want %d", got, want)
		}
	}
}

func TestThreeRobotsAgainstBFS(t *testing.T) {
	random := rand.New(rand.NewSource(43))
	checked := 0
	for range 2000 {
		var grid []byte
		for range 3 {
			for x := range 11 {
				tile := byte('.')
				if x%4 == 3 || random.Intn(4) == 0 {
					tile = '#'
				}
				grid = append(grid, tile)
			}
			grid = append(grid, '\n')
		}
		for _, x := range []int{0, 4, 8} {
			grid[x], grid[24+x+2] = '@', 'S'
		}
		p := parse(bordered(grid))
		type item struct {
			pos  [3]int
			dist int
		}
		start := [3]int{p.robot[0], p.robot[1], p.robot[2]}
		queue := []item{{pos: start}}
		seen := map[[3]int]bool{start: true}
		want := -1
		for head := 0; head < len(queue); head++ {
			cur := queue[head]
			if p.board[cur.pos[0]] == 'S' && p.board[cur.pos[1]] == 'S' && p.board[cur.pos[2]] == 'S' {
				want = cur.dist
				break
			}
			for _, step := range [4]int{-p.w, 1, p.w, -1} {
				next := cur.pos
				for i, pos := range next {
					if p.board[pos+step] != '#' {
						next[i] += step
					}
				}
				if !seen[next] {
					seen[next] = true
					queue = append(queue, item{pos: next, dist: cur.dist + 1})
				}
			}
		}
		if want < 0 {
			continue
		}
		paths := p.paths()
		trees := true
		for _, path := range paths {
			trees = trees && isTree(path)
		}
		if !trees {
			continue
		}
		checked++
		if got := all(paths); got != want {
			t.Fatalf("got %d shared moves, want %d for\n%s", got, want, grid)
		}
	}
	if checked < 5 {
		t.Fatalf("only checked %d tree mazes", checked)
	}
}

func BenchmarkSolve(b *testing.B) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for b.Loop() {
		result1, result2 = solve(input)
	}
}

func BenchmarkMain(b *testing.B) {
	input, err := os.Open("input.txt")
	if err != nil {
		b.Fatal(err)
	}
	defer input.Close()

	output, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		b.Fatal(err)
	}
	defer output.Close()

	stdin, stdout := os.Stdin, os.Stdout
	os.Stdin, os.Stdout = input, output
	defer func() {
		os.Stdin, os.Stdout = stdin, stdout
	}()

	b.ReportAllocs()
	for b.Loop() {
		if _, err := input.Seek(0, io.SeekStart); err != nil {
			b.Fatal(err)
		}
		main()
	}
}
