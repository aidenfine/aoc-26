package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strings"
)

// build two matrix's???
func partA(input []string) int {
	mp := make(map[string][]string) // lightId: connected lights

	for _, pattern := range input {
		idMap := []string{}
		var id string

		patternMap := strings.FieldsFunc(pattern, func(r rune) bool {
			return r == '-' || r == ','
		})

		// this could prob be simplified
		for i, _ := range patternMap {
			if i == 0 {
				id = patternMap[i]
				continue
			}
			if val, ok := mp[patternMap[i]]; ok {
				val = append(val, id)
				mp[patternMap[i]] = val
			} else {
				mp[patternMap[i]] = []string{}
			}
			idMap = append(idMap, patternMap[i])
		}

		mp[id] = idMap
	}
	slog.Info("log", "mp", mp, "len of mp", len(mp))
	return 1

}

func main() {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.Split(strings.TrimSpace(string(f)), "\n")
	fmt.Println(partA(input))
}
