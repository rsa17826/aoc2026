package main

import (
	"os"
	"strings"

	pp "github.com/rsa17826/gopp"
)

func main() {
	p := pp.New()
	input, err := os.ReadFile("../input")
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
	wins := 0
	for y := range size - 1 {
		for i := range size - 1 {
			if text[i+y*size] != 35 {
				continue
			}
			for ii := range size - 1 - max(y, i) {
				ii += 1
				iix := ii
				iiy := 0
				p.Log(ii, iix, iiy, "II")
				// p.Log(
				// 	"\n\n\n", string(text[i+y*size]),
				// 	string(text[(i+y*size)+ii]), "\n",
				// 	string(text[(i+y*size)+(ii*size)]),
				// 	string(text[(i+y*size)+(ii*size)+ii]))
				// base
				if text[(i+y*size)+ii] == 35 {
					if text[(i+y*size)+(ii*size)] == 35 {
						if text[(i+y*size)+(ii*size)+ii] == 35 {
							wins += 1
							p.Warn("suyc")
							p.Log(i, ii)
						}
					}
				}
			}
			for tempsize := range size - y {
				for iix := range tempsize - 1 {
					iix++
					iiy := tempsize - iix
					if y+iiy > size || i+iix > size || iix <= 0 || iiy <= 0 {
						continue
					}
					// dr
					if text[(i+(y+iiy)*size)+iix] == 35 {
						// dr dl
						if text[(i+(y+iiy+iix)*size)+iix-iiy] == 35 {
							// dr dl ul
							if text[(i+(y+iiy+iix-iiy)*size)+iix-iiy-iix] == 35 {
								wins += 1
								p.Warn("suyc")
							}
						}
					}
				}
			}
			p.Log("LOOPING")
		}
		p.Log("Y LOOPING")
	}
	p.Log("OUT", wins)
}
