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
	partTwo(string(inputData))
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

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	firstLine := lines[0]
	secondLine := lines[1]
	thirdLine := lines[2]
	fourthLine := lines[3]
	fifthLine := lines[4]

	firstChars := make([]string, 0)
	for _, char := range firstLine {
		firstChars = append(firstChars, string(char))
	}

	secondChars := make([]string, 0)
	for _, char := range secondLine {
		secondChars = append(secondChars, string(char))
	}

	thirdChars := make([]string, 0)
	for _, char := range thirdLine {
		thirdChars = append(thirdChars, string(char))
	}

	fourthChars := make([]string, 0)
	for _, char := range fourthLine {
		fourthChars = append(fourthChars, string(char))
	}

	opChars := make([]string, 0)
	for _, char := range fifthLine {
		opChars = append(opChars, string(char))
	}

	maxLen := len(firstChars)
	if len(secondChars) > maxLen {
		maxLen = len(secondChars)
	}
	if len(thirdChars) > maxLen {
		maxLen = len(thirdChars)
	}
	if len(fourthChars) > maxLen {
		maxLen = len(fourthChars)
	}

	type Problem struct {
		numbers []int
		op      string
	}

	problems := make([]Problem, 0)
	currentProblem := Problem{numbers: make([]int, 0)}

	for col := maxLen - 1; col >= 0; col-- {
		numStr := ""
		if col < len(firstChars) && firstChars[col] != " " {
			numStr += firstChars[col]
		}
		if col < len(secondChars) && secondChars[col] != " " {
			numStr += secondChars[col]
		}
		if col < len(thirdChars) && thirdChars[col] != " " {
			numStr += thirdChars[col]
		}
		if col < len(fourthChars) && fourthChars[col] != " " {
			numStr += fourthChars[col]
		}

		if numStr != "" {
			num, _ := strconv.Atoi(numStr)
			currentProblem.numbers = append(currentProblem.numbers, num)
		}

		if col < len(opChars) && opChars[col] != " " {
			if len(currentProblem.numbers) > 0 {
				currentProblem.op = opChars[col]
				problems = append(problems, currentProblem)
				currentProblem = Problem{numbers: make([]int, 0)}
			}
		}
	}

	counter := 0
	for _, problem := range problems {
		if problem.op == "+" {
			sum := 0
			for _, num := range problem.numbers {
				sum += num
			}
			counter += sum
		} else if problem.op == "*" {
			product := 1
			for _, num := range problem.numbers {
				product *= num
			}
			counter += product
		}
	}

	fmt.Println("Solution for part two: ", counter)
}
