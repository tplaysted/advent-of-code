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

// best tells you which command to use for a given pos, taking into acc which cmds are available
func best(cmds map[byte]int, pos byte) (byte, int) {
	if cmds[pos] > 0 {
		return pos, 6
	}

	lkp := map[byte]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	cols := []byte("roygbv")
	dists := []int{6, 1, 2, 3, 4, 5}
	RotateLeft(cols, lkp[pos]) // cols now starts at the given pos

	for i, dist := range dists {
		lkp[cols[i]] = dist
	}

	for _, cmd := range slices.Backward(cols) {
		if cmds[cmd] > 0 {
			return cmd, lkp[cmd]
		}
	}

	return 'x', 0 // special terminator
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

	cmds := map[byte]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}
	pos := byte('r')
	total := 0

	for _, col := range []byte(program) {
		cmds[col] += 1
	}

	fmt.Println(cmds)

	for {
		cmd, dist := best(cmds, pos)

		fmt.Println(string(cmd), dist)

		if cmd == 'x' {
			break
		}

		total += dist
		cmds[cmd] -= 1
		pos = cmd
	}

	fmt.Println(total)
}
