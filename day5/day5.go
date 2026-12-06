package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

// possible operations:
// [x] - if displayed val is zero new val is x, else append x to current val
// [*x] - multplies displayed val by x.
// [/x] - divides displayed val by x ROUNDED DOWN!.
// [x->n] replaces all x vals with n val.

// yeah...
func useButton(n int, btn string) int {

	btnRes := 0
	if strings.HasPrefix(btn, "[/") {
		if n == 0 {
			btnRes = n
		}
		digit, _ := strconv.Atoi(string(btn[2]))
		btnRes = n / digit
	} else if strings.HasPrefix(btn, "[*") {
		digit, _ := strconv.Atoi(string(btn[2]))
		sum := n * digit
		if len(strconv.Itoa(sum)) > 4 {
			btnRes = n
		}
		btnRes = n * digit
	} else if strings.Contains(btn, "->") {
		replaced := strings.ReplaceAll(
			strconv.Itoa(n),
			string(btn[1]),
			string(btn[4]),
		)
		result, _ := strconv.Atoi(replaced)
		btnRes = result
	} else if btn == "[oct]" {
		result, _ := strconv.Atoi(
			strconv.FormatInt(int64(n), 8),
		)
		btnRes = result
	} else if btn == "[bksp]" {
		nStr := strconv.Itoa(n)
		if len(nStr) == 1 {
			btnRes = 0
		}
		result, _ := strconv.Atoi(nStr[:len(nStr)-1])
		btnRes = result
	} else {
		nStr := strconv.Itoa(n)

		if n == 0 {
			nStr = string(btn[1])
		} else {
			nStr += string(btn[1])
		}
		result, _ := strconv.Atoi(nStr)
		btnRes = result
	}
	if btnRes > 9999 {
		return n
	}
	return btnRes
}

func partA(input []string) int {
	res := 0
	seen := make(map[int]struct{})

	for _, x := range input {
		n1 := useButton(0, x)
		seen[n1] = struct{}{}
		for _, k := range input {
			n2 := useButton(n1, k)
			seen[n2] = struct{}{}
			for _, j := range input {
				n3 := useButton(n2, j)
				seen[n3] = struct{}{}
			}
		}
	}
	slog.Info("final log", "seen", seen, "input", len(input))
	for n, _ := range seen {
		res += n
	}
	return res

}

func partB(input []string) int {
	seen := make(map[int]struct{})
	q := []int{0}
	seen[0] = struct{}{}
	res := 0

	for len(q) > 0 {
		n := q[0]
		q = q[1:]
		for _, btn := range input {
			n1 := useButton(n, btn)
			if _, ok := seen[n1]; !ok {
				seen[n1] = struct{}{}
				q = append(q, n1)
			}
		}
	}

	for n, _ := range seen {
		res += n
	}
	return res

}

func main() {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	input := strings.Split(strings.TrimSpace(string(f)), " ")

	fmt.Println(partA(input))
	fmt.Println(partB(input))
}
