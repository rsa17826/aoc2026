package main

import (
	"os"
	"strings"

	pp "github.com/rsa17826/gopp"
)

var p = pp.New()

func main() {
	// "[0-5]{1-6}",
	price := 0

	text, _ := os.ReadFile("./input")
	target := strings.ReplaceAll(string(text), "\n", "")
	// target := "rro??"
	bestStr := ""
	// u := uniq(target)
	u := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	start := 0
	for maxCheckSize := range len(target) - start {
		maxCheckSize += start
		teststr := make([]rune, maxCheckSize)
		for idxToChange := range maxCheckSize {
			teststr[idxToChange] = u[0]
		}
		p.Debug(maxCheckSize)
		var test func(int)
		test = func(idxToChange int) {
			for _, c := range u {
				teststr[idxToChange] = c
				m := matches(teststr, target)
				if m == 1 {
					price += len(teststr)
					bestStr = string(teststr)
					p.Success(price, bestStr, len(bestStr), target)
					os.Exit(0)
				}
				if idxToChange > 0 {
					test(idxToChange - 1)
				}
			}
		}
		for idxToChange := range maxCheckSize {
			idxToChange = maxCheckSize - idxToChange - 1
			test(idxToChange)
		}
		// teststr = append(teststr, rune(0))
		// ii := 0
		// for ii < i*len(u) {
		// 	charpos := ii / len(u)
		// 	char := u[(ii/(charpos+1))%len(u)]
		// 	teststr[charpos] = char
		// 	ii += 1
		// 	p.Log(string(teststr))
		// }
		// p.Warn(string(teststr))

	}

	os.Exit(1)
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
func matches(x []rune, y string) int {
	for i, c := range y {
		if c != 63 {
			if x[i%len(x)] != c {
				return 0
			}
		}
	}
	return 1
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
