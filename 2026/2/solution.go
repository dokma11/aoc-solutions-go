package main

import (
	"fmt"
	"os"
	"strings"
)

// r 0, o 1, y 2, g 3, b 4, v 5
var colorIndex = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	content := strings.TrimSpace(string(inputData))
	partOne(content)
	partTwo(content)
}

func partOne(content string) {
	sum := 0
	current := 'r'
	for _, char := range content {
		if colorIndex[current] < colorIndex[char] {
			sum += colorIndex[char] - colorIndex[current]
		} else if colorIndex[current] > colorIndex[char] {
			sum += 6 - colorIndex[current] + colorIndex[char]
		} else if colorIndex[current] == colorIndex[char] {
			sum += 6
		}
		current = char
	}
	fmt.Println("Part 1:", sum)
}

func partTwo(content string) {
	var counts [6]int
	for _, char := range content {
		counts[colorIndex[char]]++
	}

	sum := 0
	current := colorIndex['r']
	for range len(content) {
		for dist := 6; dist >= 1; dist-- {
			next := (current + dist) % 6
			if counts[next] > 0 {
				counts[next]--
				sum += dist
				current = next
				break
			}
		}
	}
	fmt.Println("Part 2:", sum)
}
