package main

import (
	"os"

	pp "github.com/rsa17826/gopp"
)

func main() {
	p := pp.New()
	f, err := os.Open("./input")
	if err != nil {
		panic(err)
	}
	b := make([]byte, 100000)
	n, err := f.Read(b)
	p.Log(n)
	if err != nil {
		panic(err)
	}
}
