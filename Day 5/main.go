package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type button struct {
	kind byte
	a, b int
}

const (
	appendDigit = 'a'
	multiply    = 'm'
	divide      = 'd'
	replace     = 'r'
	octal       = 'o'
	backspace   = 'k'
)

const maxScreen = 9999

func main() {
	data, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	var buttons []button
	for _, token := range strings.Fields(string(data)) {
		b, err := parseButton(token)
		if err != nil {
			log.Fatal(err)
		}
		buttons = append(buttons, b)
	}

	fmt.Println("part 1:", sumReachable(buttons, 3))
	fmt.Println("part 2:", sumAllReachable(buttons))
}

func sumReachable(buttons []button, presses int) int {
	seen := map[int]bool{0: true}
	current := []int{0}

	for step := 0; step < presses; step++ {
		next := make([]int, 0)
		for _, value := range current {
			for _, b := range buttons {
				produced := b.press(value)
				if !seen[produced] {
					seen[produced] = true
					next = append(next, produced)
				}
			}
		}
		current = next
	}

	sum := 0
	for value := range seen {
		sum += value
	}
	return sum
}

func sumAllReachable(buttons []button) int {
	seen := make([]bool, maxScreen+1)
	seen[0] = true
	queue := []int{0}
	sum := 0

	for head := 0; head < len(queue); head++ {
		value := queue[head]
		sum += value
		for _, b := range buttons {
			next := b.press(value)
			if next > maxScreen {
				continue
			}
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}

	return sum
}

func (b button) press(value int) int {
	switch b.kind {
	case appendDigit:
		if value == 0 {
			return b.a
		}
		scale := 10
		for x := b.a; x >= 10; x /= 10 {
			scale *= 10
		}
		return value*scale + b.a
	case multiply:
		return value * b.a
	case divide:
		return value / b.a
	case replace:
		s := strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(b.a), strconv.Itoa(b.b))
		n, _ := strconv.Atoi(s)
		return n
	case octal:
		s := strconv.FormatInt(int64(value), 8)
		n, _ := strconv.ParseInt(s, 10, 64)
		return int(n)
	case backspace:
		return value / 10
	}
	return value
}

func parseButton(token string) (button, error) {
	body, ok := strings.CutPrefix(token, "[")
	if !ok {
		return button{}, fmt.Errorf("bad button %q", token)
	}
	body, ok = strings.CutSuffix(body, "]")
	if !ok {
		return button{}, fmt.Errorf("bad button %q", token)
	}

	switch body {
	case "oct":
		return button{kind: octal}, nil
	case "bksp":
		return button{kind: backspace}, nil
	}

	if rest, ok := strings.CutPrefix(body, "*"); ok {
		n, err := strconv.Atoi(rest)
		if err != nil {
			return button{}, fmt.Errorf("bad button %q", token)
		}
		return button{kind: multiply, a: n}, nil
	}
	if rest, ok := strings.CutPrefix(body, "/"); ok {
		n, err := strconv.Atoi(rest)
		if err != nil {
			return button{}, fmt.Errorf("bad button %q", token)
		}
		return button{kind: divide, a: n}, nil
	}
	if a, b, ok := strings.Cut(body, "->"); ok {
		av, err := strconv.Atoi(a)
		if err != nil {
			return button{}, fmt.Errorf("bad button %q", token)
		}
		bv, err := strconv.Atoi(b)
		if err != nil {
			return button{}, fmt.Errorf("bad button %q", token)
		}
		return button{kind: replace, a: av, b: bv}, nil
	}

	n, err := strconv.Atoi(body)
	if err != nil {
		return button{}, fmt.Errorf("bad button %q", token)
	}
	return button{kind: appendDigit, a: n}, nil
}
