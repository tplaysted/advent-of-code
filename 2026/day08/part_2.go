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

func p(n, l int) int {
	return n*(n-1)/2 + l
}

func n(p, l int) int {
	fp, fl := float64(p), float64(l)
	fn := (math.Sqrt(8.0*(fp-fl)+1.0) + 1.0) / 2.0
	return int(fn)
}

func resolve(i, l int) int {
	if i < l {
		return i
	}

	if i == l {
		return 0
	}

	n := n(i, l)
	p := p(n, l)

	if p == i {
		return resolve(2*(n-1), l)
	}

	return resolve(2*(n-1)-(i-p), l)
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
	seed := strings.Split(lines[0], " ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], " ")[2])
	length, _ := strconv.Atoi(strings.Split(lines[2], " ")[2])
	start += 100000000000000
	l := len(seed)

	pw := ""

	for i := start - 1; i < start+length-1; i++ {
		pw += string(seed[resolve(i, l)])
	}

	fmt.Println(pw)

}
