package main

import (
	"fmt"
	"math/big"
	"os"
	"regexp"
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
	totalPresses := 0

	for _, line := range lines {
		if line == "" {
			continue
		}
		presses := solveMachine(line)
		totalPresses += presses
	}

	fmt.Printf("Total button presses (Part 1): %d\n", totalPresses)
}

func solveMachine(line string) int {
	indicatorRe := regexp.MustCompile(`\[([.#]+)\]`)
	indicatorMatch := indicatorRe.FindStringSubmatch(line)
	if len(indicatorMatch) < 2 {
		return 0
	}
	indicator := indicatorMatch[1]
	numLights := len(indicator)

	target := make([]int, numLights)
	for i, ch := range indicator {
		if ch == '#' {
			target[i] = 1
		}
	}

	buttonRe := regexp.MustCompile(`\(([0-9,]+)\)`)
	buttonMatches := buttonRe.FindAllStringSubmatch(line, -1)

	buttons := make([][]int, 0)
	for _, match := range buttonMatches {
		if len(match) < 2 {
			continue
		}
		lightIndices := strings.Split(match[1], ",")
		button := make([]int, numLights)
		for _, idxStr := range lightIndices {
			idx, err := strconv.Atoi(idxStr)
			if err == nil && idx < numLights {
				button[idx] = 1
			}
		}
		buttons = append(buttons, button)
	}

	minPresses := numLights + 1
	numButtons := len(buttons)

	for mask := 0; mask < (1 << numButtons); mask++ {
		state := make([]int, numLights)
		presses := 0

		for i := 0; i < numButtons; i++ {
			if mask&(1<<i) != 0 {
				presses++
				for j := 0; j < numLights; j++ {
					state[j] ^= buttons[i][j]
				}
			}
		}

		matches := true
		for i := 0; i < numLights; i++ {
			if state[i] != target[i] {
				matches = false
				break
			}
		}

		if matches && presses < minPresses {
			minPresses = presses
		}
	}

	if minPresses == numLights+1 {
		minPresses = 0
	}

	return minPresses
}

func partTwo(content string) {
	lines := strings.Split(strings.TrimSpace(content), "\n")
	totalPresses := 0

	for _, line := range lines {
		if line == "" {
			continue
		}
		presses := solveMachineJoltage(line)
		totalPresses += presses
	}

	fmt.Printf("Total button presses (Part 2): %d\n", totalPresses)
}

func solveMachineJoltage(line string) int {
	joltageRe := regexp.MustCompile(`\{([0-9,]+)\}`)
	joltageMatch := joltageRe.FindStringSubmatch(line)
	if len(joltageMatch) < 2 {
		return 0
	}

	joltageStrs := strings.Split(joltageMatch[1], ",")
	target := make([]int, len(joltageStrs))
	for i, s := range joltageStrs {
		val, _ := strconv.Atoi(s)
		target[i] = val
	}

	numCounters := len(target)

	buttonRe := regexp.MustCompile(`\(([0-9,]+)\)`)
	buttonMatches := buttonRe.FindAllStringSubmatch(line, -1)

	buttons := make([][]int, 0)
	for _, match := range buttonMatches {
		if len(match) < 2 {
			continue
		}
		counterIndices := strings.Split(match[1], ",")
		button := make([]int, numCounters)
		for _, idxStr := range counterIndices {
			idx, err := strconv.Atoi(idxStr)
			if err == nil && idx < numCounters {
				button[idx] = 1
			}
		}
		buttons = append(buttons, button)
	}

	return solveLinearSystem(buttons, target, numCounters)
}

func ratInt(n int) *big.Rat {
	return new(big.Rat).SetInt64(int64(n))
}

func ratIsZero(r *big.Rat) bool {
	return r.Sign() == 0
}

func ratIsNonNegInt(r *big.Rat) bool {
	if r.Sign() < 0 {
		return false
	}
	return r.IsInt()
}

