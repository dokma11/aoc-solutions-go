package main

import (
	"fmt"
	"os"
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
	counter := 0
	for _, char := range content {
		if char == '(' {
			counter++
		} else if char == ')' {
			counter--
		}
	}
	fmt.Println("Solution to part one:", counter)
}

func partTwo(content string) {
	counter := 0
	for i, char := range content {
		if char == '(' {
			counter++
		} else if char == ')' {
			counter--
		}

		if counter == -1 {
			fmt.Println("Solution to part two:", i+1)
			break
		}
	}
}
