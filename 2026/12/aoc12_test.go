package main

import (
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
		expansions int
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
					want := expand(tiles, w.width, &current)
					paths, cached := findRoutes(tiles, w.width, &current)
					if !cached {
						t.Fatalf("level %d, room %q: routes not cached", level, name)
					}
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
		paths, cached := findRoutes(tiles, n, &current)
		// if cached != (n == 90) {
		// 	t.Fatalf("width %d: cached = %t", n, cached)
		// }
		if cached {
			if got, want := paths.expand(&current), expand(tiles, n, &current); got != want {
				t.Fatalf("width %d: got %v, want %v", n, got, want)
			}
		}

		w := workshop{width: n, names: []byte{'T'}}
		w.rooms['T'] = room{recursive: tiles, mundane: grid}
		if got := shortest(w, 0); got != -1 {
			t.Errorf("width %d: got %d, want -1", n, got)
		}
	}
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
