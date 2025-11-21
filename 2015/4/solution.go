package main

import (
	"crypto/md5"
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

	secretKey := strings.TrimSpace(string(inputData))
	partOneSolution := mine(secretKey, 5)
	partTwoSolution := mine(secretKey, 6)
	fmt.Println("Solution for part one: ", partOneSolution)
	fmt.Println("Solution for part two: ", partTwoSolution)
}

func mine(secretKey string, numberOfZeros int) int {
	prefix := strings.Repeat("0", numberOfZeros)
	for i := 1; ; i++ {
		input := secretKey + strconv.Itoa(i)

		hash := md5.Sum([]byte(input))

		hexHash := fmt.Sprintf("%x", hash)

		if strings.HasPrefix(hexHash, prefix) {
			return i
		}
	}
}
