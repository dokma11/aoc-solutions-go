package main

import (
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

	partOne(string(inputData))
}

func partOne(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	firstLine := lines[0]
	secondLine := lines[1]
	thirdLine := lines[2]
	fourthLine := lines[3]
	fifthLine := lines[4]

	firstNumbers := make([]int, 0)
	numString := ""
	for _, char := range firstLine {
		if char != ' ' {
			numString += string(char)
		} else if char == ' ' && numString != "" {
			num, _ := strconv.Atoi(numString)
			firstNumbers = append(firstNumbers, num)
			numString = ""
		} else {
			continue
		}
	}

	if numString != "" {
		num, _ := strconv.Atoi(numString)
		firstNumbers = append(firstNumbers, num)
	}

	secondNumbers := make([]int, 0)
	numString = ""
	for _, char := range secondLine {
		if char != ' ' {
			numString += string(char)
		} else if char == ' ' && numString != "" {
			num, _ := strconv.Atoi(numString)
			secondNumbers = append(secondNumbers, num)
			numString = ""
		} else {
			continue
		}
	}

	if numString != "" {
		num, _ := strconv.Atoi(numString)
		secondNumbers = append(secondNumbers, num)
	}

	thirdNumbers := make([]int, 0)
	numString = ""
	for _, char := range thirdLine {
		if char != ' ' {
			numString += string(char)
		} else if char == ' ' && numString != "" {
			num, _ := strconv.Atoi(numString)
			thirdNumbers = append(thirdNumbers, num)
			numString = ""
		} else {
			continue
		}
	}

	if numString != "" {
		num, _ := strconv.Atoi(numString)
		thirdNumbers = append(thirdNumbers, num)
	}

	fourthNumbers := make([]int, 0)
	numString = ""
	for _, char := range fourthLine {
		if char != ' ' {
			numString += string(char)
		} else if char == ' ' && numString != "" {
			num, _ := strconv.Atoi(numString)
			fourthNumbers = append(fourthNumbers, num)
			numString = ""
		} else {
			continue
		}
	}

	if numString != "" {
		num, _ := strconv.Atoi(numString)
		fourthNumbers = append(fourthNumbers, num)
	}

	operations := make([]string, 0)
	numString = ""
	for _, char := range fifthLine {
		if char != ' ' {
			numString += string(char)
		} else if char == ' ' && numString != "" {
			operations = append(operations, numString)
			numString = ""
		} else {
			continue
		}
	}
	if numString != "" {
		operations = append(operations, numString)
	}

	counter := 0
	for i := 0; i < len(firstNumbers); i++ {
		if operations[i] == "+" {
			counter += firstNumbers[i] + secondNumbers[i] + thirdNumbers[i] + fourthNumbers[i]
		} else if operations[i] == "*" {
			counter += firstNumbers[i] * secondNumbers[i] * thirdNumbers[i] * fourthNumbers[i]
		}
	}

	fmt.Println("Solution for part one: ", counter)
}
