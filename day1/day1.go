package main

import (
	"container/heap"
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Entry struct {
	Id    string
	Count int
}
type IntMaxHeap []Entry

func (mh IntMaxHeap) Len() int {
	return len(mh)
}

func (mh IntMaxHeap) Less(n, k int) bool {
	return mh[n].Count > mh[k].Count // swap for part b, since its min heap
}

func (mh IntMaxHeap) Swap(n, k int) {
	mh[n], mh[k] = mh[k], mh[n]
}

func (mh *IntMaxHeap) Push(x any) {
	*mh = append(*mh, x.(Entry))
}

func (mh *IntMaxHeap) Pop() any {
	old := *mh
	n := len(old)
	item := old[n-1]
	*mh = old[0 : n-1]
	return item
}

func main() {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	text := strings.TrimSpace(string(f))
	lines := strings.Split(text, "\n")

	counts := make(map[string]int)

	for _, line := range lines {

		if line == "" {
			continue
		}

		if _, ok := counts[line]; ok {
			counts[line]++
			continue
		}

		counts[line] = 1
	}
	h := make(IntMaxHeap, 0, len(counts))

	for k, v := range counts {
		h = append(h, Entry{Id: k, Count: v})
	}
	heap.Init(&h)

	slog.Info("num of items in heap", "len", h.Len())

	sum := 1

	for i := range 3 {
		item := heap.Pop(&h)
		slog.Info("item ", "number", i, "item", item)
		id := item.(Entry).Id
		cid, _ := strconv.Atoi(id)
		sum *= cid
	}
	fmt.Println(sum)

}
