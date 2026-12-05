package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var append_re = regexp.MustCompile(`\[[0-9]\]`)
var mul_re = regexp.MustCompile(`\[\*[0-9]\]`)
var div_re = regexp.MustCompile(`\[/[0-9]\]`)
var rep_re = regexp.MustCompile(`\[[0-9]->[0-9]\]`)

func apply(btn string, num int) int {
	if btn == "[bksp]" {
		return num / 10
	}

	if btn == "[oct]" {
		oct, _ := strconv.Atoi(strconv.FormatInt(int64(num), 8))
		return oct
	}

	if append_re.MatchString(btn) {
		r, _ := strconv.Atoi(string(btn[1]))

		if num == 0 {
			return r
		}

		return num*10 + r
	}

	if div_re.MatchString(btn) {
		r, _ := strconv.Atoi(string(btn[2]))
		return num / r
	}

	if mul_re.MatchString(btn) {
		r, _ := strconv.Atoi(string(btn[2]))
		return num * r
	}

	if rep_re.MatchString(btn) {
		s := strings.ReplaceAll(strconv.FormatInt(int64(num), 10), string(btn[1]), string(btn[4]))
		r, _ := strconv.Atoi(string(s))

		return r
	}

	return 0
}

func main() {
	// ----- Boilerplate file processing -----
	// 1. Open the file
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// 3. Read the file line by line
	scanner := bufio.NewScanner(file)
	scanner.Scan()
	buttons := strings.Split(scanner.Text(), " ")

	// 4. Check for errors during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	// ----- Boilerplate file processing -----
	// i need to get better at planning before i start a problem
	// build a directed graph of 4 dig numbers
	// a -> b if b is reached from a with one button press
	// start with the graph as [0]
	// for each new node in the graph, update the graph if any new nums can be reached
	// repeat

	found := map[int]int{0: 0} // values are not needed, but O(1) lookup
	last := []int{0}

	for {
		new := []int{}

		for _, v := range last {
			for _, btn := range buttons {
				n := apply(btn, v)

				_, ok := found[n]

				if ok || n > 9999 {
					continue
				}

				found[n] = 0
				new = append(new, n)
			}
		}

		if len(new) == 0 {
			break
		}

		last = new
	}

	total := 0

	for k, _ := range found {
		total += k
	}

	fmt.Println(total)
}
