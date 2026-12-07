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
		for x := range size - 1 {
			if text[x+y*size] != 35 {
				continue
			}
			for ii := range size - 1 - max(y, x) {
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
				// if text[(i+y*size)+ii] == 35 {
				// 	if text[(i+y*size)+(ii*size)] == 35 {
				// 		if text[(i+y*size)+(ii*size)+ii] == 35 {
				// 			wins += 1
				// 			p.Warn("suyc")
				// 			p.Log(i, ii)
				// 		}
				// 	}
				// }
			}
			for tempsize := range size - y {
				for iix := range tempsize - 1 {
					iix++
					iiy := tempsize - iix
					if y+iiy > size || x+iix > size || iix <= 0 || iiy <= 0 {
						continue
					}
					uniquePos := []int{x + y*size, (x + (y+iiy)*size) + iix, (x + (y+iiy+iix)*size) + iix - iiy, (x + (y+iiy+iix-iiy)*size) + iix - iiy - iix}
					// if
					// dr
					if text[(x+(y+iiy)*size)+iix] == 35 {
						// dr dl
						lastPos := ((x + (y+iiy+iix)*size) + iix) / size
						newPos := ((x + (y+iiy+iix)*size) + iix - iiy) / size
						if newPos < lastPos {
							p.Error("wrapped")
							continue
						}
						if text[(x+(y+iiy+iix)*size)+iix-iiy] == 35 {
							// dr dl ul
							lastPos := ((x + (y+iiy+iix-iiy)*size) + iix) / size
							newPos := ((x + (y+iiy+iix-iiy)*size) + iix - iiy - iix) / size
							if newPos < lastPos {
								p.Error("wrapped 2")
								continue
							}
							if text[(x+(y+iiy+iix-iiy)*size)+iix-iiy-iix] == 35 {
								wins += 1
								p.Log(uniquePos)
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

type Pos struct {
	x int
	y int
}
type Map struct {
	pos  Pos
	text string
	size int
}

func (m Map) istree() bool {
	return m.text[m.pos.x+m.pos.y*m.size] == 35
}
func (m Map) move(x, y int) bool {
	return m.text[m.pos.x+m.pos.y*m.size] == 35
}
