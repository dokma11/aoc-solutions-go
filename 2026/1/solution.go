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

	partOne(string(inputData))
	partTwo(string(inputData))
}

func partOne(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	counter := make(map[int]int)
	for _, line := range lines {
		if line == "" {
			continue
		}
		numValue, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Error converting line to int:", err)
			return
		}
		counter[numValue]++
	}

	pairs := make([]Pair, 0, len(counter))
	for k, v := range counter {
		pairs = append(pairs, Pair{Key: k, Value: v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Value != pairs[j].Value {
			return pairs[i].Value > pairs[j].Value
		}
		return pairs[i].Key < pairs[j].Key
	})

	product := 1
	for _, p := range pairs[:3] {
		product *= p.Key
	}
	fmt.Println(product)

	smallerProduct := 1
	for _, p := range pairs[len(pairs)-3:] {
		smallerProduct *= p.Key
	}
	fmt.Println(smallerProduct)

}

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	counter := make(map[int]int)
	for _, line := range lines {
		if line == "" {
			continue
		}
		numValue, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("Error converting line to int:", err)
			return
		}
		counter[numValue]++
	}

	pairs := make([]Pair, 0, len(counter))
	for k, v := range counter {
		pairs = append(pairs, Pair{Key: k, Value: v})
	}

	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Value != pairs[j].Value {
			return pairs[i].Value > pairs[j].Value
		}
		return pairs[i].Key < pairs[j].Key
	})

	product := 1
	for _, p := range pairs[len(pairs)-3:] {
		product *= p.Key
	}
	fmt.Println(product)
}
