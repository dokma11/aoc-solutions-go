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
	lines := strings.Split(strings.TrimSpace(content), "\n")
	accessible := 0
	for row := 0; row < len(lines); row++ {
		for col := 0; col < len(lines[row]); col++ {
			if lines[row][col] == '@' {
				adjacentCount := 0

				directions := [][2]int{
					{-1, -1}, {-1, 0}, {-1, 1},
					{0, -1}, {0, 1},
					{1, -1}, {1, 0}, {1, 1},
				}

				for _, dir := range directions {
					newRow := row + dir[0]
					newCol := col + dir[1]

					if newRow >= 0 && newRow < len(lines) &&
						newCol >= 0 && newCol < len(lines[newRow]) &&
						lines[newRow][newCol] == '@' {
						adjacentCount++
					}
				}

				if adjacentCount < 4 {
					accessible++
				}
			}
		}
	}

	fmt.Println("Solution to part one:", accessible)
}
