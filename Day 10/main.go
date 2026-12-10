package main

import (
	"container/heap"
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"strings"
)

type cell struct{ r, c int }

const inf = 1 << 30

var moves = [4]cell{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	part1 := big.NewInt(1)
	part2 := big.NewInt(1)
	for _, region := range splitRegions(string(data)) {
		cost, err := regionCost(region)
		if err != nil {
			log.Fatal(err)
		}
		part1.Mul(part1, big.NewInt(int64(cost)))

		moves, err := broadcastMoves(region)
		if err != nil {
			log.Fatal(err)
		}
		part2.Mul(part2, big.NewInt(int64(moves)))
	}

	fmt.Println("part 1:", part1)
	fmt.Println("part 2:", part2)
}

func splitRegions(text string) [][]string {
	var regions [][]string
	var current []string
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			if len(current) > 0 {
				regions = append(regions, current)
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		regions = append(regions, current)
	}
	return regions
}

func regionCost(grid []string) (int, error) {
	height, width := len(grid), len(grid[0])
	var robots, shelters []cell
	for r := range height {
		if len(grid[r]) != width {
			return 0, fmt.Errorf("ragged region")
		}
		for c := range width {
			switch grid[r][c] {
			case '@':
				robots = append(robots, cell{r, c})
			case 'S':
				shelters = append(shelters, cell{r, c})
			}
		}
	}
	if len(robots) != len(shelters) {
		return 0, fmt.Errorf("region has %d robots and %d shelters", len(robots), len(shelters))
	}
	if len(robots) == 0 {
		return 0, nil
	}

	cost := make([][]int, len(robots))
	for i, robot := range robots {
		dist := distances(grid, robot)
		cost[i] = make([]int, len(shelters))
		for j, shelter := range shelters {
			d := dist[shelter.r][shelter.c]
			if d < 0 {
				cost[i][j] = inf
			} else {
				cost[i][j] = d
			}
		}
	}

	total := minAssignment(cost)
	if total >= inf/2 {
		return 0, fmt.Errorf("no valid robot-to-shelter assignment")
	}
	return total, nil
}

func distances(grid []string, start cell) [][]int {
	height, width := len(grid), len(grid[0])
	dist := make([][]int, height)
	for r := range dist {
		dist[r] = make([]int, width)
		for c := range dist[r] {
			dist[r][c] = -1
		}
	}

	dist[start.r][start.c] = 0
	queue := []cell{start}
	for head := 0; head < len(queue); head++ {
		at := queue[head]
		for _, move := range moves {
			nr, nc := at.r+move.r, at.c+move.c
			if nr < 0 || nr >= height || nc < 0 || nc >= width {
				continue
			}
			if grid[nr][nc] == '#' || dist[nr][nc] >= 0 {
				continue
			}
			dist[nr][nc] = dist[at.r][at.c] + 1
			queue = append(queue, cell{nr, nc})
		}
	}
	return dist
}

func minAssignment(a [][]int) int {
	n := len(a)
	u := make([]int, n+1)
	v := make([]int, n+1)
	p := make([]int, n+1)
	way := make([]int, n+1)

	for i := 1; i <= n; i++ {
		p[0] = i
		j0 := 0
		minv := make([]int, n+1)
		used := make([]bool, n+1)
		for j := range minv {
			minv[j] = math.MaxInt
		}

		for {
			used[j0] = true
			i0 := p[j0]
			delta := math.MaxInt
			j1 := 0
			for j := 1; j <= n; j++ {
				if used[j] {
					continue
				}
				cur := a[i0-1][j-1] - u[i0] - v[j]
				if cur < minv[j] {
					minv[j] = cur
					way[j] = j0
				}
				if minv[j] < delta {
					delta = minv[j]
					j1 = j
				}
			}
			for j := 0; j <= n; j++ {
				if used[j] {
					u[p[j]] += delta
					v[j] -= delta
				} else {
					minv[j] -= delta
				}
			}
			j0 = j1
			if p[j0] == 0 {
				break
			}
		}

		for j0 != 0 {
			j1 := way[j0]
			p[j0] = p[j1]
			j0 = j1
		}
	}

	total := 0
	for j := 1; j <= n; j++ {
		total += a[p[j]-1][j-1]
	}
	return total
}

type component struct {
	next    [4][]int
	start   int
	shelter int
	shift   uint
	mask    uint64
}

