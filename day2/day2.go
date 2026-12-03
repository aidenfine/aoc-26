package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

// r -> o -> y -> g -> b -> v

func partA() int {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	stops := strings.TrimSpace(string(f)) // where robot should stop next
	var res int
	distFromRed := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	maxDist := len(distFromRed)
	var prevStop byte = 'r'

	for i := range len(stops) {

		if stops[i] == prevStop {
			res += maxDist
			prevStop = stops[i]
			continue
		}

		prevStopRDist := distFromRed[prevStop]
		currStopRDist := distFromRed[stops[i]]

		distToTravel := (currStopRDist - prevStopRDist + maxDist) % maxDist

		res += distToTravel
		prevStop = stops[i]
	}
	return res
}

func partB() int {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	stops := strings.TrimSpace(string(f)) // where robot should stop next
	stopMap := map[byte]int{}
	var res int
	var prevStop byte = 'r'
	distFromRed := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	maxDist := len(distFromRed)

	// make stopMap
	for i := range len(stops) {
		stopMap[stops[i]]++
	}

	remaining := len(stops)

	for remaining > 0 {
		bestColor := byte(0)
		maxDistance := -1

		for color, count := range stopMap {
			if count == 0 {
				continue
			}

			// we know this will be a max distance, since k -> k will be max.
			if prevStop == color {
				bestColor = color
				maxDistance = 6
				continue
			} else {
				// check possible values
				prevStopRDist := distFromRed[prevStop]
				currStopRDist := distFromRed[color]
				distToTravel := 6 - ((currStopRDist - prevStopRDist + maxDist) % maxDist)
				if distToTravel > maxDistance {
					bestColor = color
					maxDistance = distToTravel
				}
			}
		}

		stopMap[bestColor]--
		res += maxDistance
		remaining--
		prevStop = bestColor

	}
	return res
}

func main() {

	fmt.Println(partA())

	fmt.Println(partB())

}
