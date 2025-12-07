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
	lines := strings.Split(content, "\n")
	joltage := 0
	for _, line := range lines {
		largest := 0
		for i, _ := range line {
			for j := i + 1; j < len(line); j++ {
				iAsNum, _ := strconv.Atoi(string(line[i]))
				jAsNum, _ := strconv.Atoi(string(line[j]))
				sum := iAsNum*10 + jAsNum

				if sum > largest {
					largest = sum
				}
			}
		}
		joltage += largest
	}

	fmt.Println("Solution to part one:", joltage)
}

func partTwo(content string) {
	lines := strings.Split(content, "\n")
	joltage := 0

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		n := len(line)
		result := ""

		i := 0
		for len(result) < 12 {
			needed := 12 - len(result)
			remaining := n - i
			canSkip := remaining - needed

			bestIdx := i
			bestDigit := line[i]
			for j := i; j <= i+canSkip && j < n; j++ {
				if line[j] > bestDigit {
					bestDigit = line[j]
					bestIdx = j
				}
			}

			result += string(bestDigit)
			i = bestIdx + 1
		}

		largest, _ := strconv.Atoi(result)
		joltage += largest
	}

	fmt.Println("Solution to part two:", joltage)
}
