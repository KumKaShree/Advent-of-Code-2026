package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type point struct{ x, y int }

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	grid := strings.Fields(string(data))
	if len(grid) == 0 {
		log.Fatal("empty map")
	}
	for _, row := range grid {
		if len(row) != len(grid[0]) {
			log.Fatal("ragged map")
		}
	}

	fmt.Println("part 1:", countAlignedSquares(grid))
	fmt.Println("part 2:", countAllSquares(grid))
}

func countAlignedSquares(grid []string) int {
	rows, cols := len(grid), len(grid[0])
	count := 0

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] != '#' {
				continue
			}
			for d := 1; r+d < rows && c+d < cols; d++ {
				if grid[r][c+d] == '#' && grid[r+d][c] == '#' && grid[r+d][c+d] == '#' {
					count++
				}
			}
		}
	}

	return count
}

func countAllSquares(grid []string) int {
	rows, cols := len(grid), len(grid[0])

	var trees []point
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			if grid[y][x] == '#' {
				trees = append(trees, point{x, y})
			}
		}
	}

	pairs := 0
	for i := 0; i < len(trees); i++ {
		a := trees[i]
		for _, b := range trees[i+1:] {
			// Opposite corners must share a checkerboard color
			if (a.x+a.y)%2 != (b.x+b.y)%2 {
				continue
			}

			rx, ry := a.y-b.y, b.x-a.x
			cx, cy := (a.x+b.x+rx)/2, (a.y+b.y+ry)/2
			dx, dy := (a.x+b.x-rx)/2, (a.y+b.y-ry)/2

			if inside(cx, cy, cols, rows) && inside(dx, dy, cols, rows) &&
				grid[cy][cx] == '#' && grid[dy][dx] == '#' {
				pairs++
			}
		}
	}

	// Each square is found once from each of its two diagonals
	return pairs / 2
}

func inside(x, y, cols, rows int) bool {
	return 0 <= x && x < cols && 0 <= y && y < rows
}
