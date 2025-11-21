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
	partOne(secretKey)
}

func partOne(secretKey string) {
	prefix := strings.Repeat("0", 5)
	number := 0
	for i := 1; ; i++ {
		input := secretKey + strconv.Itoa(i)

		hash := md5.Sum([]byte(input))

		hexHash := fmt.Sprintf("%x", hash)

		if strings.HasPrefix(hexHash, prefix) {
			number = i
			break
		}
	}

	fmt.Println("Solution for part one: ", number)
}
