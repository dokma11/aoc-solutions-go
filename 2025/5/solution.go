package main

import (
	"fmt"
	"os"
	"sort"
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

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	type Range struct {
		start, end int
	}
	ranges := make([]Range, 0)

	for _, line := range lines {
		if !strings.Contains(line, "-") {
			break
		}
		parts := strings.Split(line, "-")
		start, _ := strconv.Atoi(parts[0])
		end, _ := strconv.Atoi(parts[1])
		ranges = append(ranges, Range{start, end})
	}

	sort.Slice(ranges, func(i, j int) bool {
		return ranges[i].start < ranges[j].start
	})

	merged := []Range{ranges[0]}
	for i := 1; i < len(ranges); i++ {
		last := &merged[len(merged)-1]
		current := ranges[i]

		if current.start <= last.end+1 {
			if current.end > last.end {
				last.end = current.end
			}
		} else {
			merged = append(merged, current)
		}
	}

	count := 0
	for _, r := range merged {
		count += r.end - r.start + 1
	}

	fmt.Println("Solution for part two:", count)
}
