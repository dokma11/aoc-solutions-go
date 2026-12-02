package main

import (
	"fmt"
	"os"
)

// r 1
// o 2
// y 3
// g 4
// b 5
// v 6

// a -> current, b -> destination
// if a < b then steps = b - a
// if a > b then steps = 6 - a + b
// if a == b then steps = 6

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	partOne(string(inputData))
}

func partOne(content string) {
	colors := map[string]int{
		"r": 1,
		"o": 2,
		"y": 3,
		"g": 4,
		"b": 5,
		"v": 6,
	}

	sum := 0
	current := "r"
	for _, char := range content {
		if colors[string(current)] < colors[string(char)] {
			sum += colors[string(char)] - colors[string(current)]
		} else if colors[string(current)] > colors[string(char)] {
			sum += 6 - colors[string(current)] + colors[string(char)]
		} else if colors[string(current)] == colors[string(char)] {
			sum += 6
		}
		current = string(char)
	}
	fmt.Println(sum)
}
