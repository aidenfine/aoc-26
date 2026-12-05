package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strings"
)

func partA(input []string) int {
	res := 0
	for _, str := range input {
		currStr := ""
		for _, c := range str {
			currStr += string(c)
			tmpStr := strings.Repeat(currStr, (len(str)+len(currStr)-1)/len(currStr))

			isMatch := true
			slog.Info("curr log", "currStr", currStr, "tmpStr", tmpStr)
			tmpCurrStr := []byte(currStr)

			for i, _ := range str {
				if str[i] == '?' {
					continue
				}

				tmpPos := i % len(currStr)
				if tmpCurrStr[tmpPos] == '?' {
					tmpCurrStr[tmpPos] = str[i]
				} else if tmpCurrStr[tmpPos] != str[i] {
					isMatch = false
					break
				}

			}

			if isMatch {
				slog.Info("match found", "str", str, "currStr", currStr)
				res += len(currStr)
				break
			}
		}
	}

	return res

}

func partB(input string) int {
	res := 0
	currStr := ""
	for _, c := range input {
		currStr += string(c)
		tmpStr := strings.Repeat(currStr, (len(input)+len(currStr)-1)/len(currStr))

		isMatch := true
		slog.Info("curr log", "currStr", currStr, "tmpStr", tmpStr)
		tmpCurrStr := []byte(currStr)

		for i, _ := range input {
			if input[i] == '?' {
				continue
			}

			tmpPos := i % len(currStr)
			if tmpCurrStr[tmpPos] == '?' {
				tmpCurrStr[tmpPos] = input[i]
			} else if tmpCurrStr[tmpPos] != input[i] {
				isMatch = false
				break
			}

		}

		if isMatch {
			slog.Info("match found", "input", input, "currStr", currStr)
			res += len(currStr)
			break
		}
	}

	return res
}

func main() {

	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	inputA := strings.Split(strings.TrimSpace(string(f)), "\n")
	inputB := strings.Join(inputA, "") // dumb way to do this.
	fmt.Println(inputB)
	// fmt.Println(partA(inputA))
	fmt.Println(partB(inputB))

}
