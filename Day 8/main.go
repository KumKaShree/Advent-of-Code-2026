package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	var seed string
	var start, length int
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		line = strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, "Seed: "); ok {
			seed = value
		}
		if value, ok := strings.CutPrefix(line, "Password start: "); ok {
			start, err = strconv.Atoi(value)
		}
		if value, ok := strings.CutPrefix(line, "Password length: "); ok {
			length, err = strconv.Atoi(value)
		}
		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println("part 1:", extract(seed, start, length))
	fmt.Println("part 2:", extract(seed, start+100000000000000, length))
}

func extract(seed string, start, length int) string {
	var password strings.Builder
	for i := range length {
		password.WriteByte(byteAt(seed, int64(start-1+i)))
	}
	return password.String()
}

func byteAt(seed string, pos int64) byte {
	seedLen := int64(len(seed))
	for n := levelFor(seedLen, pos); n > 0; n = levelFor(seedLen, pos) {
		before := seedLen + n*(n-1)/2
		pos = 2*n - 2 - (pos - before)
	}
	return seed[pos]
}

func levelFor(seedLen, pos int64) int64 {
	if pos < seedLen {
		return 0
	}

	x := pos - seedLen
	n := int64((math.Sqrt(float64(8*x+1)) - 1) / 2)
	for seedLen+n*(n+1)/2 <= pos {
		n++
	}
	for n > 0 && seedLen+(n-1)*n/2 > pos {
		n--
	}
	return n
}
