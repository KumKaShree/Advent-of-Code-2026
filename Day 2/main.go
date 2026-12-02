package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

const waypoints = "roygbv"

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	program := strings.TrimSpace(string(data))

	part1, err := travel(program)
	if err != nil {
		log.Fatal(err)
	}
	part2, err := rearrangedTravel(program)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("part 1:", part1)
	fmt.Println("part 2:", part2)
}

func travel(program string) (int, error) {
	pos, total := 0, 0

	for i := 0; i < len(program); i++ {
		target, err := colorIndex(program[i])
		if err != nil {
			return 0, err
		}

		// The next waypoint of this color may be in the next cycle.
		next := target
		if next <= pos {
			next += len(waypoints)
		}
		total += next - pos
		pos = target
	}

	return total, nil
}

func rearrangedTravel(program string) (int, error) {
	var counts [len(waypoints)]int
	for i := 0; i < len(program); i++ {
		target, err := colorIndex(program[i])
		if err != nil {
			return 0, err
		}
		counts[target]++
	}

	pos, total := 0, 0
	for range program {
		// Distances 6 down to 1 map one to one onto the six colors.
		for d := len(waypoints); d > 0; d-- {
			target := (pos + d) % len(waypoints)
			if counts[target] == 0 {
				continue
			}
			counts[target]--
			total += d
			pos = target
			break
		}
	}

	return total, nil
}

func colorIndex(c byte) (int, error) {
	i := strings.IndexByte(waypoints, c)
	if i < 0 {
		return 0, fmt.Errorf("invalid waypoint %q", c)
	}
	return i, nil
}
