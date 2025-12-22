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
	partTwo(string(inputData))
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

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	redTiles := make([]struct{ x, y int }, 0)
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])
		redTiles = append(redTiles, struct{ x, y int }{x, y})
	}

	isInsidePolygon := func(x, y int) bool {
		crossings := 0
		for i := 0; i < len(redTiles); i++ {
			next := (i + 1) % len(redTiles)
			x1, y1 := redTiles[i].x, redTiles[i].y
			x2, y2 := redTiles[next].x, redTiles[next].y

			if (y1 <= y && y < y2) || (y2 <= y && y < y1) {
				xIntersect := x1 + (x2-x1)*(y-y1)/(y2-y1)
				if xIntersect > x {
					crossings++
				}
			}
		}
		return crossings%2 == 1
	}

	isOnBoundary := func(x, y int) bool {
		for i := 0; i < len(redTiles); i++ {
			next := (i + 1) % len(redTiles)
			x1, y1 := redTiles[i].x, redTiles[i].y
			x2, y2 := redTiles[next].x, redTiles[next].y

			if x1 == x2 && x == x1 {
				minY, maxY := y1, y2
				if minY > maxY {
					minY, maxY = maxY, minY
				}
				if y >= minY && y <= maxY {
					return true
				}
			} else if y1 == y2 && y == y1 {
				minX, maxX := x1, x2
				if minX > maxX {
					minX, maxX = maxX, minX
				}
				if x >= minX && x <= maxX {
					return true
				}
			}
		}
		return false
	}

	isValid := func(x, y int) bool {
		for _, tile := range redTiles {
			if tile.x == x && tile.y == y {
				return true
			}
		}
		return isOnBoundary(x, y) || isInsidePolygon(x, y)
	}

	maxArea := 0
	for i := 0; i < len(redTiles); i++ {
		for j := i + 1; j < len(redTiles); j++ {
			x1, y1 := redTiles[i].x, redTiles[i].y
			x2, y2 := redTiles[j].x, redTiles[j].y

			if x1 == x2 || y1 == y2 {
				continue
			}

			if !isValid(x1, y2) || !isValid(x2, y1) {
				continue
			}

			minX, maxX := x1, x2
			if minX > maxX {
				minX, maxX = maxX, minX
			}
			minY, maxY := y1, y2
			if minY > maxY {
				minY, maxY = maxY, minY
			}

			valid := true
			for _, tile := range redTiles {
				if tile.x >= minX && tile.x <= maxX && tile.y >= minY && tile.y <= maxY {
					if !isValid(tile.x, tile.y) {
						valid = false
						break
					}
				}
			}

			if valid {
				xRange := maxX - minX
				yRange := maxY - minY
				xSamples := xRange / 50
				if xSamples < 20 {
					xSamples = 20
				}
				ySamples := yRange / 50
				if ySamples < 20 {
					ySamples = 20
				}

				for k := 0; k <= xSamples && valid; k++ {
					x := minX + k*xRange/xSamples
					if !isValid(x, minY) || !isValid(x, maxY) {
						valid = false
						break
					}
				}

				for k := 0; k <= ySamples && valid; k++ {
					y := minY + k*yRange/ySamples
					if !isValid(minX, y) || !isValid(maxX, y) {
						valid = false
						break
					}
				}
			}

			if valid {
				area := (maxX - minX + 1) * (maxY - minY + 1)
				if area > maxArea {
					maxArea = area
				}
			}
		}
	}

	fmt.Println("Solution for part two:", maxArea)
}
