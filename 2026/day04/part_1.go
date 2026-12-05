package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func check(barcode string, r int) bool {
	// check if a instruction set of length r is possible
	// assume r <= len(barcode)
	// barcode = ??bg?v??, r=3
	// barcode[0] = barcode[3] = barcode[6]
	// barcode[1] = barcde[4] = barcode[7]
	// barcode[2] = barcode[5]

	q := len(barcode) / r
	if len(barcode)%q != 0 {
		q++
	}

	for i := range r {
		c := barcode[i]
		for j := i; j < len(barcode); {
			test := barcode[j]

			if c == '?' {
				c = test
			} else if c != test && test != '?' {
				return false
			}

			j += r
		}
	}

	return true
}

func min_inst(barcode string) int {
	for r := 1; r <= len(barcode); r++ {
		// will check if an instruction set of length r is possible
		if check(barcode, r) {
			return r
		}
	}

	return len(barcode)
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

	total := 0

	for _, line := range lines {
		total += min_inst(line)
	}

	fmt.Println(total)
}
