package main

import (
	"fmt"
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
	mm := Map{Pos{0, 0}, Pos{0, 0}, text, size}
	for y := range size - 1 {
		for x := range size - 1 {
			if err := mm.moveabs(x, y); err != nil {
				panic(err)
			}
			if !mm.istree() {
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
					mm.moveabs(x, y)
					mm.save()
					iix++
					iiy := tempsize - iix
					if y+iiy > size || x+iix > size || iix <= 0 || iiy <= 0 {
						continue
					}
					if mm.move(iix, iiy) != nil {
						mm.restore()
						continue
					}
					// dr
					if mm.istree() {
						// dr dl
						if mm.move(-iiy, iix) != nil {
							mm.restore()
							continue
						}
						if mm.istree() {
							// dr dl ul
							if mm.move(-iix, -iiy) != nil {
								mm.restore()
								continue
							}
							if mm.istree() {
								wins += 1
								p.Warn("suyc")
							}
						}
					}
					mm.restore()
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
	pos      Pos
	savedPos Pos
	text     string
	size     int
}

func (m *Map) istree() bool {
	return m.text[m.pos.x+m.pos.y*m.size] == 35
}
func (m *Map) move(x, y int) error {
	if m.pos.x+x < 0 || m.pos.x+x > m.size {
		return fmt.Errorf("x oob")
	}
	if m.pos.y+y < 0 || m.pos.y+y > m.size {
		return fmt.Errorf("y oob")
	}
	m.pos.x += x
	m.pos.y += y
	return nil
}
func (m *Map) moveabs(x, y int) error {
	if x < 0 || x > m.size {
		return fmt.Errorf("x oob")
	}
	if y < 0 || y > m.size {
		return fmt.Errorf("y oob")
	}
	m.pos.x = x
	m.pos.y = y
	return nil
}
func (m *Map) save() {
	m.savedPos = Pos{m.pos.x, m.pos.y}
}
func (m *Map) restore() {
	m.pos = Pos{m.savedPos.x, m.savedPos.y}
}
