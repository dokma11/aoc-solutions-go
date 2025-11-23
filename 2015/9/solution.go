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
	distances := make(map[string]map[string]int)
	locations := make(map[string]bool)

	lines := strings.Split(strings.TrimSpace(content), "\n")
	for _, line := range lines {
		parts := strings.Split(line, " = ")
		if len(parts) != 2 {
			continue
		}

		distance, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}

		cities := strings.Split(parts[0], " to ")
		if len(cities) != 2 {
			continue
		}

		from := cities[0]
		to := cities[1]

		locations[from] = true
		locations[to] = true

		if distances[from] == nil {
			distances[from] = make(map[string]int)
		}
		if distances[to] == nil {
			distances[to] = make(map[string]int)
		}
		distances[from][to] = distance
		distances[to][from] = distance
	}

	locationList := make([]string, 0, len(locations))
	for loc := range locations {
		locationList = append(locationList, loc)
	}

	minDistance := math.MaxInt64
	permutations := generatePermutations(locationList)

	for _, perm := range permutations {
		dist := calculateRouteDistance(perm, distances)
		if dist < minDistance {
			minDistance = dist
		}
	}

	fmt.Println("Shortest distance:", minDistance)
}

func partTwo(content string) {
	distances := make(map[string]map[string]int)
	locations := make(map[string]bool)

	lines := strings.Split(strings.TrimSpace(content), "\n")
	for _, line := range lines {
		parts := strings.Split(line, " = ")
		if len(parts) != 2 {
			continue
		}

		distance, err := strconv.Atoi(parts[1])
		if err != nil {
			continue
		}

		cities := strings.Split(parts[0], " to ")
		if len(cities) != 2 {
			continue
		}

		from := cities[0]
		to := cities[1]

		locations[from] = true
		locations[to] = true

		if distances[from] == nil {
			distances[from] = make(map[string]int)
		}
		if distances[to] == nil {
			distances[to] = make(map[string]int)
		}
		distances[from][to] = distance
		distances[to][from] = distance
	}

	locationList := make([]string, 0, len(locations))
	for loc := range locations {
		locationList = append(locationList, loc)
	}

	maxDistance := 0
	permutations := generatePermutations(locationList)

	for _, perm := range permutations {
		dist := calculateRouteDistance(perm, distances)
		if dist > maxDistance {
			maxDistance = dist
		}
	}

	fmt.Println("Longest distance:", maxDistance)
}

func generatePermutations(arr []string) [][]string {
	var result [][]string
	permute(arr, 0, &result)
	return result
}

func permute(arr []string, start int, result *[][]string) {
	if start == len(arr)-1 {
		perm := make([]string, len(arr))
		copy(perm, arr)
		*result = append(*result, perm)
		return
	}

	for i := start; i < len(arr); i++ {
		arr[start], arr[i] = arr[i], arr[start]
		permute(arr, start+1, result)
		arr[start], arr[i] = arr[i], arr[start]
	}
}

func calculateRouteDistance(route []string, distances map[string]map[string]int) int {
	total := 0
	for i := 0; i < len(route)-1; i++ {
		total += distances[route[i]][route[i+1]]
	}
	return total
}
