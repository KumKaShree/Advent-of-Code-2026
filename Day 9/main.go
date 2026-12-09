package main

import (
	"fmt"
	"log"
	"math/bits"
	"os"
	"strings"
)

const (
	up = 1 << iota
	down
	left
	right
)

var (
	conns = [6]int{
		up | down,
		left | right,
		down | right,
		down | left,
		up | right,
		up | left,
	}
	bases = [6]int{2, 3, 5, 7, 11, 13}

	directions = [4]int{up, down, left, right}

	with = [9]uint8{
		up:    1<<0 | 1<<4 | 1<<5,
		down:  1<<0 | 1<<2 | 1<<3,
		left:  1<<1 | 1<<3 | 1<<5,
		right: 1<<1 | 1<<2 | 1<<4,
	}

	opposite = [9]int{up: down, down: up, left: right, right: left}
	dr       = [9]int{up: -1, down: 1}
	dc       = [9]int{left: -1, right: 1}
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	rows := strings.Fields(string(data))
	masks, err := buildMasks(rows)
	if err != nil {
		log.Fatal(err)
	}
	if err := solve(masks); err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 1:", totalTime(masks))

	solution, ok := solveLoop(masks)
	if !ok {
		log.Fatal("no single loop found")
	}
	fmt.Println("part 2:", totalTime(solution))
}

func buildMasks(rows []string) ([][]uint8, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("empty board")
	}
	width := len(rows[0])
	masks := make([][]uint8, len(rows))
	for r, row := range rows {
		if len(row) != width {
			return nil, fmt.Errorf("ragged board")
		}
		masks[r] = make([]uint8, width)
		for c := range width {
			index := strings.IndexByte("|-F7LJ", row[c])
			switch {
			case row[c] == '.':
				masks[r][c] = (1 << 6) - 1
			case row[c] == '#':
				masks[r][c] = 0
			case index >= 0:
				masks[r][c] = 1 << index
			default:
				return nil, fmt.Errorf("bad tile %q", row[c])
			}
		}
	}
	return masks, nil
}

func solve(masks [][]uint8) error {
	height, width := len(masks), len(masks[0])

	queue := make([]int, 0, height*width)
	queued := make([]bool, height*width)
	push := func(r, c int) {
		index := r*width + c
		if !queued[index] {
			queued[index] = true
			queue = append(queue, index)
		}
	}

	for r := range height {
		for c := range width {
			if m := masks[r][c]; m != 0 && m&(m-1) != 0 {
				push(r, c)
			}
		}
	}

	for head := 0; head < len(queue); head++ {
		index := queue[head]
		queued[index] = false
		r, c := index/width, index%width

		next := masks[r][c]
		if next == 0 || next&(next-1) == 0 {
			continue
		}
		next = allowed(r, c, next, masks, height, width)
		if next == 0 {
			return fmt.Errorf("no valid tile at %d,%d", r, c)
		}
		if next == masks[r][c] {
			continue
		}
		masks[r][c] = next

		for _, d := range directions {
			nr, nc := r+dr[d], c+dc[d]
			if nr >= 0 && nr < height && nc >= 0 && nc < width {
				push(nr, nc)
			}
		}
	}

	return nil
}

func allowed(r, c int, mask uint8, masks [][]uint8, height, width int) uint8 {
	var next uint8
	for i := range 6 {
		if mask&(1<<i) == 0 {
			continue
		}
		if fits(r, c, conns[i], masks, height, width) {
			next |= 1 << i
		}
	}
	return next
}

func fits(r, c, conn int, masks [][]uint8, height, width int) bool {
	for _, d := range directions {
		nr, nc := r+dr[d], c+dc[d]
		inside := nr >= 0 && nr < height && nc >= 0 && nc < width

		if conn&d != 0 {
			if !inside || masks[nr][nc]&with[opposite[d]] == 0 {
				return false
			}
		} else if inside {
			if nm := masks[nr][nc]; nm != 0 && nm&^with[opposite[d]] == 0 {
				return false
			}
		}
	}
	return true
}

func totalTime(masks [][]uint8) int {
	total := 0
	for r := range masks {
		for c, mask := range masks[r] {
			if mask == 0 || mask&(mask-1) != 0 {
				continue
			}
			for i := range 6 {
				if mask&(1<<i) != 0 {
					total += bases[i] * (1 + r + 1000*c)
				}
			}
		}
	}
	return total
}

func cloneMasks(masks [][]uint8) [][]uint8 {
	out := make([][]uint8, len(masks))
	for i := range masks {
		out[i] = append([]uint8(nil), masks[i]...)
	}
	return out
}

func loopOK(masks [][]uint8) bool {
	height, width := len(masks), len(masks[0])
	total := 0
	for r := range height {
		for c := range width {
			if masks[r][c] != 0 {
				total++
			}
		}
	}

	parent := make([]int, height*width)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[rb] = ra
		}
	}

	for r := range height {
		for c := range width {
			mask := masks[r][c]
			if mask == 0 {
				continue
			}
			common := 0xF
			for i := range 6 {
				if mask&(1<<i) != 0 {
					common &= conns[i]
				}
			}
			for _, d := range directions {
				if common&d == 0 {
					continue
				}
				nr, nc := r+dr[d], c+dc[d]
				if nr < 0 || nr >= height || nc < 0 || nc >= width || masks[nr][nc] == 0 {
					return false
				}
				union(r*width+c, nr*width+nc)
			}
		}
	}

	size := map[int]int{}
	exit := map[int]bool{}
	for r := range height {
		for c := range width {
			mask := masks[r][c]
			if mask == 0 {
				continue
			}
			root := find(r*width + c)
			size[root]++
			for i := 0; i < 6; i++ {
				if mask&(1<<i) == 0 {
					continue
				}
				for _, d := range directions {
					if conns[i]&d == 0 {
						continue
					}
					nr, nc := r+dr[d], c+dc[d]
					if nr < 0 || nr >= height || nc < 0 || nc >= width || masks[nr][nc] == 0 {
						return false
					}
					if find(nr*width+nc) != root {
						exit[root] = true
					}
				}
			}
		}
	}

	for root, n := range size {
		if n < total && !exit[root] {
			return false
		}
	}
	return true
}

type loopSearch struct {
	solution [][]uint8
}

func (s *loopSearch) run(masks [][]uint8) bool {
	if err := solve(masks); err != nil {
		return false
	}
	if !loopOK(masks) {
		return false
	}

	bestR, bestC, bestCount := -1, -1, 7
	for r := range masks {
		for c := range masks[r] {
			mask := masks[r][c]
			if mask == 0 || mask&(mask-1) == 0 {
				continue
			}
			if n := bits.OnesCount8(mask); n < bestCount {
				bestCount, bestR, bestC = n, r, c
			}
		}
	}
	if bestR < 0 {
		s.solution = masks
		return true
	}

	mask := masks[bestR][bestC]
	for i := range 6 {
		if mask&(1<<i) == 0 {
			continue
		}
		next := cloneMasks(masks)
		next[bestR][bestC] = 1 << i
		if s.run(next) {
			return true
		}
	}
	return false
}

func solveLoop(masks [][]uint8) ([][]uint8, bool) {
	s := &loopSearch{}
	ok := s.run(masks)
	return s.solution, ok
}
