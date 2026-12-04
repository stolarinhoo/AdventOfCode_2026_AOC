package main

import (
	"fmt"
	"os"
	"strings"
)

type day4 struct{}

func (day4) readData() []string {
	data, _ := os.ReadFile("day04_data.txt")
	return strings.Split(string(data), "\n")
}

func (self day4) solution_1() {
	codes := self.readData()

	result := 0
	for _, code := range codes {
		for l := 1; l <= len(code); l++ {
			columns := make([]rune, len(code))
			valid := true

			for i, c := range code {
				if c == '?' {
					continue
				}

				col := i % l

				if columns[col] == 0 {
					columns[col] = c
				} else if columns[col] != c {
					valid = false
					break
				}
			}

			if valid {
				result += l
				break
			}
		}

	}
	fmt.Printf("Result: %d\n", result)

}

func (self day4) solution_2() {
	codes := self.readData()
	code := strings.Join(codes, "")

	result := 0

	for l := 1; l <= len(code); l++ {
		columns := make([]rune, len(code))
		valid := true

		for i, c := range code {
			if c == '?' {
				continue
			}

			col := i % l

			if columns[col] == 0 {
				columns[col] = c
			} else if columns[col] != c {
				valid = false
				break
			}
		}

		if valid {
			result += l
			break
		}
	}

	
	fmt.Printf("Result: %d\n", result)

}
