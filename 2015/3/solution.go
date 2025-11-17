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
	partTwo(string(inputData))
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

func partTwo(content string) {
	m := make(map[Coordinates]int)
	// Starting coordinates are (0,0)
	santasCoord := Coordinates{0, 0}
	m[santasCoord]++
	robotsCoord := Coordinates{0, 0}
	for i, char := range content {
		if i%2 == 0 {
			if char == '^' {
				// santa goes up
				santasCoord.y++
				m[santasCoord]++
			} else if char == 'v' {
				// santa goes down
				santasCoord.y--
				m[santasCoord]++
			} else if char == '<' {
				// santa goes left
				santasCoord.x--
				m[santasCoord]++
			} else if char == '>' {
				// santa goes right
				santasCoord.x++
				m[santasCoord]++
			}
		} else {
			if char == '^' {
				// robo-santa goes up
				robotsCoord.y++
				m[robotsCoord]++
			} else if char == 'v' {
				// robo-santa goes down
				robotsCoord.y--
				m[robotsCoord]++
			} else if char == '<' {
				// robo-santa goes left
				robotsCoord.x--
				m[robotsCoord]++
			} else if char == '>' {
				// robo-santa goes right
				robotsCoord.x++
				m[robotsCoord]++
			}
		}
	}
	fmt.Println("Solution for part two:", len(m))
}
