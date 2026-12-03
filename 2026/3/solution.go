package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	partOne(string(inputData))
}

func partOne(content string) {
	grid := strings.Split(strings.TrimSpace(content), "\n")

	counter := 0
	for r1 := range grid {
		for c1 := range grid[r1] {
			if grid[r1][c1] != '#' {
				continue
			}
			for d := 1; ; d++ {
				r2, c2 := r1+d, c1+d
				if r2 >= len(grid) || c2 >= len(grid[r1]) || c2 >= len(grid[r2]) {
					break
				}
				if grid[r1][c2] == '#' && grid[r2][c1] == '#' && grid[r2][c2] == '#' {
					counter++
				}
			}
		}
	}

	fmt.Println("Part 1:", counter)
}
