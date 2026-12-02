package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type day1 struct{}

func (day1) readData() []string {
	data, _ := os.ReadFile("day01_data.txt")
	return strings.Split(string(data), "\n")
}

func (self day1) solution_1() {
	data := self.readData()

	counter := map[int]int{}
	for _, line := range data {
		line = strings.TrimSpace(line)
		num, _ := strconv.Atoi(line)
		counter[num]++
	}

	fmt.Println(len(counter))

	keys := slices.Collect(maps.Keys(counter))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(counter[b], counter[a])
	})

	// for _, k := range keys {
	// 	fmt.Printf("key: %d, value: %d\n", k, counter[k])
	// }

	fmt.Println(keys[:3])
	result := keys[0] * keys[1] * keys[2]
	fmt.Println(result)
}

func (self day1) solution_2() {
	data := self.readData()

	counter := map[int]int{}
	for _, line := range data {
		num, _ := strconv.Atoi(line)
		counter[num]++
	}

	fmt.Println(len(counter))

	keys := slices.Collect(maps.Keys(counter))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(counter[a], counter[b])
	})

	// for _, k := range keys {
	// 	fmt.Printf("key: %d, value: %d\n", k, counter[k])
	// }

	fmt.Println(keys[:3])
	result := keys[0] * keys[1] * keys[2]
	fmt.Println(result)
}
