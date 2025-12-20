package main

import (
	"fmt"
	"os"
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
	lines := strings.Split(content, "\n")
	beam := make(map[int]bool)
	beam[70] = true
	counter := 0
	for _, line := range lines {
		for i, char := range line {
			if string(char) == "^" && beam[i] {
				beam[i] = false
				beam[i+1] = true
				beam[i-1] = true
				counter++
			}
		}
	}
	fmt.Println("Solution for part one:", counter)
}
