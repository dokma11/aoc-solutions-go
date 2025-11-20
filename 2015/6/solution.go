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

type Coordinates struct {
	x, y int
}

func partOne(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	grid := make(map[Coordinates]bool)
	for _, line := range lines {
		words := strings.Split(line, " ")
		for _, word := range words {
			if word == "toggle" {
				startingCoordinates := strings.Split(words[1], ",")
				x1, _ := strconv.Atoi(startingCoordinates[0])
				y1, _ := strconv.Atoi(startingCoordinates[1])

				endingCoordinates := strings.Split(words[3], ",")
				x2, _ := strconv.Atoi(endingCoordinates[0])
				y2, _ := strconv.Atoi(endingCoordinates[1])

				for x := x1; x <= x2; x++ {
					for y := y1; y <= y2; y++ {
						grid[Coordinates{x, y}] = !grid[Coordinates{x, y}]
					}
				}
			} else if word == "turn" && words[1] == "on" {
				startingCoordinates := strings.Split(words[2], ",")
				x1, _ := strconv.Atoi(startingCoordinates[0])
				y1, _ := strconv.Atoi(startingCoordinates[1])

				endingCoordinates := strings.Split(words[4], ",")
				x2, _ := strconv.Atoi(endingCoordinates[0])
				y2, _ := strconv.Atoi(endingCoordinates[1])

				for x := x1; x <= x2; x++ {
					for y := y1; y <= y2; y++ {
						grid[Coordinates{x, y}] = true
					}
				}
			} else if word == "turn" && words[1] == "off" {
				startingCoordinates := strings.Split(words[2], ",")
				x1, _ := strconv.Atoi(startingCoordinates[0])
				y1, _ := strconv.Atoi(startingCoordinates[1])

				endingCoordinates := strings.Split(words[4], ",")
				x2, _ := strconv.Atoi(endingCoordinates[0])
				y2, _ := strconv.Atoi(endingCoordinates[1])

				for x := x1; x <= x2; x++ {
					for y := y1; y <= y2; y++ {
						grid[Coordinates{x, y}] = false
					}
				}
			}
		}
	}

	counter := 0
	for _, lit := range grid {
		if lit {
			counter++
		}
	}

	fmt.Println("Solution to part one: ", counter)
}

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	grid := make(map[Coordinates]int)
	for _, line := range lines {
		words := strings.Split(line, " ")
		for _, word := range words {
			if word == "toggle" {
				startingCoordinates := strings.Split(words[1], ",")
				x1, _ := strconv.Atoi(startingCoordinates[0])
				y1, _ := strconv.Atoi(startingCoordinates[1])

				endingCoordinates := strings.Split(words[3], ",")
				x2, _ := strconv.Atoi(endingCoordinates[0])
				y2, _ := strconv.Atoi(endingCoordinates[1])

				for x := x1; x <= x2; x++ {
					for y := y1; y <= y2; y++ {
						grid[Coordinates{x, y}] += 2
					}
				}
			} else if word == "turn" && words[1] == "on" {
				startingCoordinates := strings.Split(words[2], ",")
				x1, _ := strconv.Atoi(startingCoordinates[0])
				y1, _ := strconv.Atoi(startingCoordinates[1])

				endingCoordinates := strings.Split(words[4], ",")
				x2, _ := strconv.Atoi(endingCoordinates[0])
				y2, _ := strconv.Atoi(endingCoordinates[1])

				for x := x1; x <= x2; x++ {
					for y := y1; y <= y2; y++ {
						grid[Coordinates{x, y}]++
					}
				}
			} else if word == "turn" && words[1] == "off" {
				startingCoordinates := strings.Split(words[2], ",")
				x1, _ := strconv.Atoi(startingCoordinates[0])
				y1, _ := strconv.Atoi(startingCoordinates[1])

				endingCoordinates := strings.Split(words[4], ",")
				x2, _ := strconv.Atoi(endingCoordinates[0])
				y2, _ := strconv.Atoi(endingCoordinates[1])

				for x := x1; x <= x2; x++ {
					for y := y1; y <= y2; y++ {
						if grid[Coordinates{x, y}] > 0 {
							grid[Coordinates{x, y}]--
						}
					}
				}
			}
		}
	}

	counter := 0
	for _, brightness := range grid {
		counter += brightness
	}

	fmt.Println("Solution to part two: ", counter)
}
