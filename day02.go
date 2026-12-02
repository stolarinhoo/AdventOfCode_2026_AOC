package main

import (
	"fmt"
	"log"
	"os"
)

type day2 struct{}

func (day2) readData() string {
	data, err := os.ReadFile("day02_data.txt")
	if err != nil {
		log.Fatal(err)
	}

	return string(data)
}

func (self day2) solution_1() {
	program := self.readData()
	positions := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	startIndex := 0
	travelledRoute := 0
	for _, c := range program {
		target := positions[c]

		if startIndex >= target {
			travelledRoute += 6 - startIndex
			startIndex = positions['r']
		}
		travelledRoute += target - startIndex
		startIndex = target

	}
	fmt.Printf("Travelled route: %d\n", travelledRoute)
}

func (self day2) solution_2() {
	program := self.readData()

	positions := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	counter := map[rune]int{}
	for _, c := range program {
		counter[c]++
	}
	optimalOrder := []rune{'r', 'v', 'b', 'g', 'y', 'o'}

	startIndex := 0
	travelledRoute := 0
	for _, c := range optimalOrder {
		for i := 0; i < counter[c]; i++ {
			target := positions[c]

			if startIndex >= target {
				travelledRoute += 6 - startIndex
				startIndex = 0
			}

			travelledRoute += target - startIndex
			startIndex = target
		}
	}

	fmt.Printf("Travelled route: %d\n", travelledRoute)
}
