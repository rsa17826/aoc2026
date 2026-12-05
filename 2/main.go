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
	text = "roygbv\n"
	textMap = map[rune]int{114: 6, 111: 5, 121: 4, 103: 3, 98: 2, 118: 1}
	for i, c := range text {
		p.Log(i, c)
		if c == 10 {
			break
		}
	}
	p.Log(text)
}
