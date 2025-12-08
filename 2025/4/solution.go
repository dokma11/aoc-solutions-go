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
	partTwo(string(inputData))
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

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(line)
	}

	totalRemoved := 0

	for {
		accessible := findAccessibleRolls(grid)

		if len(accessible) == 0 {
			break
		}

		for _, pos := range accessible {
			grid[pos[0]][pos[1]] = '.'
			totalRemoved++
		}
	}

	fmt.Println("Solution to part two:", totalRemoved)
}

func findAccessibleRolls(grid [][]byte) [][2]int {
	accessible := [][2]int{}

	for row := 0; row < len(grid); row++ {
		for col := 0; col < len(grid[row]); col++ {
			if grid[row][col] == '@' {
				adjacentCount := 0

				directions := [][2]int{
					{-1, -1}, {-1, 0}, {-1, 1},
					{0, -1}, {0, 1},
					{1, -1}, {1, 0}, {1, 1},
				}

				for _, dir := range directions {
					newRow := row + dir[0]
					newCol := col + dir[1]

					if newRow >= 0 && newRow < len(grid) &&
						newCol >= 0 && newCol < len(grid[newRow]) &&
						grid[newRow][newCol] == '@' {
						adjacentCount++
					}
				}

				if adjacentCount < 4 {
					accessible = append(accessible, [2]int{row, col})
				}
			}
		}
	}

	return accessible
}
