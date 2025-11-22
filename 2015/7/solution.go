package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Circuit struct {
	wires        map[string]uint16
	instructions map[string]string
	computed     map[string]bool
}

func NewCircuit() *Circuit {
	return &Circuit{
		wires:        make(map[string]uint16),
		instructions: make(map[string]string),
		computed:     make(map[string]bool),
	}
}

func (c *Circuit) isNumber(s string) bool {
	_, err := strconv.Atoi(s)
	return err == nil
}

func (c *Circuit) getValue(s string) uint16 {
	if c.isNumber(s) {
		val, _ := strconv.Atoi(s)
		return uint16(val)
	}
	return c.getWireValue(s)
}

func (c *Circuit) getWireValue(wire string) uint16 {
	if c.computed[wire] {
		return c.wires[wire]
	}

	instruction := c.instructions[wire]
	parts := strings.Fields(instruction)

	var result uint16

	switch len(parts) {
	case 1:
		result = c.getValue(parts[0])
	case 2:
		if parts[0] == "NOT" {
			result = ^c.getValue(parts[1])
		}
	case 3:
		left := c.getValue(parts[0])
		right := c.getValue(parts[2])

		switch parts[1] {
		case "AND":
			result = left & right
		case "OR":
			result = left | right
		case "LSHIFT":
			result = left << right
		case "RSHIFT":
			result = left >> right
		}
	}

	c.wires[wire] = result
	c.computed[wire] = true
	return result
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
	circuit := NewCircuit()
	lines := strings.Split(strings.TrimSpace(content), "\n")

	for _, line := range lines {
		parts := strings.Split(line, " -> ")
		wire := parts[1]
		instruction := parts[0]
		circuit.instructions[wire] = instruction
	}

	result := circuit.getWireValue("a")
	fmt.Println("Solution for part one: ", result)
}

func partTwo(content string) {
	circuit := NewCircuit()
	lines := strings.Split(strings.TrimSpace(content), "\n")

	for _, line := range lines {
		parts := strings.Split(line, " -> ")
		wire := parts[1]
		instruction := parts[0]
		circuit.instructions[wire] = instruction
	}

	signalA := circuit.getWireValue("a")

	circuit.wires = make(map[string]uint16)
	circuit.computed = make(map[string]bool)

	circuit.instructions["b"] = fmt.Sprintf("%d", signalA)

	result := circuit.getWireValue("a")
	fmt.Println("Solution for part two: ", result)
}
