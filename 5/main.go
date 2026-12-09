package main

import (
	"iter"

	pp "github.com/rsa17826/gopp"
)

var p = pp.New()

func main() {
	// "[0-5]{1-6}",
	// all := []string{[oct] [bksp] [0->2] [*7] [9] [/2] [8] [1->9] [*5]}
	// price := 0
	for k := range choose([]int{1, 2, 3, 4}, 2) {
		p.Log(k)
	}
	p.Warn("asd")
	for k := range chooseUpto([]int{1, 2, 3, 4}, 2) {
		p.Log(k)
	}
	// text, _ := os.ReadFile("./input")
	// for target := range strings.SplitSeq(string(text), "\n") {
	// 	if len(target) == 0 {
	// 		continue
	// 	}
	// 	bestStr := ""
	// 	u := uniq(target)
	// 	for _, str := range all {
	// 		for i, c := range u {
	// 			str = strings.ReplaceAll(str, fmt.Sprintf("%d", i), string(c))
	// 		}
	// 		// teststr = append(teststr, rune(0))
	// 		// ii := 0
	// 		// for ii < i*len(u) {
	// 		// 	charpos := ii / len(u)
	// 		// 	char := u[(ii/(charpos+1))%len(u)]
	// 		// 	teststr[charpos] = char
	// 		// 	ii += 1
	// 		// 	p.Log(string(teststr))
	// 		// }
	// 		// p.Warn(string(teststr))
	// 		if matches(str, target) {
	// 			price += len(str)
	// 			bestStr = str
	// 			break
	// 		}
	// 	}
	// 	p.Success(price, bestStr, len(bestStr), target)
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

//			if sq := squareCount(fp); sq != targetCount {
//				p.Error(fp, "got", sq, "wanted", targetCount)
//				panic(nil)
//			}
//		}
//	}
//
// p.Success(squareCount("../input"))
//
//	func matches(x, y string) bool {
//		for {
//			if len(x) >= len(y) {
//				break
//			}
//			x += x
//		}
//		newstr := make([]byte, 0)
//		for i, c := range y {
//			if c == 63 {
//				newstr = append(newstr, x[i])
//			} else {
//				newstr = append(newstr, y[i])
//			}
//		}
//		return x[0:len(y)] == string(newstr)
//	}
func chooseUpto[T any](x []T, count int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		for i := range count {
			for arr := range choose(x, i+1) {
				yield(arr)
			}
		}
	}
}

func choose[T any](x []T, count int) iter.Seq[[]T] {
	return func(yield func([]T) bool) {
		arr := make([]T, count)

		var visit func(int) bool
		visit = func(i int) bool {

			for _, v := range x {
				arr[i] = v
				if !yield(arr) {
					return false
				}
				if i+1 < count {
					if !visit(i + 1) {
						return false
					}
				}
			}
			return true
		}

		visit(0)
	}
}
