package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	partOne(string(content))
}

func partOne(input string) {
	lines := strings.Split(input, "\n")

	graph := make(map[int][]int)
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, "-")
		from, _ := strconv.Atoi(parts[0])
		for _, s := range strings.Split(parts[1], ",") {
			to, _ := strconv.Atoi(s)
			graph[from] = append(graph[from], to)
			graph[to] = append(graph[to], from)
		}
	}

	queue := []int{}
	seen := make(map[int]bool)

	for id, neighbors := range graph {
		if len(neighbors) < 4 {
			queue = append(queue, id)
			seen[id] = true
		}
	}

	last := 0
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		last = cur

		for _, next := range graph[cur] {
			if !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}

	fmt.Println(last)
}
