package main

import (
	"fmt"
	"log"
	"math"
	"math/big"
	"os"
	"sort"
	"strconv"
	"strings"
)

type instruction struct {
	reverse bool
	x       int64
	hasCond bool
	less    bool
	y       int64
}

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	prog, err := parseProgram(strings.Split(strings.TrimSpace(string(data)), "\n"))
	if err != nil {
		log.Fatal(err)
	}

	acc, err := execute(prog, 2026)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("part 1:", acc)
	fmt.Println("part 2:", countInputs(prog, 2026))
}

func parseProgram(lines []string) ([]instruction, error) {
	var prog []instruction
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		text := line
		var ins instruction
		if before, after, ok := strings.Cut(line, " if "); ok {
			text = before
			ins.hasCond = true
			if rest, ok := strings.CutPrefix(after, "acc < "); ok {
				ins.less = true
				y, err := strconv.ParseInt(rest, 10, 64)
				if err != nil {
					return nil, err
				}
				ins.y = y
			} else if rest, ok := strings.CutPrefix(after, "acc > "); ok {
				y, err := strconv.ParseInt(rest, 10, 64)
				if err != nil {
					return nil, err
				}
				ins.y = y
			} else {
				return nil, fmt.Errorf("bad condition %q", after)
			}
		}

		if rest, ok := strings.CutPrefix(text, "acc = acc + "); ok {
			x, err := strconv.ParseInt(rest, 10, 64)
			if err != nil {
				return nil, err
			}
			ins.x = x
		} else {
			rest, ok := strings.CutPrefix(text, "acc = ")
			if !ok {
				return nil, fmt.Errorf("bad instruction %q", line)
			}
			xText, ok := strings.CutSuffix(rest, " - acc")
			if !ok {
				return nil, fmt.Errorf("bad instruction %q", line)
			}
			x, err := strconv.ParseInt(xText, 10, 64)
			if err != nil {
				return nil, err
			}
			ins.reverse = true
			ins.x = x
		}
		prog = append(prog, ins)
	}
	return prog, nil
}

func execute(prog []instruction, acc int64) (int64, error) {
	for _, ins := range prog {
		if ins.hasCond {
			if ins.less && acc >= ins.y {
				continue
			}
			if !ins.less && acc <= ins.y {
				continue
			}
		}
		if ins.reverse {
			acc = ins.x - acc
		} else {
			acc += ins.x
		}
	}
	return acc, nil
}

type interval struct{ lo, hi int64 }



func satSub(a, b int64) int64 {
	if b > 0 && a < math.MinInt64+b {
		return math.MinInt64
	}
	if b < 0 && a > math.MaxInt64+b {
		return math.MaxInt64
	}
	return a - b
}

func countInputs(prog []instruction, target int64) *big.Int {
	set := []interval{{target, target}}

	for k := len(prog) - 1; k >= 0; k-- {
		ins := prog[k]
		var next []interval
		for _, cur := range set {
			var exec interval
			if ins.reverse {
				exec = interval{satSub(ins.x, cur.hi), satSub(ins.x, cur.lo)}
			} else {
				exec = interval{satSub(cur.lo, ins.x), satSub(cur.hi, ins.x)}
			}

			if !ins.hasCond {
				next = append(next, exec)
				continue
			}

			var trueDomain, falseDomain interval
			if ins.less {
				trueDomain = interval{math.MinInt64, ins.y - 1}
				falseDomain = interval{ins.y, math.MaxInt64}
			} else {
				trueDomain = interval{ins.y + 1, math.MaxInt64}
				falseDomain = interval{math.MinInt64, ins.y}
			}
			if v, ok := intersect(exec, trueDomain); ok {
				next = append(next, v)
			}
			if v, ok := intersect(cur, falseDomain); ok {
				next = append(next, v)
			}
		}
		set = mergeIntervals(next)
	}

	total := new(big.Int)
	for _, v := range set {
		length := new(big.Int).Sub(big.NewInt(v.hi), big.NewInt(v.lo))
		length.Add(length, big.NewInt(1))
		total.Add(total, length)
	}
	return total
}

func intersect(a, b interval) (interval, bool) {
	lo, hi := a.lo, a.hi
	if b.lo > lo {
		lo = b.lo
	}
	if b.hi < hi {
		hi = b.hi
	}
	if lo > hi {
		return interval{}, false
	}
	return interval{lo, hi}, true
}

func mergeIntervals(list []interval) []interval {
	if len(list) == 0 {
		return nil
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].lo != list[j].lo {
			return list[i].lo < list[j].lo
		}
		return list[i].hi < list[j].hi
	})

	out := []interval{list[0]}
	for _, cur := range list[1:] {
		last := &out[len(out)-1]
		if last.hi == math.MaxInt64 || cur.lo <= last.hi+1 {
			if cur.hi > last.hi {
				last.hi = cur.hi
			}
		} else {
			out = append(out, cur)
		}
	}
	return out
}
