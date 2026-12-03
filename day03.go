package main

import (
	"fmt"
	"os"
	"strings"
)

type day3 struct{}

func (day3) readData() [][]rune {
	data, _ := os.ReadFile("day03_data.txt")
	lines := strings.Split(string(data), "\n")
	grid := make([][]rune, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}

	return grid
}

func (self day3) Solution_1() {
	grid := self.readData()

	counter := 0
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[0]); c++ {
			if grid[r][c] == '#' {
				for s := c + 1; s < len(grid[0]); s++ {
					if grid[r][s] != '#' {
						continue
					}

					l := s - c
					if r+l < len(grid) && grid[r+l][c] == '#' && grid[r+l][s] == '#' {
						counter++
					}
				}
			}
		}
	}

	fmt.Printf("Number of squares: %d\n", counter)
}

func (self day3) Solution_2() {
	grid := self.readData()

	counter := 0
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[0]); c++ {
			if grid[r][c] == '#' {

				for secondRow := r; secondRow < len(grid); secondRow++ {
					for secondCol := c + 1; secondCol < len(grid[0]); secondCol++ {
						if grid[secondRow][secondCol] != '#' {
							continue
						}
						
						xShift := secondCol - c
							yShift := secondRow - r

							thirdRow := secondRow + xShift
							thirdCol := secondCol - yShift

							fourthRow := thirdRow - yShift
							fourthCol := thirdCol - xShift

							if thirdRow < len(grid) && fourthCol >= 0 && grid[thirdRow][thirdCol] == '#' && grid[fourthRow][fourthCol] == '#' {
								counter++
							}
					}
				}

			}
		}
	}

	fmt.Printf("Number of squares: %d\n", counter)
}
