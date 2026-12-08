package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func reverseString(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func partA(input []string) string {
	seed := input[0]
	start, _ := strconv.Atoi(input[1])
	length, _ := strconv.Atoi(input[2])

	pwString := seed

	for n := 1; len(pwString) < start+length-1; n++ {
		l := n - 1
		r := l + n
		pwString += reverseString(pwString[l:r])
	}

	return pwString[start-1 : start+length-1]

}
func main() {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.Split(strings.TrimSpace(string(f)), "\n")
	fmt.Println(input)
	fmt.Println(partA(input))

}
