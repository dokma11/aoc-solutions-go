package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type dir struct {
	dr, dc int
	bit    int
}

var dirs = []dir{
	{-1, 0, 1}, // up
	{1, 0, 2},  // down
	{0, -1, 4}, // left
	{0, 1, 8},  // right
}

var opposite = map[int]int{1: 2, 2: 1, 4: 8, 8: 4}

var shapeMask = map[byte]int{
	'|': 1 | 2,
	'-': 4 | 8,
	'F': 2 | 8,
	'7': 2 | 4,
	'L': 1 | 8,
	'J': 1 | 4,
}

var maskShape = map[int]byte{
	1 | 2: '|',
	4 | 8: '-',
	2 | 8: 'F',
	2 | 4: '7',
	1 | 8: 'L',
	1 | 4: 'J',
}

var printTime = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	partOne(string(content))
}

func partOne(content string) {
	grid := parseGrid(content)
	deduce(grid)
	fmt.Println(printCost(grid))
}

func parseGrid(content string) [][]byte {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	grid := make([][]byte, len(lines))
	for i, line := range lines {
		grid[i] = []byte(strings.TrimRight(line, "\r"))
	}
	return grid
}

func deduce(grid [][]byte) {
	changed := true
	for changed {
		changed = false
		for r := range grid {
			for c := range grid[r] {
				if grid[r][c] != '.' {
					continue
				}
				if shape, ok := uniqueShape(grid, r, c); ok {
					grid[r][c] = shape
					changed = true
				}
			}
		}
	}
}

func uniqueShape(grid [][]byte, r, c int) (byte, bool) {
	forced, forbidden := 0, 0
	rows, cols := len(grid), len(grid[0])

	for _, d := range dirs {
		nr, nc := r+d.dr, c+d.dc
		if nr < 0 || nr >= rows || nc < 0 || nc >= cols || grid[nr][nc] == '#' {
			forbidden |= d.bit
			continue
		}
		nb := grid[nr][nc]
		if mask, ok := shapeMask[nb]; ok {
			if mask&opposite[d.bit] != 0 {
				forced |= d.bit
			} else {
				forbidden |= d.bit
			}
		}
	}

	if bits(forced) > 2 {
		return 0, false
	}

	var found byte
	count := 0
	for mask, shape := range maskShape {
		if mask&forced != forced {
			continue
		}
		if mask&forbidden != 0 {
			continue
		}
		found = shape
		count++
	}
	if count == 1 {
		return found, true
	}
	return 0, false
}

func bits(mask int) int {
	n := 0
	for mask != 0 {
		n += mask & 1
		mask >>= 1
	}
	return n
}

func printCost(grid [][]byte) int {
	total := 0
	for r := range grid {
		for c := range grid[r] {
			base, ok := printTime[grid[r][c]]
			if !ok {
				continue
			}
			factor := 1 + r + 1000*c
			total += base * factor
		}
	}
	return total
}
