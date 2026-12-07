package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func update_relations(line string, rel *map[string][]string) {
	// given an instruction, we can update the map of relations for that point
	// and maybe other points that are mentioned in the instruction
	split := strings.Split(line, " ")
	point := split[0]

	if strings.Contains(line, "is at") {
		// only 1 relation to record
		(*rel)[point] = append((*rel)[point], "EQUAL->"+split[3])
	}

	if strings.Contains(line, "is between") {
		// we have 3 pieces of information to add here
		left, right := split[3], split[5]
		(*rel)[point] = append((*rel)[point], "BETWEEN->"+left+","+right)
		(*rel)[left] = append((*rel)[left], "EXTENDS->"+right+","+point)
		(*rel)[right] = append((*rel)[right], "EXTENDS->"+left+","+point)
	}

	if strings.Contains(line, "from") {
		// 2 relations to record
		o, q := split[2], split[4]
		xys := strings.Split(o, ",")
		x, _ := strconv.Atoi(xys[0])
		y, _ := strconv.Atoi(xys[1])
		no := strconv.Itoa(-x) + "," + strconv.Itoa(-y)

		(*rel)[point] = append((*rel)[point], "FROM->"+q+","+o)
		(*rel)[q] = append((*rel)[q], "FROM->"+point+","+no)
	}
}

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
		if lx != -1 && ly != -1 && rx != -1 && ry != -1 {
			(*coords)[point] = []int{(lx + rx) / 2, (ly + ry) / 2} // does in place assignment
			return (lx + rx) / 2, (ly + ry) / 2
		}
	}

	if strings.Contains(line, "from") {
		p := split[4]
		px, py := resolve(lookup[p], lookup, coords)
		offset := strings.Split(split[2], ",")
		ox, _ := strconv.Atoi(offset[0])
		oy, _ := strconv.Atoi(offset[1])
		if px != -1 && py != -1 {
			(*coords)[point] = []int{px + ox, py + oy} // does in place assignment
			return px + ox, py + oy
		}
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
	relations := map[string][]string{} // stores everything we know about each point
	lookup := map[string]string{}      // so we can lookup the instructions for any point
	coords := map[string][]int{}       // will store coords of each point

	for _, line := range lines {
		update_relations(line, &relations)
		split := strings.Split(line, " ")[0]
		lookup[split] = line
	}

	for p, p_rel := range relations {
		for q, q_rel := range relations {
			// if two points share at least one relation, they must be the same (congruent)
			// therefore they must share all relations
			if p == q {
				continue
			}

			for _, rp := range p_rel {
				for _, rq := range q_rel {
					if rp == rq {
						relations[p] = append(relations[p], "CONGRUENT->"+q)
					}
				}
			}
		}
	}

	for _ = range 10 {
		// alternate iteration:
		// try to resolve the coords of as many points as you can a la part 1
		// propagate those findings around according to the CONGRUENT relations
		// repeat until something happens
		// this doesn't quite work, long chains of congruences will not propagate
		// one idea might be to collapse the chains of congruences before doing this

		for p, line := range lookup {
			_, ok := coords[p]

			if ok {
				continue
			}

			resolve(line, lookup, &coords)
		}

		for p, rel := range relations {
			_, ok := coords[p]

			if !ok {
				continue
			}

			for _, r := range rel {
				split := strings.Split(r, "->")
				if split[0] == "CONGRUENT" {
					q := split[0]
					coords[q] = []int{coords[p][0], coords[p][1]}
				}
			}
		}

		_, ok := coords["BB"]

		fmt.Println(len(coords))

		if ok {
			break
		}
	}

	p := "QPQM"
	x, y := resolve(lookup[p], lookup, &coords)
	fmt.Println(p, relations[p], x, y)

	// pend := map[string]struct{}{}
	// fmt.Println(resolve_point("SHOVEL", relations, &pend))

}
