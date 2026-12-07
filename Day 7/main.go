package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
)

type coord struct{ x, y *big.Rat }

type relation struct {
	kind               byte
	name, other, third string
	dx, dy             int64
	x, y               int64
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	rels, err := parse(string(data))
	if err != nil {
		log.Fatal(err)
	}
	known := solve(rels)

	shovel, ok := known["SHOVEL"]
	if !ok {
		log.Fatal("SHOVEL location is unknown")
	}
	x, err := linearPosition(rels, "X")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("part 1: %s,%s\n", shovel.x.RatString(), shovel.y.RatString())
	fmt.Printf("part 2: %d,%d\n", x[0], x[1])
}

func parse(text string) ([]relation, error) {
	var rels []relation

	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 || fields[1] != "is" {
			return nil, fmt.Errorf("bad line %q", line)
		}

		switch {
		case len(fields) == 4 && fields[2] == "at":
			x, y, err := parsePair(fields[3])
			if err != nil {
				return nil, fmt.Errorf("bad line %q", line)
			}
			rels = append(rels, relation{kind: 'a', name: fields[0], x: x, y: y})

		case len(fields) == 5 && fields[3] == "from":
			dx, dy, err := parsePair(fields[2])
			if err != nil {
				return nil, fmt.Errorf("bad line %q", line)
			}
			rels = append(rels, relation{kind: 'o', name: fields[0], other: fields[4], dx: dx, dy: dy})

		case len(fields) == 6 && fields[2] == "between" && fields[4] == "and":
			rels = append(rels, relation{kind: 'm', name: fields[0], other: fields[3], third: fields[5]})

		default:
			return nil, fmt.Errorf("bad line %q", line)
		}
	}

	return rels, nil
}

