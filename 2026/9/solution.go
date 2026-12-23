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
	partTwo(string(content))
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

type cell struct{ r, c int }

func partTwo(content string) {
	grid := parseGrid(content)
	repaired := repairLoop(grid)
	fmt.Println(printCost(repaired))
}

func repairLoop(grid [][]byte) [][]byte {
	rows, cols := len(grid), len(grid[0])
	nodes := make([]cell, 0, rows*cols)
	index := make(map[cell]int)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if grid[r][c] == '#' {
				continue
			}
			index[cell{r, c}] = len(nodes)
			nodes = append(nodes, cell{r, c})
		}
	}

	n := len(nodes)
	adj := make([][]int, n)
	for i, p := range nodes {
		for _, d := range dirs {
			q := cell{p.r + d.dr, p.c + d.dc}
			if j, ok := index[q]; ok {
				adj[i] = append(adj[i], j)
			}
		}
	}

	// edge state: 0 unknown, 1 forced, -1 forbidden
	state := make([]map[int]int, n)
	for i := range state {
		state[i] = make(map[int]int, len(adj[i]))
		for _, j := range adj[i] {
			state[i][j] = 0
		}
	}

	force := func(i, j int) {
		state[i][j] = 1
		state[j][i] = 1
	}

	for i, p := range nodes {
		mask, ok := shapeMask[grid[p.r][p.c]]
		if !ok {
			continue
		}
		for _, d := range dirs {
			if mask&d.bit == 0 {
				continue
			}
			q := cell{p.r + d.dr, p.c + d.dc}
			j, exists := index[q]
			if !exists {
				log.Fatalf("known trace at %v connects outside the board", p)
			}
			force(i, j)
		}
	}

	solver := &loopSolver{adj: adj, state: state}
	if !solver.propagate() || !solver.search() {
		log.Fatal("no single loop repair found")
	}

	out := make([][]byte, rows)
	for r := 0; r < rows; r++ {
		out[r] = append([]byte(nil), grid[r]...)
	}
	for i, p := range nodes {
		var mask int
		for _, j := range adj[i] {
			if state[i][j] != 1 {
				continue
			}
			q := nodes[j]
			switch {
			case q.r == p.r-1:
				mask |= 1
			case q.r == p.r+1:
				mask |= 2
			case q.c == p.c-1:
				mask |= 4
			case q.c == p.c+1:
				mask |= 8
			}
		}
		shape, ok := maskShape[mask]
		if !ok {
			log.Fatalf("cell %v has invalid connections", p)
		}
		if grid[p.r][p.c] != '.' && grid[p.r][p.c] != shape {
			log.Fatalf("repair changed known trace at %v", p)
		}
		out[p.r][p.c] = shape
	}
	return out
}

type loopSolver struct {
	adj   [][]int
	state []map[int]int
}

func (s *loopSolver) degrees(i int) (forced, open int) {
	for _, j := range s.adj[i] {
		switch s.state[i][j] {
		case 1:
			forced++
		case 0:
			open++
		}
	}
	return forced, open
}

func (s *loopSolver) propagate() bool {
	changed := true
	for changed {
		changed = false
		for i := range s.adj {
			forced, open := s.degrees(i)
			if forced > 2 || forced+open < 2 {
				return false
			}
			if forced == 2 {
				for _, j := range s.adj[i] {
					if s.state[i][j] == 0 {
						s.state[i][j] = -1
						s.state[j][i] = -1
						changed = true
					}
				}
			} else if forced+open == 2 {
				for _, j := range s.adj[i] {
					if s.state[i][j] == 0 {
						s.state[i][j] = 1
						s.state[j][i] = 1
						changed = true
					}
				}
			}
		}
	}
	return s.consistent()
}

func (s *loopSolver) consistent() bool {
	n := len(s.adj)
	parent := make([]int, n)
	size := make([]int, n)
	for i := range parent {
		parent[i] = i
		size[i] = 1
	}
	var find func(int) int
	find = func(x int) int {
		for parent[x] != x {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}

	for i := range s.adj {
		forced, open := s.degrees(i)
		if forced > 2 || forced+open < 2 {
			return false
		}
	}

	for i := range s.adj {
		for _, j := range s.adj[i] {
			if i >= j || s.state[i][j] != 1 {
				continue
			}
			ri, rj := find(i), find(j)
			if ri == rj {
				if size[ri] != n {
					return false
				}
			} else {
				parent[rj] = ri
				size[ri] += size[rj]
			}
		}
	}
	return true
}

func (s *loopSolver) search() bool {
	if !s.propagate() {
		return false
	}

	best, bestOpen := -1, 1<<30
	complete := true
	for i := range s.adj {
		forced, open := s.degrees(i)
		if forced < 2 {
			complete = false
			if open < bestOpen {
				best, bestOpen = i, open
			}
		}
	}
	if complete {
		return s.singleLoop()
	}

	need := 2
	forced, _ := s.degrees(best)
	need -= forced
	cands := make([]int, 0, bestOpen)
	for _, j := range s.adj[best] {
		if s.state[best][j] == 0 {
			cands = append(cands, j)
		}
	}

	snapshot := s.clone()
	for _, choice := range combinations(cands, need) {
		s.restore(snapshot)
		chosen := map[int]bool{}
		for _, j := range choice {
			chosen[j] = true
			s.state[best][j] = 1
			s.state[j][best] = 1
		}
		for _, j := range cands {
			if !chosen[j] {
				s.state[best][j] = -1
				s.state[j][best] = -1
			}
		}
		if s.search() {
			return true
		}
	}
	s.restore(snapshot)
	return false
}

func (s *loopSolver) singleLoop() bool {
	n := len(s.adj)
	seen := make([]bool, n)
	start := 0
	prev, cur := -1, start
	for steps := 0; steps < n; steps++ {
		if seen[cur] {
			return false
		}
		seen[cur] = true
		next := -1
		for _, j := range s.adj[cur] {
			if s.state[cur][j] == 1 && j != prev {
				next = j
				break
			}
		}
		if next == -1 {
			return false
		}
		prev, cur = cur, next
	}
	return cur == start
}

func (s *loopSolver) clone() []map[int]int {
	out := make([]map[int]int, len(s.state))
	for i, m := range s.state {
		out[i] = make(map[int]int, len(m))
		for k, v := range m {
			out[i][k] = v
		}
	}
	return out
}

func (s *loopSolver) restore(snapshot []map[int]int) {
	for i, m := range snapshot {
		for k, v := range m {
			s.state[i][k] = v
		}
	}
}

func combinations(items []int, k int) [][]int {
	var out [][]int
	var rec func(start int, cur []int)
	rec = func(start int, cur []int) {
		if len(cur) == k {
			cp := append([]int(nil), cur...)
			out = append(out, cp)
			return
		}
		for i := start; i < len(items); i++ {
			rec(i+1, append(cur, items[i]))
		}
	}
	rec(0, nil)
	return out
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
