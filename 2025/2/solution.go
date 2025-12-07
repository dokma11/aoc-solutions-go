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
	ranges := strings.Split(content, ",")
	counter := 0
	for _, rng := range ranges {
		parts := strings.Split(rng, "-")

		startNum, _ := strconv.Atoi(parts[0])
		endNum, _ := strconv.Atoi(parts[1])

		for i := startNum; i <= endNum; i++ {
			if len(strconv.Itoa(i))%2 != 0 {
				continue
			}

			iAsString := strconv.Itoa(i)
			if len(iAsString) == 2 {
				if iAsString[0] == iAsString[1] {
					counter += i
				}
			}

			if len(iAsString) == 4 {
				if iAsString[:2] == iAsString[2:] {
					counter += i
				}
			}

			if len(iAsString) == 6 {
				if iAsString[:3] == iAsString[3:] {
					counter += i
				}
			}

			if len(iAsString) == 8 {
				if iAsString[:4] == iAsString[4:] {
					counter += i
				}
			}

			if len(iAsString) == 10 {
				if iAsString[:5] == iAsString[5:] {
					counter += i
				}
			}
		}
	}

	fmt.Println("Solution to part one: ", counter)
}

func partTwo(content string) {
	ranges := strings.Split(content, ",")
	counter := 0
	for _, rng := range ranges {
		parts := strings.Split(strings.TrimSpace(rng), "-")

		startNum, _ := strconv.Atoi(parts[0])
		endNum, _ := strconv.Atoi(parts[1])

		for i := startNum; i <= endNum; i++ {
			iAsString := strconv.Itoa(i)
			if isRepeatingPattern(iAsString) {
				counter += i
			}
		}
	}

	fmt.Println("Solution to part two:", counter)
}

func isRepeatingPattern(s string) bool {
	n := len(s)
	for patternLen := 1; patternLen <= n/2; patternLen++ {
		if n%patternLen == 0 {
			pattern := s[:patternLen]
			isValid := true
			for j := patternLen; j < n; j += patternLen {
				if s[j:j+patternLen] != pattern {
					isValid = false
					break
				}
			}
			if isValid {
				return true
			}
		}
	}
	return false
}
