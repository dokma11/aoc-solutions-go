package main

import (
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	X, Y int
}

type Rule struct {
	Name string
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
	partTwo(string(content))
}

func parseRules(content string) map[string]Rule {
	rules := make(map[string]Rule)
	for _, rule := range parseAllRules(content) {
		rules[rule.Name] = rule
	}
	return rules
}

func parseAllRules(content string) []Rule {
	var rules []Rule
	for _, line := range strings.Split(strings.TrimSpace(content), "\n") {
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		rule := Rule{Name: parts[0]}

		switch parts[2] {
		case "at":
			xy := strings.Split(parts[3], ",")
			rule.Kind = "at"
			rule.X, rule.Y = atoi(xy[0]), atoi(xy[1])
		case "between":
			rule.Kind = "between"
			rule.A, rule.B = parts[3], parts[5]
		default:
			xy := strings.Split(parts[2], ",")
			rule.Kind = "from"
			rule.X, rule.Y = atoi(xy[0]), atoi(xy[1])
			rule.A = parts[4]
		}
		rules = append(rules, rule)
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

func partTwo(content string) {
	x, y := solveLocation(parseAllRules(content), "X")
	fmt.Printf("Part 2: %d,%d\n", x, y)
}

func solveLocation(rules []Rule, target string) (int, int) {
	ids := map[string]int{}
	addName := func(name string) {
		if name == "" {
			return
		}
		if _, ok := ids[name]; !ok {
			ids[name] = len(ids)
		}
	}
	for _, rule := range rules {
		addName(rule.Name)
		addName(rule.A)
		addName(rule.B)
	}

	xs := solveAxis(rules, ids, 'x')
	ys := solveAxis(rules, ids, 'y')
	x, xok := xs[target]
	y, yok := ys[target]
	if !xok || !yok {
		log.Fatalf("could not determine coordinates for %s", target)
	}
	return int(x.Num().Int64()), int(y.Num().Int64())
}

func solveAxis(rules []Rule, ids map[string]int, axis byte) map[string]*big.Rat {
	n := len(ids)
	rows := make([][]*big.Rat, 0, len(rules)*2)

	addRow := func(coeffs map[int]int64, rhs int64) {
		row := make([]*big.Rat, n+1)
		for i := range row {
			row[i] = new(big.Rat)
		}
		for i, c := range coeffs {
			row[i] = big.NewRat(c, 1)
		}
		row[n] = big.NewRat(rhs, 1)
		rows = append(rows, row)
	}

	for _, rule := range rules {
		switch rule.Kind {
		case "at":
			val := rule.X
			if axis == 'y' {
				val = rule.Y
			}
			addRow(map[int]int64{ids[rule.Name]: 1}, int64(val))
		case "from":
			off := rule.X
			if axis == 'y' {
				off = rule.Y
			}
			addRow(map[int]int64{ids[rule.Name]: 1, ids[rule.A]: -1}, int64(off))
		case "between":
			addRow(map[int]int64{ids[rule.Name]: 2, ids[rule.A]: -1, ids[rule.B]: -1}, 0)
		}
	}

	m := len(rows)
	rank := 0
	where := make([]int, n)
	for i := range where {
		where[i] = -1
	}

	for col := 0; col < n && rank < m; col++ {
		sel := -1
		for i := rank; i < m; i++ {
			if rows[i][col].Sign() != 0 {
				sel = i
				break
			}
		}
		if sel == -1 {
			continue
		}
		rows[rank], rows[sel] = rows[sel], rows[rank]

		pivot := new(big.Rat).Set(rows[rank][col])
		for j := col; j <= n; j++ {
			rows[rank][j].Quo(rows[rank][j], pivot)
		}
		for i := 0; i < m; i++ {
			if i == rank || rows[i][col].Sign() == 0 {
				continue
			}
			factor := new(big.Rat).Set(rows[i][col])
			for j := col; j <= n; j++ {
				tmp := new(big.Rat).Mul(factor, rows[rank][j])
				rows[i][j].Sub(rows[i][j], tmp)
			}
		}
		where[col] = rank
		rank++
	}

	out := make(map[string]*big.Rat)
	for name, id := range ids {
		if where[id] == -1 {
			continue
		}
		row := rows[where[id]]
		unique := true
		for j := 0; j < n; j++ {
			if j != id && row[j].Sign() != 0 {
				unique = false
				break
			}
		}
		if unique {
			out[name] = new(big.Rat).Set(row[n])
		}
	}
	return out
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}
	return n
}
