package main

import (
	"fmt"
	"os"
	"strconv"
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

func solve(input string, iterations int) int {
	input = strings.TrimSpace(input)

	for iter := 0; iter < iterations; iter++ {
		var builder strings.Builder
		builder.Grow(len(input) * 2)

		for i := 0; i < len(input); i++ {
			counter := 1
			digit := input[i]

			for j := i + 1; j < len(input); j++ {
				if input[j] == digit {
					counter++
				} else {
					break
				}
			}

			i += counter - 1
			builder.WriteString(strconv.Itoa(counter))
			builder.WriteByte(digit)
		}

		input = builder.String()
	}

	return len(input)
}

func partOne(input string) {
	result := solve(input, 40)
	fmt.Println("Solution for part one:", result)
}

func partTwo(input string) {
	result := solve(input, 50)
	fmt.Println("Solution for part two:", result)
}
