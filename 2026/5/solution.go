package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type state struct {
	value   int
	presses int
}

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	partOne(string(content))
	partTwo(string(content))
}

func partOne(input string) {
	buttons := strings.Fields(strings.TrimSpace(input))

	queue := []state{{value: 0, presses: 0}}
	seen := map[int]bool{0: true}
	reachable := map[int]bool{0: true}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur.presses == 3 {
			continue
		}

		for _, button := range buttons {
			next := action(button, cur.value)
			reachable[next] = true
			if !seen[next] {
				seen[next] = true
				queue = append(queue, state{next, cur.presses + 1})
			}
		}
	}

	sum := 0
	for n := range reachable {
		sum += n
	}
	fmt.Println("Part 1:", sum)
}

func partTwo(input string) {
	buttons := strings.Fields(strings.TrimSpace(input))

	queue := []state{{value: 0, presses: 0}}
	seen := map[int]bool{0: true}
	reachable := map[int]bool{0: true}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for _, button := range buttons {
			next := action(button, cur.value)
			if digitCount(next) > 4 {
				next = cur.value
			}
			reachable[next] = true
			if !seen[next] {
				seen[next] = true
				queue = append(queue, state{next, cur.presses + 1})
			}
		}
	}

	sum := 0
	for n := range reachable {
		sum += n
	}
	fmt.Println("Part 2:", sum)
}

func action(button string, value int) int {
	inner := strings.TrimSuffix(strings.TrimPrefix(button, "["), "]")

	switch {
	// [oct]
	case inner == "oct":
		return parseInt(strconv.FormatInt(int64(value), 8))

	// [bksp]
	case inner == "bksp":
		s := strconv.Itoa(value)
		if len(s) <= 1 {
			return 0
		}
		return parseInt(s[:len(s)-1])

	// [*A]
	case strings.HasPrefix(inner, "*"):
		return value * parseInt(inner[1:])

	// [/A]
	case strings.HasPrefix(inner, "/"):
		return value / parseInt(inner[1:])

	// [A->B]
	case strings.Contains(inner, "->"):
		parts := strings.Split(inner, "->")
		from, to := parts[0], parts[1]
		s := strings.ReplaceAll(strconv.Itoa(value), from, to)
		return parseInt(s)

	// [A]
	default:
		a := parseInt(inner)
		if value == 0 {
			return a
		}
		return parseInt(strconv.Itoa(value) + inner)
	}
}

func parseInt(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return n
}

func digitCount(n int) int {
	return len(strconv.Itoa(n))
}
