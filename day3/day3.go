package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"slices"
	"strings"
)

func partA(input [][]string) int {

	var res int

	treePosByRow := make(map[int][]int) // row #: [col#, ...]
	for row := range input {
		for col := range input[row] {
			if input[row][col] == "#" {
				treePosByRow[row] = append(treePosByRow[row], col)
			}
		}
	}

	for row, treeList := range treePosByRow {
		// skip this row it would be impossible to have a square
		if len(treeList) < 2 {
			continue
		}
		slog.Info("row in loop", "row", row, "tree list", treeList)

		for i := range len(treeList) {
			for j := i + 1; j < len(treeList); j++ {
				// check pairs
				dist := treeList[i] - treeList[j]
				bottomEdge := row + dist

				// bottom edge cannot exist if not at least 2 points
				if len(treePosByRow[bottomEdge]) < 2 {
					continue
				}

				// is a valid square
				if slices.Contains(treePosByRow[bottomEdge], treeList[i]) && slices.Contains(treePosByRow[bottomEdge], treeList[j]) {
					res++
				}

			}
		}
	}

	slog.Info("tree positions", "map", treePosByRow)
	return res

}

func partB(input [][]string) int {

	var res int

	treePosByRow := make(map[[2]int]bool) // row #: [col#, ...]
	for row := range input {
		for col := range input[row] {
			if input[row][col] == "#" {
				treePosByRow[row] = append(treePosByRow[row], col)
			}
		}
	}

	for row, treeList := range treePosByRow {
		slog.Info("row in loop", "row", row, "tree list", treeList)

		for i := range len(treeList) {
			for j := i + 1; j < len(treeList); j++ {

				// can we calculate all possible squares?? and if the point doesnt exist?
			}
		}
	}

	slog.Info("tree positions", "map", treePosByRow)
	return res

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
	fmt.Println(partB(grid))

}
