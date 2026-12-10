package Domain

type D10Tile rune

const (
	CRYSTAL D10Tile = '#'
	PATH    D10Tile = '.'
	ROBOT   D10Tile = '@'
	SHELTER D10Tile = 'S'
)

type D10Coord struct {
	X, Y int
}

type D10Robot struct {
	Initial   D10Coord
	Final     *D10Coord
	BestPath  map[D10Coord]D10Coord
	NextVisit []D10Coord
}

type Day10Maze struct {
	Map      [][]D10Tile
	Robots   []*D10Robot
	Shelters []D10Coord
}

func (d *Day10Maze) Loop() bool {
	all_finished := true
	for _, robot := range d.Robots {
		if !d.loopRobot(robot) {
			all_finished = false
		}
	}

	return all_finished
}

func (d *Day10Maze) Rate() int {
	result := 0

	for _, robot := range d.Robots {
		for tile := *robot.Final; tile != robot.Initial; tile = robot.BestPath[tile] {
			result++
		}
	}

	return result
}

func (d *Day10Maze) loopRobot(robot *D10Robot) bool {
	nextVisit := []D10Coord{}
	for _, current := range robot.NextVisit {
		neighs := d.getNext(current, *robot)
		for _, neigh := range neighs {
			if d.Map[neigh.Y][neigh.X] == CRYSTAL {
				continue
			}

			if _, visited := robot.BestPath[neigh]; visited {
				continue
			}

			robot.BestPath[neigh] = current

			if d.Map[neigh.Y][neigh.X] == SHELTER {
				robot.Final = &neigh
				nextVisit = []D10Coord{}
				return true
			}

			nextVisit = append(nextVisit, neigh)
		}
	}

	robot.NextVisit = nextVisit

	return robot.Final != nil
}

func (d *Day10Maze) getNext(coord D10Coord, robot D10Robot) []D10Coord {
	coords := []D10Coord{
		{X: coord.X - 1, Y: coord.Y},
		{X: coord.X + 1, Y: coord.Y},
		{X: coord.X, Y: coord.Y - 1},
		{X: coord.X, Y: coord.Y + 1},
	}

	return coords
}
func D10ParseTile(r rune) (D10Tile, bool) {
	switch tile := D10Tile(r); tile {
	case CRYSTAL, PATH, ROBOT, SHELTER:
		return tile, true
	default:
		return 0, false
	}
}
