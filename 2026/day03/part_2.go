package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type pt struct {
	x int
	y int
}

func (p pt) l2() int {
	return p.x*p.x + p.y*p.y
}

func (p pt) dot(q pt) int {
	return p.x*q.x + p.y*q.y
}

func (p pt) plus(q pt) pt {
	return pt{x: p.x + q.x, y: p.y + q.y}
}

func is_square(a, b, c, d pt) bool {
	// a,b,c,d are corners but not in any particular order
	ab := pt{x: b.x - a.x, y: b.y - a.y}
	ac := pt{x: c.x - a.x, y: c.y - a.y}
	ad := pt{x: d.x - a.x, y: d.y - a.y}

	if ab.l2() == ac.l2() && ab.l2()+ac.l2() == ad.l2() {
		return ab.dot(ac) == 0 && ab.plus(ac) == ad
	}

	if ab.l2() == ad.l2() && ab.l2()+ad.l2() == ac.l2() {
		return ab.dot(ad) == 0 && ab.plus(ad) == ac
	}

	if ac.l2() == ad.l2() && ac.l2()+ad.l2() == ab.l2() {
		return ac.dot(ad) == 0 && ac.plus(ad) == ab
	}

	return false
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
	var trees []pt

	for i := 0; i < len(forest); i++ { // count the trees in the forest
		for j := 0; j < len(forest[i]); j++ {
			if forest[i][j] == '#' {
				trees = append(trees, pt{x: i, y: j})
			}
		}
	}

	print(len(trees))

	total := 0

	for i := 0; i < len(trees); i++ {
		for j := i + 1; j < len(trees); j++ {
			for k := j + 1; k < len(trees); k++ {
				for l := k + 1; l < len(trees); l++ {
					tuple := []pt{trees[i], trees[j], trees[k], trees[l]}
					if is_square(tuple[0], tuple[1], tuple[2], tuple[3]) {
						total += 1
					}
				}
			}
		}
	}

	fmt.Println(total)
}
