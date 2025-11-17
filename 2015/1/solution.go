package main

import (
	"fmt"
	"os"
)

func main() {
	inputData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	content := string(inputData)
	counter := 0
	for _, char := range content {
		if char == '(' {
			counter++
		} else if char == ')' {
			counter--
		}
	}
	fmt.Println(counter)
}
