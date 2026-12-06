package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func update(line string, graph *map[int]map[int]struct{}) {
	// updates a graph according to adjacencies in "line"
	split := strings.Split(line, "-")
	edges := strings.Split(split[1], ",")
	v, _ := strconv.Atoi(split[0])

	for _, edge := range edges {
		e, _ := strconv.Atoi(edge)

		if (*graph)[v] == nil {
			(*graph)[v] = map[int]struct{}{}
		}

		if (*graph)[e] == nil {
			(*graph)[e] = map[int]struct{}{}
		}

		(*graph)[v][e] = struct{}{}
		(*graph)[e][v] = struct{}{} // symmetry
	}
}

func dist_from_corner(c, k, size int, graph map[int]map[int]struct{}) int {
	// find the (horizontal) distance between a vertex k and corner c
	dist := -1

	// step outwards from the corner one unit at a time
	found := map[int]struct{}{c: {}} // start at corner
	last := map[int]struct{}{c: {}}  // this will store the vertices to search from

	for i := range 2 * (size - 1) {
		new := map[int]struct{}{} // this will store the recently found vertices
		for s, _ := range last {
			// for each of the last vertices, insert each of its adjacent vertices into new and found
			for n, _ := range graph[s] {
				_, ok := found[n]

				if ok {
					continue
				}

				if n == k {
					dist = i
				}

				found[n] = struct{}{}
				new[n] = struct{}{}
			}
		}
		last = new
	}
	//return (size - 1 - ab[1] + ab[0]) / 2, (1 - size + ab[1] + ab[0]) / 2
	return dist + 1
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
	graph := map[int]map[int]struct{}{}

	for _, line := range lines {
		update(line, &graph)
	}

	// the center node is equidistant from each corner

	corners := []int{}

	for k, v := range graph {
		if len(v) == 2 { // corners are adjacgent to exactly 2 vertices
			corners = append(corners, k)
		}
	}

	// size := int(math.Sqrt(float64(max_k))) // now I know why they did that
	size := int(math.Sqrt(float64(len(graph))))

	c1, c2 := corners[0], 0 // these will be locating corners (0,0) and (size-1, 0)

	for _, c := range corners {
		if dist_from_corner(c1, c, size, graph) == size-1 {
			c2 = c
			break
		}
	}

	for i := range 3 { // colocate 1,2,3 with diagonal lines
		a, b := dist_from_corner(c1, i+1, size, graph), dist_from_corner(c2, i+1, size, graph)
		x := (size + a - b) / 2
		y := a - x
		fmt.Println(x, y)
	}

	a, b := dist_from_corner(c1, 2026, size, graph), dist_from_corner(c2, 2026, size, graph)
	x := (size + a - b) / 2
	y := a - x

	fmt.Println(x, y) // I manually solved for the affine transform with pen and paper, fight me
}
