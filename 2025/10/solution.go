package main

import (
	"fmt"
	"os"
	"regexp"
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
}

func partOne(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	totalPresses := 0

	for _, line := range lines {
		if line == "" {
			continue
		}
		presses := solveMachine(line)
		totalPresses += presses
	}

	fmt.Printf("Total button presses (Part 1): %d\n", totalPresses)
}

func solveMachine(line string) int {
	indicatorRe := regexp.MustCompile(`\[([.#]+)\]`)
	indicatorMatch := indicatorRe.FindStringSubmatch(line)
	if len(indicatorMatch) < 2 {
		return 0
	}
	indicator := indicatorMatch[1]
	numLights := len(indicator)

	target := make([]int, numLights)
	for i, ch := range indicator {
		if ch == '#' {
			target[i] = 1
		}
	}

	buttonRe := regexp.MustCompile(`\(([0-9,]+)\)`)
	buttonMatches := buttonRe.FindAllStringSubmatch(line, -1)

	buttons := make([][]int, 0)
	for _, match := range buttonMatches {
		if len(match) < 2 {
			continue
		}
		lightIndices := strings.Split(match[1], ",")
		button := make([]int, numLights)
		for _, idxStr := range lightIndices {
			idx, err := strconv.Atoi(idxStr)
			if err == nil && idx < numLights {
				button[idx] = 1
			}
		}
		buttons = append(buttons, button)
	}

	minPresses := numLights + 1
	numButtons := len(buttons)

	for mask := 0; mask < (1 << numButtons); mask++ {
		state := make([]int, numLights)
		presses := 0

		for i := 0; i < numButtons; i++ {
			if mask&(1<<i) != 0 {
				presses++
				for j := 0; j < numLights; j++ {
					state[j] ^= buttons[i][j]
				}
			}
		}

		matches := true
		for i := 0; i < numLights; i++ {
			if state[i] != target[i] {
				matches = false
				break
			}
		}

		if matches && presses < minPresses {
			minPresses = presses
		}
	}

	if minPresses == numLights+1 {
		minPresses = 0
	}

	return minPresses
}
