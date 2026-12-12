package main

import (
	"container/heap"
	"io"
	"os"
	"testing"
)

const example = `Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##

Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##

Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##

Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##
`

func TestShortestExample(t *testing.T) {
	w := parse([]byte(example))
	for _, tt := range []struct {
		expansions uint
		want       int64
	}{
		{0, 40},
		{1, 222},
		{8, 19472200},
	} {
		if got := shortest(w, tt.expansions); got != tt.want {
			t.Errorf("expansions %d: got %d, want %d", tt.expansions, got, tt.want)
		}
	}
	if got := bruteExample(w); got != 222 {
		t.Errorf("expanded example BFS: got %d, want 222", got)
	}
}

func bruteExample(w workshop) int {
	n := w.width
	tiles := w.rooms['T'].recursive
	width := n
	expanded := make([]byte, width*n*width*n)
	for y := range width {
		for x := range width {
			child := w.rooms[tiles[y*width+x]].recursive
			for row := range n {
				copy(expanded[(y*n+row)*width*n+x*n:], child[row*n:(row+1)*n])
			}
		}
	}
	width *= n
	grid := make([]byte, width*n*width*n)
	for y := range width {
		for x := range width {
			child := w.rooms[expanded[y*width+x]].mundane
			for row := range n {
				copy(grid[(y*n+row)*width*n+x*n:], child[row*n:(row+1)*n])
			}
		}
	}
	width *= n

	distance := make([]int, len(grid))
	for i := range distance {
		distance[i] = -1
	}
	var queue []int
	for y := range width {
		i := y * width
		if grid[i] == '.' {
			distance[i] = 0
			queue = append(queue, i)
		}
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		x, y := i%width, i/width
		if x == width-1 {
			return distance[i]
		}
		for _, step := range [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}} {
			nx, ny := x+step[0], y+step[1]
			if nx < 0 || nx >= width || ny < 0 || ny >= width {
				continue
			}
			j := ny*width + nx
			if grid[j] == '.' && distance[j] < 0 {
				distance[j] = distance[i] + 1
				queue = append(queue, j)
			}
		}
	}
	return -1
}

func TestShortestInput(t *testing.T) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	const want int64 = 936519990086156
	if got := solve(input); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestPrecomputedRoutes(t *testing.T) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name  string
		input []byte
	}{
		{"example", []byte(example)},
		{"input", input},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := parse(tt.input)
			var current [256]distances
			for _, name := range w.names {
				current[name] = mundane(w.rooms[name].mundane, w.width)
			}
			for level := range 9 {
				var next [256]distances
				for _, name := range w.names {
					tiles := w.rooms[name].recursive
					want := referenceExpand(tiles, w.width, &current)
					paths := findRoutes(tiles, w.width, &current)
					if got := paths.expand(&current); got != want {
						t.Fatalf("level %d, room %q: got %v, want %v", level, name, got, want)
					}
					next[name] = want
				}
				current = next
			}
		})
	}
}

func TestSingleGroupRoutes(t *testing.T) {
	var base [256]distances
	for a := range 4 {
		for b := range 4 {
			if a != b {
				base['X'][a][b] = -1
				base['H'][a][b] = -1
				base['V'][a][b] = -1
				base['L'][a][b] = -1
				base['B'][a][b] = int64(a + b + 2)
			}
		}
	}
	base['H'][left][right], base['H'][right][left] = 4, 4
	base['V'][up][down], base['V'][down][up] = 7, 7
	base['L'][up][left], base['L'][left][up] = 3, 3

	for _, tt := range []struct {
		tiles string
		n     int
	}{
		{"XVXHBHXVX", 3},
		{"XVXHBXXVX", 3},
		{"XVXHBLXVX", 3},
		{"B", 1},
	} {
		tiles := []byte(tt.tiles)
		paths := findRoutes(tiles, tt.n, &base)
		if got, want := paths.expand(&base), referenceExpand(tiles, tt.n, &base); got != want {
			t.Errorf("tiles %q: got %v, want %v", tt.tiles, got, want)
		}
	}
}

func TestLargeRoomRoutes(t *testing.T) {
	for _, n := range []int{90, 91} {
		tiles := make([]byte, n*n)
		grid := make([]byte, n*n)
		for i := range tiles {
			tiles[i] = 'T'
			grid[i] = '#'
		}
		for _, i := range []int{n / 2, n/2*n + n - 1, (n-1)*n + n/2, n / 2 * n} {
			grid[i] = '.'
		}

		var current [256]distances
		current['T'] = mundane(grid, n)
		paths := findRoutes(tiles, n, &current)
		if got, want := paths.expand(&current), referenceExpand(tiles, n, &current); got != want {
			t.Fatalf("width %d: got %v, want %v", n, got, want)
		}

		w := workshop{width: n, names: []byte{'T'}}
		w.rooms['T'] = room{recursive: tiles, mundane: grid}
		if got := shortest(w, 0); got != -1 {
			t.Errorf("width %d: got %d, want -1", n, got)
		}
	}
}

type referenceEdge struct {
	to   int
	cost int64
}

type referenceItem struct {
	node int
	dist int64
}

type referenceQueue []referenceItem

func (q referenceQueue) Len() int           { return len(q) }
func (q referenceQueue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q referenceQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *referenceQueue) Push(x any)        { *q = append(*q, x.(referenceItem)) }
func (q *referenceQueue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

func referenceExpand(tiles []byte, n int, previous *[256]distances) distances {
	graph := make([][]referenceEdge, 4*n*n)
	node := func(x, y, direction int) int {
		return (y*n+x)*4 + direction
	}
	connect := func(a, b int, cost int64) {
		graph[a] = append(graph[a], referenceEdge{b, cost})
		graph[b] = append(graph[b], referenceEdge{a, cost})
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
	var result distances
	for dir, start := range doors {
		dists := make([]int64, len(graph))
		for i := range dists {
			dists[i] = -1
		}
		dists[start] = 0
		q := referenceQueue{{start, 0}}
		for q.Len() > 0 {
			cur := heap.Pop(&q).(referenceItem)
			if cur.dist != dists[cur.node] {
				continue
			}
			for _, e := range graph[cur.node] {
				next := cur.dist + e.cost
				if dists[e.to] < 0 || next < dists[e.to] {
					dists[e.to] = next
					heap.Push(&q, referenceItem{e.to, next})
				}
			}
		}
		for other, end := range doors {
			result[dir][other] = dists[end]
		}
	}
	return result
}

var benchmarkResult int64

func BenchmarkSolve(b *testing.B) {
	input, err := os.ReadFile("input.txt")
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for b.Loop() {
		benchmarkResult = solve(input)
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
