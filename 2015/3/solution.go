package main

import (
	"fmt"
	"os"
)

type Coordinates struct {
	x, y int
}

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	partOne(string(inputData))
}

func partOne(content string) {
	m := make(map[Coordinates]int)
	// Starting coordinates are (0,0)
	c := Coordinates{0, 0}
	m[c]++
	for _, char := range content {
		if char == '^' {
			// up
			c.y++
			m[c]++
		} else if char == 'v' {
			// down
			c.y--
			m[c]++
		} else if char == '<' {
			// left
			c.x--
			m[c]++
		} else if char == '>' {
			// right
			c.x++
			m[c]++
		}
	}
	fmt.Println("Solution for part one:", len(m))
}
