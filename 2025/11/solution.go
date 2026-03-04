package main

import (
	"fmt"
	"math/big"
	"os"
	"strings"
)

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	graph := buildGraph(string(inputData))

	partOne(graph)
	partTwo(graph)
}

func buildGraph(content string) map[string][]string {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	graph := make(map[string][]string, len(lines))

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		name := strings.TrimSuffix(fields[0], ":")
		destinations := fields[1:]

		graph[name] = append(graph[name], destinations...)
	}

	return graph
}

func partOne(graph map[string][]string) {
	memo := make(map[string]*big.Int, len(graph))
	totalPaths := countPaths("you", graph, memo)

	fmt.Println("Solution for part one:", totalPaths.String())
}

func countPaths(node string, graph map[string][]string, memo map[string]*big.Int) *big.Int {
	if v, ok := memo[node]; ok {
		return v
	}

	if node == "out" {
		result := big.NewInt(1)
		memo[node] = result
		return result
	}

	children, ok := graph[node]
	if !ok || len(children) == 0 {
		result := big.NewInt(0)
		memo[node] = result
		return result
	}

	sum := big.NewInt(0)
	for _, child := range children {
		sum.Add(sum, countPaths(child, graph, memo))
	}

	memo[node] = sum
	return sum
}

func partTwo(graph map[string][]string) {
	memo := make(map[string]*big.Int, len(graph)*4)
	totalPaths := countPathsWithConstraints("svr", 0, graph, memo)

	fmt.Println("Solution for part two:", totalPaths.String())
}

func memoKey(node string, mask uint8) string {
	return node + "|" + string('0'+mask)
}

func countPathsWithConstraints(node string, mask uint8, graph map[string][]string, memo map[string]*big.Int) *big.Int {
	if node == "dac" {
		mask |= 1
	}
	if node == "fft" {
		mask |= 2
	}

	key := memoKey(node, mask)
	if v, ok := memo[key]; ok {
		return v
	}

	if node == "out" {
		var result *big.Int
		if mask == 3 {
			result = big.NewInt(1)
		} else {
			result = big.NewInt(0)
		}
		memo[key] = result
		return result
	}

	children, ok := graph[node]
	if !ok || len(children) == 0 {
		result := big.NewInt(0)
		memo[key] = result
		return result
	}

	sum := big.NewInt(0)
	for _, child := range children {
		sum.Add(sum, countPathsWithConstraints(child, mask, graph, memo))
	}

	memo[key] = sum
	return sum
}
