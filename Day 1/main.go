package main

import (
	"fmt"
	"log"
	"os"
)

type frequency struct {
	id    int
	count int
}

const (
	answerCount = 3    // IDs per answer
	initialIDs  = 1024 // covers three-digit IDs without growing
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	counts := countIDs(data)
	bottom, top, ok := extremes(counts)
	if !ok {
		log.Fatal("need at least 3 distinct IDs")
	}

	fmt.Println("part 1:", product(top))
	fmt.Println("part 2:", product(bottom))
}

// countIDs tallies IDs in a slice; they are small, so this beats a map
func countIDs(data []byte) []int {
	counts := make([]int, initialIDs)
	for i := 0; i < len(data); {
		if !isDigit(data[i]) {
			i++
			continue
		}

		id := 0
		for i < len(data) && isDigit(data[i]) {
			id = id*10 + int(data[i]-'0')
			i++
		}
		if id >= len(counts) {
			counts = append(counts, make([]int, id+1-len(counts))...)
		}
		counts[id]++
	}
	return counts
}

func isDigit(b byte) bool { return '0' <= b && b <= '9' }

// extremes returns the three least and three most frequent IDs, ascending
func extremes(counts []int) (bottom, top [answerCount]frequency, ok bool) {
	nBottom, nTop := 0, 0

	for id, count := range counts {
		if count == 0 {
			continue
		}
		f := frequency{id: id, count: count}

		// keep the three least frequent
		if nBottom < answerCount {
			bottom[nBottom] = f
			nBottom++
			sortPrefix(&bottom, nBottom)
		} else if less(f, bottom[answerCount-1]) {
			bottom[answerCount-1] = f
			sortPrefix(&bottom, answerCount)
		}

		// keep the three most frequent
		if nTop < answerCount {
			top[nTop] = f
			nTop++
			sortPrefix(&top, nTop)
		} else if less(top[0], f) {
			top[0] = f
			sortPrefix(&top, answerCount)
		}
	}

	return bottom, top, nBottom == answerCount && nTop == answerCount
}

// less orders by count, then by ID, so ties have a fixed order
func less(a, b frequency) bool {
	if a.count != b.count {
		return a.count < b.count
	}
	return a.id < b.id
}

func sortPrefix(a *[answerCount]frequency, n int) {
	for i := 1; i < n; i++ {
		for j := i; j > 0 && less(a[j], a[j-1]); j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

func product(fs [answerCount]frequency) int {
	p := 1
	for _, f := range fs {
		p *= f.id
	}
	return p
}
