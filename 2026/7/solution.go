package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	X, Y int
}

type Rule struct {
	Kind string // "at", "from", or "between"
	X, Y int    // coordinates
	A, B string // referenced location name(s)
}

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	partOne(string(content))
}

func parseRules(content string) map[string]Rule {
	rules := make(map[string]Rule)
	for _, line := range strings.Split(strings.TrimSpace(content), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		name := parts[0]

		switch parts[2] {
		case "at":
			xy := strings.Split(parts[3], ",")
			rules[name] = Rule{Kind: "at", X: atoi(xy[0]), Y: atoi(xy[1])}
		case "between":
			rules[name] = Rule{Kind: "between", A: parts[3], B: parts[5]}
		default:
			xy := strings.Split(parts[2], ",")
			rules[name] = Rule{Kind: "from", X: atoi(xy[0]), Y: atoi(xy[1]), A: parts[4]}
		}
	}
	return rules
}

func resolve(name string, rules map[string]Rule, known map[string]Point) Point {
	if p, ok := known[name]; ok {
		return p
	}

	rule, ok := rules[name]
	if !ok {
		log.Fatalf("no rule for location %q", name)
	}

	var p Point
	switch rule.Kind {
	case "at":
		p = Point{rule.X, rule.Y}
	case "from":
		base := resolve(rule.A, rules, known)
		p = Point{base.X + rule.X, base.Y + rule.Y}
	case "between":
		a := resolve(rule.A, rules, known)
		b := resolve(rule.B, rules, known)
		p = Point{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
	}

	known[name] = p
	return p
}

func partOne(content string) {
	rules := parseRules(content)
	known := make(map[string]Point)
	shovel := resolve("SHOVEL", rules, known)
	fmt.Printf("Part 1: %d,%d\n", shovel.X, shovel.Y)
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return n
}
