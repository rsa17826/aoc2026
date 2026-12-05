package main

import (
	"os"
	"sort"

	pp "github.com/rsa17826/gopp"
)

type ByRainbow []byte

func (a ByRainbow) Len() int      { return len(a) }
func (a ByRainbow) Swap(i, j int) { a[i], a[j] = a[j], a[i] }

var textOrder = map[byte]int{114: 0, 111: 5, 121: 4, 103: 3, 98: 2, 118: 1}

func (a ByRainbow) Less(i, j int) bool { return textOrder[a[i]] < textOrder[a[j]] }
func main() {
	p := pp.New()
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}
	sort.Sort(ByRainbow(input))
	text := string(input)
	p.Log(text)

	textMap := map[int]rune{0: 114, 1: 111, 2: 121, 3: 103, 4: 98, 5: 118}
	totalDist := 0
	for i, c := range text {
		if c == 10 {
			continue
		}
		lastDist := totalDist
		for {
			totalDist += 1
			if textMap[totalDist%6] == c {
				break
			}
		}
		if totalDist-lastDist != 6 {
			p.Log(i, c, totalDist, string(c), totalDist-lastDist)
		}
	}
	p.Log("totalDist", totalDist)
}