func parsePair(s string) (int64, int64, error) {
	a, b, ok := strings.Cut(s, ",")
	if !ok {
		return 0, 0, fmt.Errorf("bad pair %q", s)
	}
	x, err := strconv.ParseInt(a, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	y, err := strconv.ParseInt(b, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return x, y, nil
}

func solve(rels []relation) map[string]coord {
	known := map[string]coord{}
	byName := map[string][]int{}

	add := func(name string, i int) {
		if name != "" {
			byName[name] = append(byName[name], i)
		}
	}
	for i, r := range rels {
		add(r.name, i)
		add(r.other, i)
		add(r.third, i)
	}

	queue := make([]int, len(rels))
	for i := range queue {
		queue[i] = i
	}

	set := func(name string, p coord) {
		if _, ok := known[name]; ok {
			return
		}
		known[name] = p
		queue = append(queue, byName[name]...)
	}

	for head := 0; head < len(queue); head++ {
		r := &rels[queue[head]]

		switch r.kind {
		case 'a':
			if _, ok := known[r.name]; !ok {
				set(r.name, coord{rat(r.x), rat(r.y)})
			}

		case 'o':
			x, okX := known[r.other]
			y, okY := known[r.name]
			switch {
			case okX && !okY:
				set(r.name, shifted(x, r.dx, r.dy))
			case okY && !okX:
				set(r.other, shifted(y, -r.dx, -r.dy))
			}

		case 'm':
			z, okZ := known[r.name]
			x, okX := known[r.other]
			y, okY := known[r.third]
			switch {
			case okX && okY && !okZ:
				set(r.name, midpoint(x, y))
			case okZ && okX && !okY:
				set(r.third, reflected(z, x))
			case okZ && okY && !okX:
				set(r.other, reflected(z, y))
			}
		}
	}

	return known
}

func rat(v int64) *big.Rat {
	return new(big.Rat).SetInt64(v)
}

func shifted(p coord, dx, dy int64) coord {
	return coord{
		x: new(big.Rat).Add(p.x, rat(dx)),
		y: new(big.Rat).Add(p.y, rat(dy)),
	}
}

func midpoint(a, b coord) coord {
	return coord{
		x: new(big.Rat).Quo(new(big.Rat).Add(a.x, b.x), rat(2)),
		y: new(big.Rat).Quo(new(big.Rat).Add(a.y, b.y), rat(2)),
	}
}

func reflected(z, a coord) coord {
	return coord{
		x: new(big.Rat).Sub(new(big.Rat).Mul(z.x, rat(2)), a.x),
		y: new(big.Rat).Sub(new(big.Rat).Mul(z.y, rat(2)), a.y),
	}
}

func componentNames(rels []relation, start string) []string {
	adj := map[string][]string{}
	link := func(a, b string) {
		if a != "" && b != "" {
			adj[a] = append(adj[a], b)
			adj[b] = append(adj[b], a)
		}
	}
	for _, r := range rels {
		link(r.name, r.other)
		link(r.name, r.third)
		link(r.other, r.third)
	}

	seen := map[string]bool{start: true}
	queue := []string{start}
	for head := 0; head < len(queue); head++ {
		for _, name := range adj[queue[head]] {
			if !seen[name] {
				seen[name] = true
				queue = append(queue, name)
			}
		}
	}

	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

type dsu struct {
	parent []int
	ox, oy []int64
}

func newDSU(n int) *dsu {
	d := &dsu{parent: make([]int, n), ox: make([]int64, n), oy: make([]int64, n)}
	for i := range d.parent {
		d.parent[i] = i
	}
	return d
}

func (d *dsu) find(i int) (int, int64, int64) {
	if d.parent[i] == i {
		return i, 0, 0
	}
	root, ox, oy := d.find(d.parent[i])
	d.parent[i] = root
	d.ox[i] += ox
	d.oy[i] += oy
	return root, d.ox[i], d.oy[i]
}

// union records coord(j) = coord(i) + (dx, dy).
func (d *dsu) union(i, j int, dx, dy int64) bool {
	ri, xi, yi := d.find(i)
	rj, xj, yj := d.find(j)
	if ri == rj {
		return xj == xi+dx && yj == yi+dy
	}
	d.parent[rj] = ri
	d.ox[rj] = xi + dx - xj
	d.oy[rj] = yi + dy - yj
	return true
}

func linearPosition(rels []relation, target string) ([2]int, error) {
	names := componentNames(rels, target)
	index := make(map[string]int, len(names))
	for i, name := range names {
		index[name] = i
	}

	d := newDSU(len(names))
	for _, r := range rels {
		if r.kind != 'o' {
			continue
		}
		i, ok := index[r.name]
		if !ok {
			continue
		}
		if !d.union(index[r.other], i, r.dx, r.dy) {
			return [2]int{}, fmt.Errorf("contradictory offset at %s", r.name)
		}
	}

	roots := make([]int, len(names))
	for i := range names {
		root, _, _ := d.find(i)
		roots[i] = root
	}
	groupOf := make(map[int]int, len(names))
	groups := 0
	for i := range names {
		if _, ok := groupOf[roots[i]]; !ok {
			groupOf[roots[i]] = groups
			groups++
		}
	}

	rootInfo := func(i int) (int, int64, int64) {
		root, ox, oy := d.find(i)
		return groupOf[root], ox, oy
	}

	targetIndex, ok := index[target]
	if !ok {
		return [2]int{}, fmt.Errorf("%s not found", target)
	}
	targetGroup, targetX, targetY := rootInfo(targetIndex)

	known := map[int][2]int64{}
	for _, r := range rels {
		if r.kind != 'a' {
			continue
		}
		i, ok := index[r.name]
		if !ok {
			continue
		}
		g, ox, oy := rootInfo(i)
		value := [2]int64{r.x - ox, r.y - oy}
		if prev, seen := known[g]; seen {
			if prev != value {
				return [2]int{}, fmt.Errorf("contradictory anchor at %s", r.name)
			}
		}
		known[g] = value
	}

	if value, ok := known[targetGroup]; ok {
		return [2]int{
			int(value[0] + targetX),
			int(value[1] + targetY),
		}, nil
	}

	column := make([]int, groups)
	for i := range column {
		column[i] = -1
	}
	unknown := 0
	for g := 0; g < groups; g++ {
		if _, ok := known[g]; !ok {
			column[g] = unknown
			unknown++
		}
	}

	var rows [][]float64
	for _, r := range rels {
		if r.kind != 'm' {
			continue
		}
		i, ok := index[r.name]
		if !ok {
			continue
		}

		gz, ozx, ozy := rootInfo(i)
		gx, oxx, oxy := rootInfo(index[r.other])
		gy, oyx, oyy := rootInfo(index[r.third])

		row := make([]float64, unknown+2)
		rhs := [2]int64{oxx + oyx - 2*ozx, oxy + oyy - 2*ozy}
		terms := [3]struct {
			group int
			coeff int64
		}{{gz, 2}, {gx, -1}, {gy, -1}}
		for _, t := range terms {
			if value, ok := known[t.group]; ok {
				rhs[0] -= t.coeff * value[0]
				rhs[1] -= t.coeff * value[1]
			} else {
				row[column[t.group]] += float64(t.coeff)
			}
		}

		empty := true
		for c := 0; c < unknown; c++ {
			if row[c] != 0 {
				empty = false
				break
			}
		}
		if empty {
			if rhs[0] != 0 || rhs[1] != 0 {
				return [2]int{}, fmt.Errorf("inconsistent relation at %s", r.name)
			}
			continue
		}
		row[unknown] = float64(rhs[0])
		row[unknown+1] = float64(rhs[1])
		rows = append(rows, row)
	}

	pivotRow := 0
	pivots := map[int]int{}
	for col := 0; col < unknown && pivotRow < len(rows); col++ {
		best := pivotRow
		for r := pivotRow + 1; r < len(rows); r++ {
			if math.Abs(rows[r][col]) > math.Abs(rows[best][col]) {
				best = r
			}
		}
		if math.Abs(rows[best][col]) < 1e-9 {
			continue
		}

		rows[pivotRow], rows[best] = rows[best], rows[pivotRow]
		pivot := rows[pivotRow][col]
		for c := col; c < unknown+2; c++ {
			rows[pivotRow][c] /= pivot
		}
		for r := 0; r < len(rows); r++ {
			if r == pivotRow {
				continue
			}
			factor := rows[r][col]
			if factor == 0 {
				continue
			}
			for c := col; c < unknown+2; c++ {
				rows[r][c] -= factor * rows[pivotRow][c]
			}
		}
		pivots[col] = pivotRow
		pivotRow++
	}

	targetColumn := column[targetGroup]
	row, ok := pivots[targetColumn]
	if !ok {
		return [2]int{}, fmt.Errorf("%s has no fixed value", target)
	}
	for col := 0; col < unknown; col++ {
		if _, isPivot := pivots[col]; isPivot {
			continue
		}
		if math.Abs(rows[row][col]) > 1e-7 {
			return [2]int{}, fmt.Errorf("%s is not uniquely determined", target)
		}
	}

	result := [2]int{}
	for axis, offset := range [2]int64{targetX, targetY} {
		value := rows[row][unknown+axis] + float64(offset)
		rounded := math.Round(value)
		if math.Abs(value-rounded) > 1e-6 {
			return [2]int{}, fmt.Errorf("%s is not an integer coordinate", target)
		}
		result[axis] = int(rounded)
	}
	return result, nil
}
