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
	lines := strings.SplitSeq(content, "\n")
	counter := 0
	for line := range lines {
		if line == "" {
			continue
		}
		dimensions := strings.Split(line, "x")
		length, _ := strconv.Atoi(dimensions[0])
		width, _ := strconv.Atoi(dimensions[1])
		height, _ := strconv.Atoi(dimensions[2])
		area := calculateSurfaceArea(length, width, height)
		smallestArea := calculateSmallestSizeArea(length, width, height)
		counter += area + smallestArea
	}
	fmt.Println("Solution for part one:", counter)
}

func calculateSurfaceArea(length, width, height int) int {
	return 2 * (length*width + width*height + height*length)
}

func calculateSmallestSizeArea(length, width, height int) int {
	return min(length*width, width*height, height*length)
}

func min(a, b, c int) int {
	if a < b && a < c {
		return a
	}
	if b < c {
		return b
	}
	return c
}

func partTwo(content string) {
	lines := strings.SplitSeq(content, "\n")
	counter := 0
	for line := range lines {
		if line == "" {
			continue
		}
		dimensions := strings.Split(line, "x")
		length, _ := strconv.Atoi(dimensions[0])
		width, _ := strconv.Atoi(dimensions[1])
		height, _ := strconv.Atoi(dimensions[2])
		counter += calc(length, width, height) + length*width*height
	}
	fmt.Println("Solution for part two:", counter)
}

func calc(length, width, height int) int {
	if length >= width && length >= height {
		return 2 * (width + height)
	} else if width >= length && width >= height {
		return 2 * (length + height)
	} else {
		return 2 * (length + width)
	}
}
