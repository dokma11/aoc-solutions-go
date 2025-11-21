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
	memoryCharactersCounter := 0
	stringCharactersCounter := 0
	for _, line := range lines {
		memoryCharactersCounter += len(line)

		stringCharactersLength := len(line) - 2
		for i := 0; i < len(line); i++ {
			if line[i] == '\\' {
				if line[i+1] == 'x' {
					stringCharactersLength -= 3
				} else {
					stringCharactersLength -= 1
					i++
				}
			}
		}

		stringCharactersCounter += stringCharactersLength
	}

	fmt.Println("Solution for part one:", memoryCharactersCounter-stringCharactersCounter)
}

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	originalLength := 0
	encodedLength := 0

	for _, line := range lines {
		originalLength += len(line)

		encoded := len(line) + 2

		for i := 0; i < len(line); i++ {
			if line[i] == '\\' || line[i] == '"' {
				encoded++
			}
		}

		encodedLength += encoded
	}

	fmt.Println("Solution for part two:", encodedLength-originalLength)
}
