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

func reachable(num int, buttons []string, found *map[int]string, depth int) {
	if depth == 0 {
		return
	}

	pre := (*found)[num]
	length := strings.Count(pre, "]")

	for _, btn := range buttons {
		new := apply(btn, num)
		old, ok := (*found)[new]
		len_old := strings.Count(old, "]")

		if ok {
			if length+1 < len_old {
				fmt.Println(old, pre+btn)
				(*found)[new] = pre + btn
			}
		} else {
			(*found)[new] = pre + btn

		}

		reachable(new, buttons, found, depth-1)
	}

	return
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
	found := map[int]string{0: ""}
	reachable(0, buttons, &found, 3)
	fmt.Println(found)

	total := 0

	for k, _ := range found {
		total += k
	}

	fmt.Println(total)
}
