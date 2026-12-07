package main

import (
	"strings"

	pp "github.com/rsa17826/gopp"
)

var p = pp.New()

func main() {
	target := "??bg?v??"
	u := uniq(target)
	teststr := make([]rune, 0)
	for i := range len(target) {
		teststr = append(teststr, rune(0))
		ii := 0
		for ii < i*len(u) {
			charpos := ii / len(u)
			char := u[(ii/(charpos+1))%len(u)]
			teststr[charpos] = char
			ii += 1
			p.Log(string(teststr))
		}
		p.Warn(string(teststr))
		// p.Log(matches(string(teststr), target))
	}

	// dirs, err := os.ReadDir("./inputs/")
	// if err != nil {
	// 	panic(err)
	// }
	// for _, dir := range dirs {
	// 	files, err := os.ReadDir("./inputs/" + dir.Name())
	// 	if err != nil {
	// 		panic(err)
	// 	}
	// 	targetCount, err := strconv.Atoi(dir.Name())
	// 	if err != nil {
	// 		panic(err)
	// 	}
	// 	for _, file := range files {
	// 		fp := "./inputs/" + dir.Name() + "/" + file.Name()

	// 		if sq := squareCount(fp); sq != targetCount {
	// 			p.Error(fp, "got", sq, "wanted", targetCount)
	// 			panic(nil)
	// 		}
	// 	}
	// }
	// p.Success(squareCount("../input"))
}
func matches(x, y string) bool {
	for {
		if len(x) >= len(y) {
			break
		}
		x += x
	}
	newstr := make([]byte, 0)
	for i, c := range y {
		p.Log(c, i)
		if c == 63 {
			newstr = append(newstr, x[i])
		} else {
			newstr = append(newstr, y[i])
		}
	}
	return x[0:len(y)] == string(newstr)
}
func uniq(x string) []rune {
	newstr := make([]rune, 0)
	for _, c := range x {
		if !strings.Contains(string(newstr), string(c)) {
			if c == 63 {
				continue
			}
			newstr = append(newstr, c)
		}
	}
	return newstr
}
