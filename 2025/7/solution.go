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
	lines := strings.Split(content, "\n")
	beam := make(map[int]bool)
	beam[70] = true
	counter := 0
	for _, line := range lines {
		for i, char := range line {
			if string(char) == "^" && beam[i] {
				beam[i] = false
				beam[i+1] = true
				beam[i-1] = true
				counter++
			}
		}
	}
	fmt.Println("Solution for part one:", counter)
}

func partTwo(content string) {
	lines := strings.Split(content, "\n")
	beamCount := make(map[int]int)
	beamCount[70] = 1

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		newBeamCount := make(map[int]int)

		for pos, count := range beamCount {
			if pos >= 0 && pos < len(line) {
				if string(line[pos]) != "^" {
					newBeamCount[pos] += count
				}
			}
		}

		for i, char := range line {
			if string(char) == "^" && beamCount[i] > 0 {
				newBeamCount[i] -= beamCount[i]
				if newBeamCount[i] <= 0 {
					delete(newBeamCount, i)
				}
				newBeamCount[i+1] += beamCount[i]
				newBeamCount[i-1] += beamCount[i]
			}
		}

		beamCount = newBeamCount
	}

	totalTimelines := 0
	for _, count := range beamCount {
		totalTimelines += count
	}

	fmt.Println("Solution for part two:", totalTimelines)
}
