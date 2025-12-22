package main

import (
	"fmt"
	"math"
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
	area := 0
	for i := 0; i < len(lines); i++ {
		if lines[i] == "" {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if lines[j] == "" {
				continue
			}
			firstCoord := strings.Split(lines[i], ",")
			secondCoord := strings.Split(lines[j], ",")

			x1, _ := strconv.Atoi(firstCoord[0])
			y1, _ := strconv.Atoi(firstCoord[1])
			x2, _ := strconv.Atoi(secondCoord[0])
			y2, _ := strconv.Atoi(secondCoord[1])

			areaTemp := int((math.Abs(float64(x2-x1)) + 1) * (math.Abs(float64(y2-y1)) + 1))
			if areaTemp > area {
				area = areaTemp
			}
		}
	}

	fmt.Println("Solution for part one:", area)
}
