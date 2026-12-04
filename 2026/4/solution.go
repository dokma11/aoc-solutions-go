package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	partOne(string(content))
	partTwo(string(content))
}

func partTwo(content string) {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(content), "\n") {
		b.WriteString(strings.TrimSpace(line))
	}

	fmt.Println("Part 2:", minInstructions(b.String()))
}

func partOne(content string) {
	total := 0
	for _, line := range strings.Split(strings.TrimSpace(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		total += minInstructions(line)
	}

	fmt.Println("Part 1:", total)
}

func minInstructions(barcode string) int {
	for m := 1; m <= len(barcode); m++ {
		slots := make([]byte, m) // 0 means not decided yet
		ok := true
		for i := 0; i < len(barcode) && ok; i++ {
			c := barcode[i]
			if c == '?' {
				continue
			}
			j := i % m
			if slots[j] == 0 {
				slots[j] = c
			} else if slots[j] != c {
				ok = false
			}
		}
		if ok {
			return m
		}
	}
	return len(barcode)
}
