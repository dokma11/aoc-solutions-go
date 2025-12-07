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

func partOne(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	counter := 0
	currentPosition := 50
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		direction := line[0]
		num, err := strconv.Atoi(line[1:])
		if err != nil {
			fmt.Println("Error parsing number:", err)
			continue
		}

		if direction == 'L' {
			currentPosition = (currentPosition - num) % 100
			if currentPosition < 0 {
				currentPosition += 100
			}
		} else if direction == 'R' {
			currentPosition = (currentPosition + num) % 100
		}

		if currentPosition == 0 {
			counter++
		}
	}

	fmt.Println("Solution to part one:", counter)
}

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	counter := 0
	currentPosition := 50

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		direction := line[0]
		num, err := strconv.Atoi(line[1:])
		if err != nil {
			fmt.Println("Error parsing number:", err)
			continue
		}

		if direction == 'L' {
			if currentPosition > 0 {
				if num >= currentPosition {
					counter += 1 + (num-currentPosition)/100
				}
			} else {
				counter += num / 100
			}

			currentPosition = (currentPosition - num) % 100
			if currentPosition < 0 {
				currentPosition += 100
			}
		} else if direction == 'R' {
			if currentPosition > 0 {
				if num >= 100-currentPosition {
					counter += 1 + (num-(100-currentPosition))/100
				}
			} else {
				counter += num / 100
			}

			currentPosition = (currentPosition + num) % 100
		}
	}

	fmt.Println("Solution to part two:", counter)
}
