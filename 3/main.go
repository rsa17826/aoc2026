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
	size := len(split[0])
	text = strings.ReplaceAll(text, "\n", "")
	p.Log(size, text)
	// bt := []byte(text)
	// p.Log(len(bt))
	// bt[25] = byte(153)
	// text = string(bt)
	// p.Log(text)
	for i := range size - 1 {
		for ii := range size - i - 1 {
			ii++
			p.Log(
				"\n\n\n", string(text[i]),
				string(text[i+ii]), "\n",
				string(text[i+(ii*size)]),
				string(text[i+(ii*size)+ii]))
			if text[i] != 35 {
				continue
			}
			if text[i+ii] != 35 {
				continue
			}
			if text[i+(ii*size)] != 35 {
				continue
			}
			if text[i+(ii*size)+ii] != 35 {
				continue
			}
			p.Warn("suyc")
			p.Log(i, ii)
		}
		p.Log("LOOPING")
	}
	// p.Log("OUT", textMap)
}
