package Domain

type Day3Coord struct {
	Y, X int
}

type Day3Trees map[Day3Coord]bool

type Day3Square struct {
	Start    Day3Coord
	End      Day3Coord
}
