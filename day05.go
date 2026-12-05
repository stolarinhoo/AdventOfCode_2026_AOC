package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type day5 struct{}

func (day5) readData() []string {
	data, _ := os.ReadFile("day05_data.txt")
	fmt.Println(string(data))
	return strings.Split(string(data), " ")
}

func (self day5) solution_1() {
	buttons := self.readData()
	values := []int{}

	result := 0
	subset := []string{}
	var dfs func(int)
	dfs = func(i int) {
		if i == len(buttons) || len(subset) == 3 {
			resolved := resolveButtons_1(subset)
			if !slices.Contains(values, resolved) {
				values = append(values, resolved)
			}
			return
		}
		subset = append(subset, buttons[i])
		dfs(0)
		subset = subset[:len(subset)-1]
		dfs(i + 1)
	}

	dfs(0)
	for _, value := range values {
		result += value
	}
	fmt.Printf("Result: %d", result)
}

func resolveButtons_1(buttons []string) int {
	if len(buttons) == 0 {
		return 0
	}
	result := "0"
	for _, button := range buttons {
		switch {
		case strings.Contains(button, "*"):
			button = button[2 : len(button)-1]
			l, _ := strconv.Atoi(result)
			r, _ := strconv.Atoi(button)
			result = strconv.Itoa(l * r)
		case strings.Contains(button, "/"):
			button = button[2 : len(button)-1]
			l, _ := strconv.Atoi(result)
			r, _ := strconv.Atoi(button)
			if r != 0 {
				result = strconv.Itoa(l / r)
			} else {
				return 0
			}
		case strings.Contains(button, "->"):
			button = button[1 : len(button)-1]
			replacement := strings.Split(button, "->")
			result = strings.Replace(result, replacement[0], replacement[1], -1)
		case strings.Contains(button, "oct"):
			n, _ := strconv.Atoi(result)
			result = strconv.FormatInt(int64(n), 8)
		case strings.Contains(button, "bksp"):
			if len(result) > 1 {
				result = result[:len(result)-1]
			} else {
				return 0
			}
		default:
			button = button[1 : len(button)-1]
			if result == "0" {
				result = button
			} else {
				result = result + button
			}
		}

	}
	resInt, _ := strconv.Atoi(result)
	return resInt
}

func (self day5) solution_2() {
	buttons := self.readData()
	result := 0

	visited := make(map[int]bool)
	subset := []string{}

	var dfs func(int)
	dfs = func(i int) {
		if i == 0 {
			val := resolveButtons_2(subset)
			if visited[val] {
				return
			}
			visited[val] = true
		}
		if i >= len(buttons) {
			return
		}


		subset = append(subset, buttons[i])
		dfs(0)
		subset = subset[:len(subset)-1]
		dfs(i + 1)
	}

	dfs(0)
	for value := range visited {
		result += value
	}
	fmt.Printf("Result: %d", result)
}


func resolveButtons_2(buttons []string) int {
	if len(buttons) == 0 {
		return 0
	}
	result := "0"
	for _, button := range buttons {
		

		switch {
		case strings.Contains(button, "*"):
			button = button[2 : len(button)-1]
			l, _ := strconv.Atoi(result)
			r, _ := strconv.Atoi(button)
			result = strconv.Itoa(l * r)
		case strings.Contains(button, "/"):
			button = button[2 : len(button)-1]
			l, _ := strconv.Atoi(result)
			r, _ := strconv.Atoi(button)
			if r != 0 {
				result = strconv.Itoa(l / r)
			} else {
				return 0
			}
		case strings.Contains(button, "->"):
			button = button[1 : len(button)-1]
			replacement := strings.Split(button, "->")
			result = strings.Replace(result, replacement[0], replacement[1], -1)
		case strings.Contains(button, "oct"):
			n, _ := strconv.Atoi(result)
			result = strconv.FormatInt(int64(n), 8)
		case strings.Contains(button, "bksp"):
			if len(result) > 1 {
				result = result[:len(result)-1]
			} else {
				return 0
			}
		default:
			button = button[1 : len(button)-1]
			if result == "0" {
				result = button
			} else {
				result = result + button
			}
		}
		 

	}
	resInt, _ := strconv.Atoi(result)
	if resInt > 9999 {
		return 0
	} else {
		return resInt
	}
	
}