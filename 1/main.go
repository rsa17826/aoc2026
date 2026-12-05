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
	count := make(map[byte]int)
	// p.Log(b)
	for k := range b {
		if k > n {
			break
		}
		// p.Log(count[b[k]], b[k], k)
		count[b[k]] += 1
	}
	max := make([]int, 3)
	for _i := range count {
		i := int(_i)
		for ii := range 3 {
			if i > max[ii] {
				max[ii] = count[_i]
				break
			}
		}
	}

	p.Log(count, max, max[0]*max[1]*max[2])
}
