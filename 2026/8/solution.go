package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	content, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	partOne(string(content))
	partTwo(string(content))
}

func partOne(content string) {
	lines := strings.Split(content, "\n")

	seed := strings.TrimPrefix(lines[0], "Seed: ")
	passwordStart, err := strconv.Atoi(strings.TrimPrefix(lines[1], "Password start: "))
	if err != nil {
		log.Fatal(err)
	}
	passwordLength, err := strconv.Atoi(strings.TrimPrefix(lines[2], "Password length: "))
	if err != nil {
		log.Fatal(err)
	}

	for n := 1; len(seed) < passwordStart+passwordLength-1; n++ {
		start := n - 1
		chunk := seed[start : start+n]
		seed = seed + reverse(chunk)
	}

	password := seed[passwordStart-1 : passwordStart-1+passwordLength]
	fmt.Println(password)
}

func reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}

func partTwo(content string) {
	lines := strings.Split(content, "\n")

	seed := strings.TrimPrefix(lines[0], "Seed: ")
	passwordStart, err := strconv.ParseInt(strings.TrimPrefix(lines[1], "Password start: "), 10, 64)
	if err != nil {
		log.Fatal(err)
	}
	passwordLength, err := strconv.Atoi(strings.TrimPrefix(lines[2], "Password length: "))
	if err != nil {
		log.Fatal(err)
	}

	passwordStart += 100000000000000

	var password strings.Builder
	for i := int64(0); i < int64(passwordLength); i++ {
		password.WriteByte(letterAt(seed, passwordStart+i))
	}
	fmt.Println(password.String())
}

func letterAt(seed string, pos int64) byte {
	L := int64(len(seed))
	for pos > L {
		n := stepContaining(L, pos)
		before := L + (n-1)*n/2
		offset := pos - before
		pos = 2*n - offset
	}
	return seed[pos-1]
}

func stepContaining(L, pos int64) int64 {
	need := pos - L
	// Find the smallest N with N*(N+1)/2 >= need
	lo, hi := int64(1), int64(1)
	for triangle(hi) < need {
		hi *= 2
	}
	for lo < hi {
		mid := (lo + hi) / 2
		if triangle(mid) >= need {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

func triangle(n int64) int64 {
	return n * (n + 1) / 2
}
