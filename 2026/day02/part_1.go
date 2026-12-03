package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
)

// RotateLeft shifts elements left by k positions in-place.
func RotateLeft[S ~[]E, E any](s S, k int) {
	n := len(s)
	if n == 0 {
		return
	}
	k %= n
	if k < 0 {
		k += n
	}
	if k == 0 {
		return
	}
	slices.Reverse(s[:k])
	slices.Reverse(s[k:])
	slices.Reverse(s)
}

// dis tells you how far a command takes you given your current pos
func dis(cmd, pos byte) int {
	lkp := map[byte]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	cols := []byte("roygbv")
	dists := []int{6, 1, 2, 3, 4, 5}
	RotateLeft(cols, lkp[pos]) // cols now starts at the given pos

	for i, dist := range dists {
		lkp[cols[i]] = dist
	}

	return lkp[cmd]
}

func main() {
	// ----- Boilerplate file processing -----
	// 1. Open the file
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// 2. Create a string to store the inputs
	var program string

	// 3. Read the file line by line
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	program = scanner.Text()

	// 4. Check for errors during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	// ----- Boilerplate file processing -----

	pos := byte('r')
	total := 0

	for _, cmd := range []byte(program) {
		total += dis(cmd, pos)
		pos = cmd
	}

	fmt.Println(total)
}