func buildComponents(region []string) ([]component, uint64, uint64, error) {
	height, width := len(region), len(region[0])
	seen := make([][]bool, height)
	for r := range seen {
		seen[r] = make([]bool, width)
	}

	var comps []component
	var shift uint
	for r := range height {
		for c := range width {
			if seen[r][c] || region[r][c] == '#' {
				continue
			}

			var cells []cell
			index := map[cell]int{}
			start, shelter := -1, -1
			robots, shelters := 0, 0
			queue := []cell{{r, c}}
			seen[r][c] = true
			for head := 0; head < len(queue); head++ {
				at := queue[head]
				index[at] = len(cells)
				cells = append(cells, at)
				if region[at.r][at.c] == '@' {
					start = index[at]
					robots++
				}
				if region[at.r][at.c] == 'S' {
					shelter = index[at]
					shelters++
				}
				for _, move := range moves {
					nr, nc := at.r+move.r, at.c+move.c
					if nr < 0 || nr >= height || nc < 0 || nc >= width || region[nr][nc] == '#' || seen[nr][nc] {
						continue
					}
					seen[nr][nc] = true
					queue = append(queue, cell{nr, nc})
				}
			}
			if robots != 1 || shelters != 1 {
				return nil, 0, 0, fmt.Errorf("component with %d robots and %d shelters", robots, shelters)
			}

			cp := component{start: start, shelter: shelter}
			for d := range moves {
				cp.next[d] = make([]int, len(cells))
				for i, at := range cells {
					nr, nc := at.r+moves[d].r, at.c+moves[d].c
					if j, ok := index[cell{nr, nc}]; ok {
						cp.next[d][i] = j
					} else {
						cp.next[d][i] = -1
					}
				}
			}

			cp.shift = shift
			bits := 1
			for 1<<bits < len(cells) {
				bits++
			}
			cp.mask = 1<<bits - 1
			shift += uint(bits)
			if shift > 64 {
				return nil, 0, 0, fmt.Errorf("too many components")
			}
			comps = append(comps, cp)
		}
	}

	var start, goal uint64
	for _, cp := range comps {
		start |= uint64(cp.start) << cp.shift
		goal |= uint64(cp.shelter) << cp.shift
	}
	return comps, start, goal, nil
}

type searchNode struct {
	f, g  int
	state uint64
}

type nodeQueue []searchNode

func (q nodeQueue) Len() int           { return len(q) }
func (q nodeQueue) Less(i, j int) bool { return q[i].f < q[j].f }
func (q nodeQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *nodeQueue) Push(x any)        { *q = append(*q, x.(searchNode)) }
func (q *nodeQueue) Pop() any {
	old := *q
	n := len(old)
	x := old[n-1]
	*q = old[:n-1]
	return x
}

type broadcastSolver struct {
	comps    []component
	start    uint64
	goal     uint64
	pairDist map[[2]int][]int32
}

func broadcastMoves(region []string) (int, error) {
	s, err := buildBroadcast(region)
	if err != nil {
		return 0, err
	}
	return s.solve()
}

func buildBroadcast(region []string) (*broadcastSolver, error) {
	comps, start, goal, err := buildComponents(region)
	if err != nil {
		return nil, err
	}
	s := &broadcastSolver{
		comps:    comps,
		start:    start,
		goal:     goal,
		pairDist: map[[2]int][]int32{},
	}

	pre := make([][4][][]int, len(comps))
	for i := range comps {
		n := len(comps[i].next[0])
		for d := range 4 {
			pre[i][d] = make([][]int, n)
			for from := range n {
				to := comps[i].next[d][from]
				if to < 0 {
					to = from
				}
				pre[i][d][to] = append(pre[i][d][to], from)
			}
		}
	}

	for i := range comps {
		for j := i + 1; j < len(comps); j++ {
			ni, nj := len(comps[i].next[0]), len(comps[j].next[0])
			dist := make([]int32, ni*nj)
			for k := range dist {
				dist[k] = -1
			}
			goalPair := comps[i].shelter*nj + comps[j].shelter
			dist[goalPair] = 0
			queue := []int{goalPair}
			for head := 0; head < len(queue); head++ {
				cur := queue[head]
				si, sj := cur/nj, cur%nj
				nextDist := dist[cur] + 1
				for d := range 4 {
					for _, pi := range pre[i][d][si] {
						for _, pj := range pre[j][d][sj] {
							idx := pi*nj + pj
							if dist[idx] < 0 {
								dist[idx] = nextDist
								queue = append(queue, idx)
							}
						}
					}
				}
			}
			s.pairDist[[2]int{i, j}] = dist
		}
	}

	return s, nil
}

func (s *broadcastSolver) heuristic(state uint64) (int, bool) {
	pos := make([]int, len(s.comps))
	for i, cp := range s.comps {
		pos[i] = int((state >> cp.shift) & cp.mask)
	}

	h := 0
	for i := 0; i < len(s.comps); i++ {
		for j := i + 1; j < len(s.comps); j++ {
			d := s.pairDist[[2]int{i, j}][pos[i]*len(s.comps[j].next[0])+pos[j]]
			if d < 0 {
				return 0, false
			}
			if int(d) > h {
				h = int(d)
			}
		}
	}
	return h, true
}

func (s *broadcastSolver) solve() (int, error) {
	startH, ok := s.heuristic(s.start)
	if !ok {
		return 0, fmt.Errorf("no broadcast solution")
	}

	best := map[uint64]int{s.start: 0}
	queue := &nodeQueue{{f: startH, g: 0, state: s.start}}
	heap.Init(queue)
	for queue.Len() > 0 {
		cur := heap.Pop(queue).(searchNode)
		if cur.state == s.goal {
			return cur.g, nil
		}
		if g, ok := best[cur.state]; !ok || g != cur.g {
			continue
		}

		for d := range 4 {
			var next uint64
			for _, cp := range s.comps {
				i := int((cur.state >> cp.shift) & cp.mask)
				if j := cp.next[d][i]; j >= 0 {
					i = j
				}
				next |= uint64(i) << cp.shift
			}

			nextG := cur.g + 1
			if g, ok := best[next]; ok && g <= nextG {
				continue
			}
			h, ok := s.heuristic(next)
			if !ok {
				continue
			}
			best[next] = nextG
			heap.Push(queue, searchNode{f: nextG + h, g: nextG, state: next})
		}
	}

	return 0, fmt.Errorf("no broadcast solution")
}
