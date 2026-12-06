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

	// size := int(math.Sqrt(float64(max_k))) // they threw a 2025 in there to throw me off, the fuckers
	size := int(math.Sqrt(float64(len(graph))))

	search := []map[int]struct{}{}

	for _, c := range corners {
		// step outwards from the corner one unit at a time
		found := map[int]struct{}{c: {}} // start at corner
		last := map[int]struct{}{c: {}}  // this will store the vertices to search from

		for range size - 1 {
			new := map[int]struct{}{} // this will store the recently found vertices
			for s, _ := range last {
				// for each of the last vertices, insert each of its adjacent vertices into new and found
				for n, _ := range graph[s] {
					_, ok := found[n]

					if ok {
						continue
					}

					found[n] = struct{}{}
					new[n] = struct{}{}
				}
			}
			last = new
		}

		search = append(search, last)
	}

	for k, _ := range search[0] {
		_, ok1 := search[1][k]
		_, ok2 := search[2][k]
		_, ok3 := search[3][k]

		if ok1 && ok2 && ok3 {
			fmt.Println(k)
		}
	}

}