func solveLinearSystem(buttons [][]int, target []int, numCounters int) int {
	nButtons := len(buttons)
	m := numCounters
	n := nButtons

	aug := make([][]*big.Rat, m)
	for i := 0; i < m; i++ {
		aug[i] = make([]*big.Rat, n+1)
		for j := 0; j < n; j++ {
			aug[i][j] = ratInt(buttons[j][i])
		}
		aug[i][n] = ratInt(target[i])
	}

	pivotCol := make([]int, 0, m)
	pivotRow := 0
	for col := 0; col < n && pivotRow < m; col++ {
		found := -1
		for row := pivotRow; row < m; row++ {
			if !ratIsZero(aug[row][col]) {
				found = row
				break
			}
		}
		if found == -1 {
			continue
		}
		aug[pivotRow], aug[found] = aug[found], aug[pivotRow]
		scale := new(big.Rat).Set(aug[pivotRow][col])
		for j := col; j <= n; j++ {
			aug[pivotRow][j].Quo(aug[pivotRow][j], scale)
		}
		for row := 0; row < m; row++ {
			if row == pivotRow || ratIsZero(aug[row][col]) {
				continue
			}
			factor := new(big.Rat).Set(aug[row][col])
			for j := col; j <= n; j++ {
				tmp := new(big.Rat).Mul(factor, aug[pivotRow][j])
				aug[row][j].Sub(aug[row][j], tmp)
			}
		}
		pivotCol = append(pivotCol, col)
		pivotRow++
	}

	rank := len(pivotCol)

	for row := rank; row < m; row++ {
		if !ratIsZero(aug[row][n]) {
			return 0
		}
	}

	isPivot := make(map[int]bool)
	for _, c := range pivotCol {
		isPivot[c] = true
	}
	freeVars := make([]int, 0)
	for j := 0; j < n; j++ {
		if !isPivot[j] {
			freeVars = append(freeVars, j)
		}
	}

	sumTarget := int64(0)
	for _, t := range target {
		sumTarget += int64(t)
	}

	bestTotal := sumTarget + 1

	freeVals := make([]*big.Rat, len(freeVars))
	for i := range freeVals {
		freeVals[i] = new(big.Rat)
	}

	var enumerate func(int, int64)
	enumerate = func(idx int, freeSum int64) {
		if freeSum >= bestTotal {
			return
		}
		if idx == len(freeVars) {
			total := freeSum
			for k := 0; k < rank; k++ {
				val := new(big.Rat).Set(aug[k][n])
				for fi, fv := range freeVars {
					tmp := new(big.Rat).Mul(aug[k][fv], freeVals[fi])
					val.Sub(val, tmp)
				}
				if !ratIsNonNegInt(val) {
					return
				}
				total += val.Num().Int64()
				if total >= bestTotal {
					return
				}
			}
			bestTotal = total
			return
		}

		fv := freeVars[idx]

		ub := sumTarget
		for k := 0; k < rank; k++ {
			if ratIsZero(aug[k][fv]) {
				continue
			}
			if aug[k][fv].Sign() > 0 {
				allRemNonNeg := true
				for fi := idx + 1; fi < len(freeVars); fi++ {
					if aug[k][freeVars[fi]].Sign() < 0 {
						allRemNonNeg = false
						break
					}
				}
				if allRemNonNeg {
					rem := new(big.Rat).Set(aug[k][n])
					for fi := 0; fi < idx; fi++ {
						tmp := new(big.Rat).Mul(aug[k][freeVars[fi]], freeVals[fi])
						rem.Sub(rem, tmp)
					}
					limit := new(big.Rat).Quo(rem, aug[k][fv])
					if limit.Sign() < 0 {
						ub = -1
						break
					}
					floorVal := new(big.Int).Div(limit.Num(), limit.Denom())
					limInt := floorVal.Int64()
					if limInt < ub {
						ub = limInt
					}
				}
			}
		}
		if bestTotal-1-freeSum < ub {
			ub = bestTotal - 1 - freeSum
		}

		for v := int64(0); v <= ub; v++ {
			freeVals[idx].SetInt64(v)
			enumerate(idx+1, freeSum+v)
		}
	}

	enumerate(0, 0)

	if bestTotal > sumTarget {
		return 0
	}
	return int(bestTotal)
}
