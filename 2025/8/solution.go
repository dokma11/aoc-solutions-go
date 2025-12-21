package main

import (
	"fmt"
	"math"
	"os"
	"sort"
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

type Point struct {
	x, y, z int
}

type Edge struct {
	i, j     int
	distance float64
}

type UnionFind struct {
	parent []int
	size   []int
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	size := make([]int, n)
	for i := 0; i < n; i++ {
		parent[i] = i
		size[i] = 1
	}
	return &UnionFind{parent: parent, size: size}
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) bool {
	rootX := uf.Find(x)
	rootY := uf.Find(y)

	if rootX == rootY {
		return false
	}

	if uf.size[rootX] < uf.size[rootY] {
		uf.parent[rootX] = rootY
		uf.size[rootY] += uf.size[rootX]
	} else {
		uf.parent[rootY] = rootX
		uf.size[rootX] += uf.size[rootY]
	}

	return true
}

func distance(p1, p2 Point) float64 {
	dx := float64(p1.x - p2.x)
	dy := float64(p1.y - p2.y)
	dz := float64(p1.z - p2.z)
	return math.Sqrt(dx*dx + dy*dy + dz*dz)
}

func partOne(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	points := make([]Point, 0)
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])
		z, _ := strconv.Atoi(parts[2])
		points = append(points, Point{x, y, z})
	}

	n := len(points)

	edges := make([]Edge, 0)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dist := distance(points[i], points[j])
			edges = append(edges, Edge{i, j, dist})
		}
	}

	sort.Slice(edges, func(i, j int) bool {
		return edges[i].distance < edges[j].distance
	})

	uf := NewUnionFind(n)
	pairsToConnect := 1000
	pairsProcessed := 0

	for i, edge := range edges {
		if pairsProcessed >= pairsToConnect {
			break
		}

		uf.Union(edge.i, edge.j)
		pairsProcessed++

		if i < 10 {
			fmt.Printf("Connecting pair %d: %d <-> %d (distance: %.2f)\n", i+1, edge.i, edge.j, edge.distance)
		}
	}

	circuitSizes := make(map[int]int)
	for i := 0; i < n; i++ {
		root := uf.Find(i)
		circuitSizes[root] = uf.size[root]
	}

	sizes := make([]int, 0)
	for _, size := range circuitSizes {
		sizes = append(sizes, size)
	}

	sort.Slice(sizes, func(i, j int) bool {
		return sizes[i] > sizes[j]
	})

	if len(sizes) < 3 {
		fmt.Println("Not enough circuits! Only have:", len(sizes))
		if len(sizes) > 0 {
			fmt.Printf("Circuit sizes: %v\n", sizes)
		}
		return
	}

	result := sizes[0] * sizes[1] * sizes[2]

	fmt.Println("Solution for part one:", result)
}

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")

	points := make([]Point, 0)
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Split(line, ",")
		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])
		z, _ := strconv.Atoi(parts[2])
		points = append(points, Point{x, y, z})
	}

	n := len(points)
	edges := make([]Edge, 0)
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			dist := distance(points[i], points[j])
			edges = append(edges, Edge{i, j, dist})
		}
	}

	sort.Slice(edges, func(i, j int) bool {
		return edges[i].distance < edges[j].distance
	})

	uf := NewUnionFind(n)
	numCircuits := n
	var lastEdge Edge

	for _, edge := range edges {
		if uf.Union(edge.i, edge.j) {
			numCircuits--
			lastEdge = edge

			if numCircuits == 1 {
				break
			}
		}
	}

	result := points[lastEdge.i].x * points[lastEdge.j].x

	fmt.Println("Solution for part two:", result)
}
