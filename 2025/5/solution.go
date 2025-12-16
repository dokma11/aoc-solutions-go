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
}

func partOne(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	ranges := make([]string, 0)
	ids := make([]int, 0)
	for _, line := range lines {
		if strings.Contains(line, "-") {
			ranges = append(ranges, line)
		} else {
			id, _ := strconv.Atoi(line)
			ids = append(ids, id)
		}
	}

	counter := 0
	for _, id := range ids {
		for _, rangeStr := range ranges {
			start, _ := strconv.Atoi(strings.Split(rangeStr, "-")[0])
			end, _ := strconv.Atoi(strings.Split(rangeStr, "-")[1])
			if id >= start && id <= end {
				counter++
				break
			}
		}
	}

	fmt.Println("Solution for part one:", counter)
}
