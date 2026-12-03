package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

func main() {
	// ----- Boilerplate file processing -----
	// 1. Open the file
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	// 2. Create a slice to store the lines
	var items []string

	// 3. Read the file line by line
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		items = append(items, scanner.Text())
	}

	// 4. Check for errors during scanning
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	// ----- Boilerplate file processing -----

	ids := make(map[string]int)

	// counting
	for _,id := range items {
		_, exists := ids[id]

		if !exists {
			ids[id] = 1
		} else {
			ids[id] += 1
		}
	}

	answer := 1

	for i:=0; i<3; i++ {
		tk := ""
		top := 10000

		for k,v := range ids {
			if v < top {
				tk = k
				top = v
			}
		}

		val, _ := strconv.Atoi(tk)
		answer *= val
		delete(ids, tk)
	}

	fmt.Println(answer)
}
