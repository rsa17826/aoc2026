package main

import (
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"

	pp "github.com/rsa17826/gopp"
)

var p = pp.New()

type Microwave struct {
	val int
}

func (m *Microwave) eval(str string) bool {
	lastVal := m.val
	t := func() bool {

		switch str[0] {
		case 'o':
			newint, _ := strconv.Atoi(strconv.FormatInt(int64(m.val), 8))
			m.val = newint
		case 'b':
			m.val /= 10
		case '*':
			newint, _ := strconv.Atoi(string(str[1]))
			m.val *= newint
		case '/':
			newint, _ := strconv.Atoi(string(str[1]))
			m.val /= newint
		default:
			if len(str) > 1 {
				switch str[1] {
				case '-':
					{
						s := fmt.Sprintf("%d", m.val)
						if !strings.Contains(s, string(str[0])) {
							return false
						}
						t := strings.ReplaceAll(s, string(str[0]), string(str[3]))
						m.val, _ = strconv.Atoi(t)
					}
				default:
					p.Error("not implemented!", str)
				}
			} else {
				if m.val == 0 {
					m.val, _ = strconv.Atoi(str)
				} else {
					newint, _ := strconv.Atoi(str)
					m.val = m.val*10 + newint
				}
			}
			return m.val != 0 && m.val <= 9999 && m.val != lastVal
		}
		return m.val != 0 && m.val <= 9999 && m.val != lastVal
	}
	tt := t()
	if !tt {
		m.val = lastVal
	}
	return tt
}

func (m *Microwave) reset() {
	m.val = 0
}

func main() {
	// "[0-5]{1-6}",
	// all := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}
	total := 0
	p.Log(strconv.Atoi(strconv.FormatInt(int64(9), 8)))
	nums := make([]int, 0)
	var i int
	var test func(Microwave)
	test = func(M Microwave) {
		// all := []string{"*7", "9"}
		// all := []string{"oct", "bksp", "0->2", "*7", "9", "/2", "8", "1->9", "*5"}
		all := []string{"9", "*9", "/2", "1->9", "oct", "bksp"}

		foundAMatch := true
		for {
			if !foundAMatch {
				break
			}
			// all = []string{"oct", "bksp", "0->2", "*7", "9", "/2", "8", "1->9", "*5"}
			all = []string{"9", "*9", "/2", "1->9", "oct", "bksp"}

			foundAMatch = false
			for i = 0; i < len(all); i++ {
				inst := all[i]
				lastM := M.val
				if !M.eval(inst) || slices.Contains(nums, M.val) {
					all = slices.Delete(all, i, i+1)
					i--
					M.val = lastM
					continue
				}
				foundAMatch = true
				// p.Log(inst, M.val)
				// time.Sleep(10 * time.Millisecond)
				nums = append(nums, M.val)
				total += M.val
				p.Log(total)
				test(Microwave{val: M.val})
			}
		}
	}
	test(Microwave{})
	p.Success(total, 35332647, total-35332647)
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
// 	files, err := os.ReadDir("./inputs/"+ dir.Name())
// 	if err != nil {
// 		panic(err)
// 	}
// 	targetCount, err := strconv.Atoi(dir.Name())
// 	if err != nil {
// 		panic(err)
// 	}
// 	for _, file := range files {
// 		fp := "./inputs/"+ dir.Name() + "/"+ file.Name()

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

func uniq[T comparable](x []T) []T {
	newlist := make([]T, 0)
	for _, thing := range x {
		if !slices.Contains(newlist, thing) {
			newlist = append(newlist, thing)
		}
	}
	return newlist
}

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
				if i+1 < count {
					if !visit(i + 1) {
						return false
					}
				}
				if !yield(arr) {
					return false
				}
			}
			return true
		}

		visit(0)
	}
}
