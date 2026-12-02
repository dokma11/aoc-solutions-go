package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Pair struct {
	Key   int
	Value int
}

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	pairs, err := countFrequencies(string(inputData))
	if err != nil {
		fmt.Println("Error parsing input:", err)
		return
	}

	partOne(pairs)
	partTwo(pairs)
}

func countFrequencies(content string) ([]Pair, error) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	counter := make(map[int]int)
	for _, line := range lines {
		if line == "" {
			continue
		}
		numValue, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		counter[numValue]++
	}

	pairs := make([]Pair, 0, len(counter))
	for k, v := range counter {
		pairs = append(pairs, Pair{Key: k, Value: v})
	}
	return pairs, nil
}

func sortByFrequency(pairs []Pair, descending bool) {
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Value != pairs[j].Value {
			if descending {
				return pairs[i].Value > pairs[j].Value
			}
			return pairs[i].Value < pairs[j].Value
		}
		return pairs[i].Key < pairs[j].Key
	})
}

func productOfKeys(pairs []Pair) int {
	product := 1
	for _, p := range pairs {
		product *= p.Key
	}
	return product
}

func partOne(pairs []Pair) {
	sortByFrequency(pairs, true)
	fmt.Println(productOfKeys(pairs[:3]))
}

func partTwo(pairs []Pair) {
	sortByFrequency(pairs, false)
	fmt.Println(productOfKeys(pairs[:3]))
}
