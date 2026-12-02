package Domain

var Day2Map map[string]int = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

var Day2RMap map[int]string = map[int]string{
	0: "r",
	1: "o",
	2: "y",
	3: "g",
	4: "b",
	5: "v",
}

var Day2Size int = 6

type Day2Pos struct {
	Benchs int
	RelPos int
}

func (dp *Day2Pos) Jump(pos int) {
	if pos <= dp.RelPos {
		dp.Benchs++
	}
	dp.RelPos = pos
}

func (dp *Day2Pos) PathLen() int {
	return dp.Benchs*Day2Size + dp.RelPos
}
