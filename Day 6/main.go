package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

type edge struct{ a, b int }
type point [2]int

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	adj, ids, err := parse(data)
	if err != nil {
		log.Fatal(err)
	}
	size, coords, err := layout(adj)
	if err != nil {
		log.Fatal(err)
	}

	middle := size / 2
	center := -1
	for i, p := range coords {
		if p == (point{middle, middle}) {
			center = ids[i]
		}
	}
	if center < 0 {
		log.Fatal("no middle light found")
	}

	anchors := [3]point{{47, 30}, {29, 59}, {56, 35}}
	target, err := place(coords, ids, 2026, anchors)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("part 1:", center)
	fmt.Printf("part 2: %d,%d\n", target[0], target[1])
}

func parse(data []byte) ([][]int, []int, error) {
	var edges []edge
	index := map[int]int{}
	var ids []int

	get := func(id int) int {
		i, ok := index[id]
		if !ok {
			i = len(ids)
			index[id] = i
			ids = append(ids, id)
		}
		return i
	}

	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		left, right, ok := strings.Cut(line, "-")
		if !ok {
			return nil, nil, fmt.Errorf("bad line %q", line)
		}
		a, err := strconv.Atoi(strings.TrimSpace(left))
		if err != nil {
			return nil, nil, fmt.Errorf("bad line %q", line)
		}
		ia := get(a)
		for field := range strings.SplitSeq(right, ",") {
			b, err := strconv.Atoi(strings.TrimSpace(field))
			if err != nil {
				return nil, nil, fmt.Errorf("bad line %q", line)
			}
			edges = append(edges, edge{ia, get(b)})
		}
	}

	adj := make([][]int, len(ids))
	for _, e := range edges {
		adj[e.a] = append(adj[e.a], e.b)
		adj[e.b] = append(adj[e.b], e.a)
	}
	for i := range adj {
		slices.Sort(adj[i])
		adj[i] = slices.Compact(adj[i])
	}

	return adj, ids, nil
}

func distances(adj [][]int, start int) []int {
	dist := make([]int, len(adj))
	for i := range dist {
		dist[i] = -1
	}
	dist[start] = 0
	queue := []int{start}

	for head := 0; head < len(queue); head++ {
		v := queue[head]
		for _, u := range adj[v] {
			if dist[u] < 0 {
				dist[u] = dist[v] + 1
				queue = append(queue, u)
			}
		}
	}

	return dist
}

func layout(adj [][]int) (int, []point, error) {
	size := int(math.Round(math.Sqrt(float64(len(adj)))))
	if size*size != len(adj) {
		return 0, nil, fmt.Errorf("%d lights do not form a square grid", len(adj))
	}
	if size%2 == 0 {
		return 0, nil, fmt.Errorf("grid has no single middle light")
	}

	corner := -1
	for i := range adj {
		if len(adj[i]) == 2 {
			corner = i
			break
		}
	}
	if corner < 0 {
		return 0, nil, fmt.Errorf("no corner found")
	}

	edge := size - 1
	fromCorner := distances(adj, corner)
	other := -1
	for i := range adj {
		if i != corner && len(adj[i]) == 2 && fromCorner[i] == edge {
			other = i
			break
		}
	}
	if other < 0 {
		return 0, nil, fmt.Errorf("no adjacent corner found")
	}

	fromOther := distances(adj, other)
	coords := make([]point, len(adj))
	used := make([]bool, size*size)
	for i := range adj {
		r := (fromCorner[i] + fromOther[i] - edge) / 2
		c := (fromCorner[i] - fromOther[i] + edge) / 2
		if r < 0 || r >= size || c < 0 || c >= size {
			return 0, nil, fmt.Errorf("light %d maps outside the grid", i)
		}
		at := r*size + c
		if used[at] {
			return 0, nil, fmt.Errorf("duplicate coordinate (%d,%d)", r, c)
		}
		used[at] = true
		coords[i] = point{r, c}
	}

	return size, coords, nil
}

func place(coords []point, ids []int, id int, anchors [3]point) (point, error) {
	index := map[int]int{}
	for i, v := range ids {
		index[v] = i
	}

	p := [3]point{coords[index[1]], coords[index[2]], coords[index[3]]}
	q, ok := index[id]
	if !ok {
		return point{}, fmt.Errorf("light %d not found", id)
	}

	x1, y1 := p[1][0]-p[0][0], p[1][1]-p[0][1]
	x2, y2 := p[2][0]-p[0][0], p[2][1]-p[0][1]
	det := x1*y2 - x2*y1
	if det == 0 {
		return point{}, fmt.Errorf("anchor lights are collinear")
	}

	u1, v1 := anchors[1][0]-anchors[0][0], anchors[1][1]-anchors[0][1]
	u2, v2 := anchors[2][0]-anchors[0][0], anchors[2][1]-anchors[0][1]

	m00, ok0 := div(u1*y2-u2*y1, det)
	m01, ok1 := div(u2*x1-u1*x2, det)
	m10, ok2 := div(v1*y2-v2*y1, det)
	m11, ok3 := div(v2*x1-v1*x2, det)
	if !ok0 || !ok1 || !ok2 || !ok3 {
		return point{}, fmt.Errorf("coordinates are not a lattice isometry")
	}

	dx, dy := coords[q][0]-p[0][0], coords[q][1]-p[0][1]
	return point{
		anchors[0][0] + m00*dx + m01*dy,
		anchors[0][1] + m10*dx + m11*dy,
	}, nil
}

func div(a, b int) (int, bool) {
	if b < 0 {
		a, b = -a, -b
	}
	if a%b != 0 {
		return 0, false
	}
	return a / b, true
}
