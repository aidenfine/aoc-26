package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strings"
)

func partA(input [][]string) int {

	treePosByRow := make(map[int][]int) // row #: [col#, ...]
	for j := range len(input[0]) {
		for k := range len(input) {
			// store all positions of "#"
			if input[j][k] == "#" {
				treePosByRow[j] = append(treePosByRow[j], k)
			}
		}
	}

	for row, treeList := range treePosByRow {

		// skip this row it would be impossible to have a square
		if len(treeList) < 2 {
			continue
		}

		for i, col := range treeList {

		}
	}

	slog.Info("tree positions", "map", treePosByRow)
	return 1

}

func main() {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(f)), "\n")

	grid := [][]string{}

	for _, line := range lines {
		row := strings.Split(line, "")
		grid = append(grid, row)
	}

	fmt.Println(partA(grid))

}
