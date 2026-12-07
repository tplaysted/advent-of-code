package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func resolve(line string, lookup map[string]string, coords *map[string][]int) (int, int) {
	// recursively resolve coords of a point
	split := strings.Split(line, " ")
	point := split[0]
	xy, ok := (*coords)[point]

	if ok { // already has it so terminate
		(*coords)[point] = []int{xy[0], xy[1]} // does in place assignment
		return xy[0], xy[1]
	}

	if strings.Contains(line, "is at") {
		xy := strings.Split(split[3], ",")
		x, _ := strconv.Atoi(xy[0])
		y, _ := strconv.Atoi(xy[1])
		(*coords)[point] = []int{x, y} // does in place assignment
		return x, y
	}

	if strings.Contains(line, "is between") {
		left, right := split[3], split[5]
		lx, ly := resolve(lookup[left], lookup, coords)
		rx, ry := resolve(lookup[right], lookup, coords)
		(*coords)[point] = []int{(lx + rx) / 2, (ly + ry) / 2} // does in place assignment
		return (lx + rx) / 2, (ly + ry) / 2
	}

	if strings.Contains(line, "from") {
		p := split[4]
		px, py := resolve(lookup[p], lookup, coords)
		offset := strings.Split(split[2], ",")
		ox, _ := strconv.Atoi(offset[0])
		oy, _ := strconv.Atoi(offset[1])
		(*coords)[point] = []int{px + ox, py + oy} // does in place assignment
		return px + ox, py + oy
	}

	return -1, -1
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

	// 4. Check for errors during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	// ----- Boilerplate file processing -----
	lookup := map[string]string{} // so we can lookup the instructions for any point
	coords := map[string][]int{}  // will store coords of each point

	for _, line := range lines {
		split := strings.Split(line, " ")[0]
		lookup[split] = line
	}

	x, y := resolve(lookup["SHOVEL"], lookup, &coords)

	fmt.Println(x, y, len(coords))

}
