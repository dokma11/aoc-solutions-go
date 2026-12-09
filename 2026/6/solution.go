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

	graph := parseGraph(string(content))
	partOne(graph)
	partTwo(graph, map[int]point{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}, 2026)
}

type point struct {
	x, y int
}

func parseGraph(input string) map[int][]int {
	lines := strings.Split(strings.TrimSpace(input), "\n")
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
	return graph
}

func partOne(graph map[int][]int) {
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

func buildGridCoords(graph map[int][]int) map[int]point {
	start := -1
	for id, neighbors := range graph {
		if len(neighbors) == 2 {
			start = id
			break
		}
	}

	coords := make(map[int]point, len(graph))
	visited := make(map[int]bool, len(graph))

	row := []int{start}
	visited[start] = true
	coords[start] = point{0, 0}

	cur := graph[start][0]
	for {
		row = append(row, cur)
		visited[cur] = true
		coords[cur] = point{0, len(row) - 1}
		if len(graph[cur]) == 2 {
			break
		}
		for _, nb := range graph[cur] {
			if !visited[nb] && len(graph[nb]) < 4 {
				cur = nb
				break
			}
		}
	}

	for r := 1; ; r++ {
		nextRow := make([]int, 0, len(row))
		for c, above := range row {
			for _, nb := range graph[above] {
				if !visited[nb] {
					visited[nb] = true
					coords[nb] = point{r, c}
					nextRow = append(nextRow, nb)
					break
				}
			}
		}
		if len(nextRow) == 0 {
			break
		}
		row = nextRow
	}

	return coords
}

func partTwo(graph map[int][]int, known map[int]point, targetID int) {
	coords := buildGridCoords(graph)

	transforms := []func(point) point{
		func(p point) point { return point{p.x, p.y} },
		func(p point) point { return point{p.x, -p.y} },
		func(p point) point { return point{-p.x, p.y} },
		func(p point) point { return point{-p.x, -p.y} },
		func(p point) point { return point{p.y, p.x} },
		func(p point) point { return point{p.y, -p.x} },
		func(p point) point { return point{-p.y, p.x} },
		func(p point) point { return point{-p.y, -p.x} },
	}

	for _, tf := range transforms {
		p1 := tf(coords[1])
		dx := known[1].x - p1.x
		dy := known[1].y - p1.y

		ok := true
		for id, want := range known {
			got := tf(coords[id])
			if got.x+dx != want.x || got.y+dy != want.y {
				ok = false
				break
			}
		}
		if ok {
			p := tf(coords[targetID])
			fmt.Printf("%d,%d\n", p.x+dx, p.y+dy)
			return
		}
	}

	fmt.Println("no matching orientation found")
}
