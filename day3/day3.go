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

func isTree(point [2]int, treeMap map[int][]int) bool {
	// check bounds
	// slog.Info("point checking", "point", point)
	if col, ok := treeMap[point[0]]; ok {
		// if row exists or has a tree continue to check for the col number
		hasVal := slices.Contains(col, point[1])
		// slog.Info("does tree exist?", "point", point, "hasVal", hasVal)
		return hasVal

	} else {
		// row does not have tree or does not exist exit early
		return false
	}

}

func partB(input [][]string) int {

	foundSquares := make(map[[4][2]int]bool)

	treePosByRow := make(map[int][]int) // row #: [col#, ...]
	for row := range input {
		for col := range input[row] {
			if input[row][col] == "#" {
				treePosByRow[row] = append(treePosByRow[row], col)
			}
		}
	}
	fmt.Println(treePosByRow)
	for r1, r1TreeList := range treePosByRow {
		for _, c1 := range r1TreeList {
			// we need to check other rows

			for r2, r2TreeList := range treePosByRow {
				for _, c2 := range r2TreeList {

					// slog.Info("my cool logs", "r1", r1, "c1", c1, "r2", r2, "c2", c2)
					// wont work for rotating vectors

					// with any two tree's find the "line" between them
					// with this (dist) we can rotate these vectors 90 degrees since the expected shape is a square
					//
					// turn a,b into a vector and rotate it 90 degrees???
					// should we check both rotations
					a, b := [2]int{r1, c1}, [2]int{r2, c2}

					if a == b {
						continue
					}
					p1, p2 := b[0]-a[0], b[1]-a[1]

					vector := [2]int{-p2, p1}

					// create two points from the vector
					c := [2]int{a[0] + vector[0], a[1] + vector[1]}
					d := [2]int{b[0] + vector[0], b[1] + vector[1]}

					// hate passing this map as a val but im tired
					if isTree(c, treePosByRow) && isTree(d, treePosByRow) {
						// ITS A TREE!!!
						point := [4][2]int{a, b, c, d}

						slices.SortFunc(point[:], func(x, y [2]int) int {
							if x[0] != y[0] {
								return x[0] - y[0]
							}
							return x[1] - y[1]
						})

						foundSquares[point] = true
					}

					// check -90 degrees now
					vector = [2]int{p2, -p1}
					c = [2]int{a[0] + vector[0], a[1] + vector[1]}
					d = [2]int{b[0] + vector[0], b[1] + vector[1]}

					if isTree(c, treePosByRow) && isTree(d, treePosByRow) {
						// its another tree.
						point := [4][2]int{a, b, c, d}

						slices.SortFunc(point[:], func(x, y [2]int) int {
							if x[0] != y[0] {
								return x[0] - y[0]
							}
							return x[1] - y[1]
						})

						foundSquares[point] = true
					}

				}
			}

		}
	}
	return len(foundSquares)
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
