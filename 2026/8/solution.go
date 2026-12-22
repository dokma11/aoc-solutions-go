package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	partOne(string(content))
}

func partOne(content string) {
	lines := strings.Split(content, "\n")

	seed := strings.TrimPrefix(lines[0], "Seed: ")
	passwordStart, err := strconv.Atoi(strings.TrimPrefix(lines[1], "Password start: "))
	if err != nil {
		log.Fatal(err)
	}
	passwordLength, err := strconv.Atoi(strings.TrimPrefix(lines[2], "Password length: "))
	if err != nil {
		log.Fatal(err)
	}

	for n := 1; len(seed) < passwordStart+passwordLength-1; n++ {
		start := n - 1
		chunk := seed[start : start+n]
		seed = seed + reverse(chunk)
	}

	password := seed[passwordStart-1 : passwordStart-1+passwordLength]
	fmt.Println(password)
}

func reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
