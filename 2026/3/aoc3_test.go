package main

import (
	"io"
	"os"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func TestSolveParallel(t *testing.T) {
	previous := runtime.GOMAXPROCS(0)
	defer runtime.GOMAXPROCS(previous)

	grid := []byte(strings.Repeat(strings.Repeat("#", 16)+"\n", 16))
	for _, procs := range []int{1, 4, 6, 10} {
		runtime.GOMAXPROCS(procs)
		if aligned, total := solve(grid); aligned != 1240 || total != 5440 {
			t.Fatalf("GOMAXPROCS=%d: solve() = (%d, %d), want (1240, 5440)", procs, aligned, total)
		}
	}
}

func TestSolveSquares(t *testing.T) {
	tests := []struct {
		name           string
		grid           string
		aligned, total int
	}{
		{"aligned", "##\n##\n", 1, 1},
		{"rotated", ".#.\n#.#\n.#.\n", 0, 1},
		{"slanted", "..#.\n#...\n...#\n.#..\n", 0, 1},
		{"mixed without trailing newline", "###\n###\n###", 5, 6},
		{"rectangular", "#####\n#####\n#####\n", 11, 14},
		{"tall rectangular", "###\n###\n###\n###\n###\n", 11, 14},
		{"larger rotated squares", "####\n####\n####\n####\n", 14, 20},
		{"empty", "", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aligned, total := solve([]byte(tt.grid))
			if aligned != tt.aligned || total != tt.total {
				t.Fatalf("solve() = (%d, %d), want (%d, %d)", aligned, total, tt.aligned, tt.total)
			}
		})
	}
}

func TestSolveAllThreeByThreeGrids(t *testing.T) {
	for mask := range 1 << 9 {
		grid := make([]byte, 0, 12)
		for i := range 9 {
			if mask&(1<<i) != 0 {
				grid = append(grid, '#')
			} else {
				grid = append(grid, '.')
			}
			if i%3 == 2 {
				grid = append(grid, '\n')
			}
		}

		wantAligned, wantTotal := 0, 0
		for a := 0; a < 9; a++ {
			for b := a + 1; b < 9; b++ {
				for c := b + 1; c < 9; c++ {
					for d := c + 1; d < 9; d++ {
						if mask&(1<<a|1<<b|1<<c|1<<d) != 1<<a|1<<b|1<<c|1<<d {
							continue
						}
						points := [4]int{a, b, c, d}
						distances := make([]int, 0, 6)
						axisDistance := 0
						for i := range 4 {
							for j := i + 1; j < 4; j++ {
								dr := points[i]/3 - points[j]/3
								dc := points[i]%3 - points[j]%3
								distance := dr*dr + dc*dc
								distances = append(distances, distance)
								if (dr == 0 || dc == 0) && (axisDistance == 0 || distance < axisDistance) {
									axisDistance = distance
								}
							}
						}
						sort.Ints(distances)
						if distances[0] == distances[3] && distances[4] == 2*distances[0] && distances[4] == distances[5] {
							wantTotal++
							if axisDistance == distances[0] {
								wantAligned++
							}
						}
					}
				}
			}
		}

		aligned, total := solve(grid)
		if aligned != wantAligned || total != wantTotal {
			t.Fatalf("grid %q: solve() = (%d, %d), want (%d, %d)", grid, aligned, total, wantAligned, wantTotal)
		}
	}
}

var result1, result2 int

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
