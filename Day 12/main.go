package main

import (
	"container/heap"
	"fmt"
	"log"
	"os"
	"strings"
)

type roomDef struct {
	name    byte
	names   []string
	mundane []string
}

const infDist = int64(1) << 60

type edge struct {
	to   int
	cost int64
}

type heapItem struct {
	node int
	dist int64
}

type minHeap []heapItem

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(heapItem)) }
func (h *minHeap) Pop() any          { old := *h; n := len(old); x := old[n-1]; *h = old[:n-1]; return x }

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	rooms, err := parseRooms(string(data))
	if err != nil {
		log.Fatal(err)
	}

	matrices := make(map[byte][4][4]int64, len(rooms))
	for name, room := range rooms {
		matrices[name] = baseMatrix(room)
	}

	for level := 1; level <= 9; level++ {
		matrices = compose(rooms, matrices)
	}

	fmt.Println("part 1:", matrices['T'][3][1])
}

func parseRooms(text string) (map[byte]roomDef, error) {
	lines := strings.Split(text, "\n")
	rooms := map[byte]roomDef{}

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "Room \"") || !strings.HasSuffix(line, "\":") {
			continue
		}
		name := line[len("Room \"")]

		var diagrams [2][]string
		for d := range 2 {
			for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" {
				i++
			}
			for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
				i++
				diagrams[d] = append(diagrams[d], strings.TrimSpace(lines[i]))
			}
		}

		size := len(diagrams[0])
		if size == 0 || len(diagrams[1]) != size {
			return nil, fmt.Errorf("bad room %q", name)
		}
		for _, row := range diagrams[0] {
			if len(row) != size {
				return nil, fmt.Errorf("bad room %q", name)
			}
		}
		for _, row := range diagrams[1] {
			if len(row) != size {
				return nil, fmt.Errorf("bad room %q", name)
			}
		}
		rooms[name] = roomDef{name: name, names: diagrams[0], mundane: diagrams[1]}
	}

	return rooms, nil
}

func doorCoords(mundane []string) [4][2]int {
	n := len(mundane)
	var doors [4][2]int

	for c := range n {
		if mundane[0][c] == '.' {
			doors[0] = [2]int{0, c}
		}
		if mundane[n-1][c] == '.' {
			doors[2] = [2]int{n - 1, c}
		}
	}
	for r := range n {
		if mundane[r][n-1] == '.' {
			doors[1] = [2]int{r, n - 1}
		}
		if mundane[r][0] == '.' {
			doors[3] = [2]int{r, 0}
		}
	}
	return doors
}

func baseMatrix(room roomDef) [4][4]int64 {
	n := len(room.mundane)
	doors := doorCoords(room.mundane)
	var matrix [4][4]int64

	for s := range 4 {
		dist := make([][]int, n)
		for r := range dist {
			dist[r] = make([]int, n)
			for c := range dist[r] {
				dist[r][c] = -1
			}
		}
		start := doors[s]
		dist[start[0]][start[1]] = 0
		queue := [][2]int{start}
		for head := 0; head < len(queue); head++ {
			r, c := queue[head][0], queue[head][1]
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				nr, nc := r+d[0], c+d[1]
				if nr < 0 || nr >= n || nc < 0 || nc >= n || room.mundane[nr][nc] == '#' || dist[nr][nc] >= 0 {
					continue
				}
				dist[nr][nc] = dist[r][c] + 1
				queue = append(queue, [2]int{nr, nc})
			}
		}
		for t := range 4 {
			d := dist[doors[t][0]][doors[t][1]]
			if d < 0 {
				matrix[s][t] = infDist
			} else {
				matrix[s][t] = int64(d)
			}
		}
	}
	return matrix
}

func compose(rooms map[byte]roomDef, prev map[byte][4][4]int64) map[byte][4][4]int64 {
	out := make(map[byte][4][4]int64, len(rooms))
	for name, room := range rooms {
		size := len(room.names)
		nodes := size * size * 4
		adj := make([][]edge, nodes)
		add := func(a, b int, cost int64) {
			adj[a] = append(adj[a], edge{b, cost})
			adj[b] = append(adj[b], edge{a, cost})
		}

		for i := range size {
			for j := range size {
				cell := i*size + j
				pm := prev[room.names[i][j]]
				for s1 := range 4 {
					for s2 := s1 + 1; s2 < 4; s2++ {
						if pm[s1][s2] < infDist {
							add(cell*4+s1, cell*4+s2, pm[s1][s2])
						}
					}
				}
				if j+1 < size {
					add(cell*4+1, (cell+1)*4+3, 1)
				}
				if i+1 < size {
					add(cell*4+2, (cell+size)*4+0, 1)
				}
			}
		}

		var matrix [4][4]int64
		for s := range 4 {
			dist := make([]int64, nodes)
			for i := range dist {
				dist[i] = infDist
			}
			queue := &minHeap{}
			heap.Init(queue)
			for i := range size {
				var cell, side int
				switch s {
				case 0:
					cell, side = i, 0
				case 1:
					cell, side = i*size+(size-1), 1
				case 2:
					cell, side = (size-1)*size+i, 2
				case 3:
					cell, side = i*size, 3
				}
				node := cell*4 + side
				dist[node] = 0
				heap.Push(queue, heapItem{node, 0})
			}
			for queue.Len() > 0 {
				cur := heap.Pop(queue).(heapItem)
				if cur.dist != dist[cur.node] {
					continue
				}
				for _, e := range adj[cur.node] {
					nd := cur.dist + e.cost
					if nd < dist[e.to] {
						dist[e.to] = nd
						heap.Push(queue, heapItem{e.to, nd})
					}
				}
			}
			for t := range 4 {
				best := int64(infDist)
				for i := range size {
					var cell, side int
					switch t {
					case 0:
						cell, side = i, 0
					case 1:
						cell, side = i*size+(size-1), 1
					case 2:
						cell, side = (size-1)*size+i, 2
					case 3:
						cell, side = i*size, 3
					}
					if d := dist[cell*4+side]; d < best {
						best = d
					}
				}
				matrix[s][t] = best
			}
		}
		out[name] = matrix
	}
	return out
}
