package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func squares(forest [][]byte, i int, j int) int {
	if forest[i][j] == '.' {
		return 0 // no trees here
	}

	num := 0

	for y := j + 1; y < len(forest[i]) && i+y-j < len(forest); y++ { // iterate across the tree's row
		if forest[i][y] == '#' {
			if forest[i+y-j][j] == '#' && forest[i+y-j][y] == '#' {
				num += 1
			}
		}
	}

	return num
}

func main() {
	// ----- Boilerplate file processing -----
	// 1. Open the file
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// 2. Create a slice to store the lines
	var lines []string

	// 3. Read the file line by line
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	// 4. Make the forest
	forest := make([][]byte, len(lines))
	for i, line := range lines {
		for _, x := range []byte(line) {
			forest[i] = append(forest[i], x)
		}
	}

	// 4. Check for errors during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	// ----- Boilerplate file processing -----

	total := 0

	for i := 0; i < len(forest)-1; i++ {
		for j := 0; j < len(forest[i])-1; j++ {
			total += squares(forest, i, j)
		}
	}

	fmt.Println(total)
}
