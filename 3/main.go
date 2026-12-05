package main

import (
	"os"
	"strings"

	pp "github.com/rsa17826/gopp"
)

func main() {
	p := pp.New()
	input, err := os.ReadFile("./input")
	if err != nil {
		panic(err)
	}
	text := string(input)
	p.Log(text)

	split := strings.Split(text, "\n")
	xsize := len(split[0])
	ysize := len(split) - 1
	p.Log(xsize, ysize)
	textMap := [][]int{}
	ii := 0
	for i, c := range input {
		if c == 10 {
			ii += 1
		}
		p.Log(c)
		if c == 35 {
			textMap[ii][i] = 1
		} else {
			textMap[ii][i] = 0
		}
	}
	p.Log("totalDist", textMap)
}
