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
	max := make([]int, 3)
	maxOwner := make([]int, 3)
	for k := range b {
		if k > n {
			break
		}
		// p.Log(count[b[k]], b[k], k)
		count[b[k]] += 1
		for ii := range 3 {
			if count[b[k]] > max[ii] {
				p.Log(b[k], max[ii])
				max[ii] = count[b[k]]
				maxOwner[ii] = int(b[k])
				break
			}
		}
	}

	p.Log(count, maxOwner, max, maxOwner[0]*maxOwner[1]*maxOwner[2])
}
