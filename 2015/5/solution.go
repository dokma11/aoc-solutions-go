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
	counter := 0
	for _, line := range lines {
		vowelCounter := 0
		doubleAppearence := false
		unwantedAppearence := false
		for i, char := range line {
			if char == 'a' || char == 'e' || char == 'i' || char == 'o' || char == 'u' {
				vowelCounter++
			}

			if i != 0 && !doubleAppearence {
				if rune(line[i-1]) == char {
					doubleAppearence = true
				}
			}

			if i < len(line)-1 {
				nextChar := rune(line[i+1])

				if (char == 'a' && nextChar == 'b') ||
					(char == 'c' && nextChar == 'd') ||
					(char == 'p' && nextChar == 'q') ||
					(char == 'x' && nextChar == 'y') {
					unwantedAppearence = true
					break
				}
			}
		}

		if vowelCounter >= 3 && doubleAppearence && !unwantedAppearence {
			counter++
		}
	}
	fmt.Println("Solution to part one: ", counter)
}

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	counter := 0
	for _, line := range lines {
		doubleAppearence := false
		pairDoubleAppearence := false
		for i := 0; i < len(line)-2; i++ {
			if line[i] == line[i+2] {
				doubleAppearence = true
				break
			}
		}

		for i := 0; i < len(line)-3; i++ {
			pair := line[i : i+2]

			for j := i + 2; j < len(line)-1; j++ {
				if line[j:j+2] == pair {
					pairDoubleAppearence = true
					break
				}
			}

			if pairDoubleAppearence {
				break
			}
		}

		if doubleAppearence && pairDoubleAppearence {
			counter++
		}
	}
	fmt.Println("Solution to part two: ", counter)
}
