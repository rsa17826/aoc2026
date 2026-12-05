package main

import (
	"os"

	pp "github.com/rsa17826/gopp"
)

func main() {
	p := pp.New()
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}
	text := string(input)
	// text = "roygbv\n"
	textMap := map[int]rune{0: 114, 1: 111, 2: 121, 3: 103, 4: 98, 5: 118}
	totalDist := 0
	for i, c := range text {
		if c == 10 {
			break
		}
		for {
			totalDist += 1
			if textMap[totalDist%6] == c {
				break
			}
		}
		p.Log(i, c, totalDist, string(c))
	}
	p.Log(totalDist)
}
