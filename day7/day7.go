package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type ParsedInstruction struct {
	InstructionTargets string
	IsAt               bool
	Location           string
	IsBetween          bool
	Between            [2]string
	From               string
	Offset             [2]int
}
type Coordinate struct {
	X int
	Y int
}

func parse(instruction []string) ParsedInstruction {
	p := ParsedInstruction{
		InstructionTargets: instruction[0],
	}

	if instruction[2] == "at" {
		p.IsAt = true
		p.Location = instruction[3]
	} else if instruction[2] == "between" {
		p.IsBetween = true
		p.Between = [2]string{
			instruction[3],
			instruction[5],
		}
	} else {
		p.Offset[0], _ = strconv.Atoi(
			strings.Split(instruction[2], ",")[0],
		)

		p.Offset[1], _ = strconv.Atoi(
			strings.Split(instruction[2], ",")[1],
		)

		p.From = instruction[4]
	}

	return p
}

func findLocation(a string, locations map[string]ParsedInstruction) Coordinate {

	instruction, ok := locations[a]
	if !ok {
		slog.Error("a could not be found", "a", a)
	}

	if instruction.IsAt {
		coords := strings.Split(instruction.Location, ",")

		x, _ := strconv.Atoi(coords[0])
		y, _ := strconv.Atoi(coords[1])

		return Coordinate{X: x, Y: y}
	}

	// offset
	if instruction.From != "" {
		home := findLocation(instruction.From, locations)
		return Coordinate{
			X: home.X + instruction.Offset[0],
			Y: home.Y + instruction.Offset[1],
		}
	}

	if instruction.IsBetween {
		a := findLocation(instruction.Between[0], locations)
		b := findLocation(instruction.Between[1], locations)
		return Coordinate{X: (a.X + b.X) / 2, Y: (a.Y + b.Y) / 2}
	}
	return Coordinate{}

}

func partA(instructions []string, targetLocation string) Coordinate {
	locations := make(map[string]ParsedInstruction)

	for _, instruction := range instructions {
		p := strings.Split(instruction, " ")
		parsedP := parse(p)
		locations[parsedP.InstructionTargets] = parsedP
	}

	fmt.Println(locations["X"])
	return findLocation(targetLocation, locations)
}

func main() {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.Split(strings.TrimSpace(string(f)), "\n")
	fmt.Println(partA(input, "SHOVEL"))
	// fmt.Println(partA(input, "X"))
}
