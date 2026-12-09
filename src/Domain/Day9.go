package Domain

import (
	"fmt"
	"slices"
)

type D9Tile rune

const (
	DAMAGED     D9Tile = '.'
	WALL        D9Tile = '#'
	HORIZONTAL  D9Tile = '-'
	VERTICAL    D9Tile = '|'
	TOPLEFT     D9Tile = 'J'
	TOPRIGHT    D9Tile = 'L'
	BOTTOMLEFT  D9Tile = '7'
	BOTTOMRIGHT D9Tile = 'F'
)

type D9Coord struct {
	X, Y int
}

type Day9Circuit struct {
	Circuit      [][]D9Tile
	PendingVisit []D9Coord
}

func (dc *Day9Circuit) Draw() {
	buffer := ""
	for _, row := range dc.Circuit {
		for _, tile := range row {
			buffer = fmt.Sprintf("%s%c", buffer, tile)
		}
		buffer = fmt.Sprintf("%s\n", buffer)
	}

	fmt.Println(buffer)
}

func (dc *Day9Circuit) Resolve() int {
	lastResolve := -1
	for len(dc.PendingVisit) > 0 && lastResolve != 0 {
		fmt.Printf("Pending:%d, resolved:%d\n", len(dc.PendingVisit), lastResolve)
		lastResolve = dc.calcPendings()
	}
	fmt.Printf("Pending:%d, resolved:%d\n", len(dc.PendingVisit), lastResolve)

	return dc.calcPrice()
}

func (dc *Day9Circuit) GetPendings() {
	pendings := []D9Coord{}
	for y, row := range dc.Circuit {
		for x, tile := range row {
			if (x == 0 && y == 0) || (x == 0 && y == len(dc.Circuit)-1) || (x == len(row)-1 && y == 0) || (x == len(row)-1 && y == len(dc.Circuit)-1) {
				pendings = append(pendings, D9Coord{X: x, Y: y})
			}

			if tile != DAMAGED {
				nearDamaged := dc.getNearDamaged(D9Coord{X: x, Y: y})
				if len(nearDamaged) > 0 {
					pendings = append(pendings, nearDamaged...)
				}
			}
		}
	}

	dc.PendingVisit = unique(pendings)
}

func unique[T comparable](items []T) []T {
	seen := make(map[T]struct{}, len(items))
	result := make([]T, 0, len(items))

	for _, item := range items {
		if _, exists := seen[item]; !exists {
			seen[item] = struct{}{}
			result = append(result, item)
		}
	}
	return result
}

func (dc *Day9Circuit) getNearDamaged(coord D9Coord) []D9Coord {
	coords := []D9Coord{}
	for x := coord.X - 1; x <= coord.X+1; x++ {
		for y := coord.Y - 1; y <= coord.Y+1; y++ {
			if x < 0 || y < 0 || y >= len(dc.Circuit) || x >= len(dc.Circuit[0]) {
				continue
			}

			if dc.Circuit[y][x] != DAMAGED {
				continue
			}

			coords = append(coords, D9Coord{X: x, Y: y})
		}
	}

	return coords
}

func (dc *Day9Circuit) calcPendings() int {
	resolved := 0
	keep := 0
	toRevisit := []D9Coord{}
	for _, coord := range dc.PendingVisit {
		if dc.calcPending(coord) {
			resolved++
			toRevisit = append(toRevisit, dc.getNearDamaged(coord)...)
		} else {
			// Keep unresolved items
			dc.PendingVisit[keep] = coord
			keep++
		}
	}
	clear(dc.PendingVisit[keep:])
	dc.PendingVisit = dc.PendingVisit[:keep]
	dc.PendingVisit = unique(append(dc.PendingVisit, toRevisit...))
	
	return resolved
}

func (dc *Day9Circuit) calcPending(coord D9Coord) bool {
	if dc.Circuit[coord.Y][coord.X] != DAMAGED {
		return true
	}

	switch coord {
	case D9Coord{X: 0, Y: 0}:
		dc.Circuit[coord.Y][coord.X] = BOTTOMRIGHT
		return true
	case D9Coord{X: 0, Y: len(dc.Circuit) - 1}:
		dc.Circuit[coord.Y][coord.X] = TOPRIGHT
		return true
	case D9Coord{X: len(dc.Circuit[0]) - 1, Y: 0}:
		dc.Circuit[coord.Y][coord.X] = BOTTOMLEFT
		return true
	case D9Coord{X: len(dc.Circuit[0]) - 1, Y: len(dc.Circuit) - 1}:
		dc.Circuit[coord.Y][coord.X] = TOPLEFT
		return true
	}

	walls := dc.getWalls(coord)
	if slices.Contains(walls, TOP) && slices.Contains(walls, BOTTOM) {
		dc.Circuit[coord.Y][coord.X] = HORIZONTAL
		return true
	} else if slices.Contains(walls, LEFT) && slices.Contains(walls, RIGHT) {
		dc.Circuit[coord.Y][coord.X] = VERTICAL
		return true
	} else if slices.Contains(walls, LEFT) && slices.Contains(walls, TOP) {
		dc.Circuit[coord.Y][coord.X] = BOTTOMRIGHT
		return true
	} else if slices.Contains(walls, LEFT) && slices.Contains(walls, BOTTOM) {
		dc.Circuit[coord.Y][coord.X] = TOPRIGHT
		return true
	} else if slices.Contains(walls, RIGHT) && slices.Contains(walls, TOP) {
		dc.Circuit[coord.Y][coord.X] = BOTTOMLEFT
		return true
	} else if slices.Contains(walls, RIGHT) && slices.Contains(walls, BOTTOM) {
		dc.Circuit[coord.Y][coord.X] = TOPLEFT
		return true
	}

	connectors := dc.getConnectors(coord)
	if slices.Contains(connectors, TOP) && slices.Contains(connectors, BOTTOM) {
		dc.Circuit[coord.Y][coord.X] = VERTICAL
		return true
	} else if slices.Contains(connectors, LEFT) && slices.Contains(connectors, RIGHT) {
		dc.Circuit[coord.Y][coord.X] = HORIZONTAL
		return true
	} else if slices.Contains(connectors, LEFT) && slices.Contains(connectors, BOTTOM) {
		dc.Circuit[coord.Y][coord.X] = BOTTOMLEFT
		return true
	} else if slices.Contains(connectors, LEFT) && slices.Contains(connectors, TOP) {
		dc.Circuit[coord.Y][coord.X] = TOPLEFT
		return true
	} else if slices.Contains(connectors, RIGHT) && slices.Contains(connectors, BOTTOM) {
		dc.Circuit[coord.Y][coord.X] = BOTTOMRIGHT
		return true
	} else if slices.Contains(connectors, RIGHT) && slices.Contains(connectors, TOP) {
		dc.Circuit[coord.Y][coord.X] = TOPRIGHT
		return true
	}

	return false
}

type D9Wall rune

const (
	TOP    D9Wall = 'T'
	BOTTOM D9Wall = 'B'
	LEFT   D9Wall = 'L'
	RIGHT  D9Wall = 'R'
)

func (dc *Day9Circuit) getWalls(coord D9Coord) []D9Wall {
	walls := []D9Wall{}
	if coord.X == 0 || slices.Contains([]D9Tile{WALL, VERTICAL, BOTTOMLEFT, TOPLEFT}, dc.Circuit[coord.Y][coord.X-1]) {
		walls = append(walls, LEFT)
	}

	if coord.Y == 0 || slices.Contains([]D9Tile{WALL, HORIZONTAL, TOPLEFT, TOPRIGHT}, dc.Circuit[coord.Y-1][coord.X]) {
		walls = append(walls, TOP)
	}
	if coord.X == len(dc.Circuit[0])-1 || slices.Contains([]D9Tile{WALL, VERTICAL, BOTTOMRIGHT, TOPRIGHT}, dc.Circuit[coord.Y][coord.X+1]) {
		walls = append(walls, RIGHT)
	}
	if coord.Y == len(dc.Circuit)-1 || slices.Contains([]D9Tile{WALL, HORIZONTAL, BOTTOMLEFT, BOTTOMRIGHT}, dc.Circuit[coord.Y+1][coord.X]) {
		walls = append(walls, BOTTOM)
	}

	return walls
}

func (dc *Day9Circuit) getConnectors(coord D9Coord) []D9Wall {
	connectors := []D9Wall{}
	if coord.X != 0 && slices.Contains([]D9Tile{HORIZONTAL, BOTTOMRIGHT, TOPRIGHT}, dc.Circuit[coord.Y][coord.X-1]) {
		connectors = append(connectors, LEFT)
	}

	if coord.Y != 0 && slices.Contains([]D9Tile{VERTICAL, BOTTOMRIGHT, BOTTOMLEFT}, dc.Circuit[coord.Y-1][coord.X]) {
		connectors = append(connectors, TOP)
	}
	if coord.X != len(dc.Circuit[0])-1 && slices.Contains([]D9Tile{HORIZONTAL, BOTTOMLEFT, TOPLEFT}, dc.Circuit[coord.Y][coord.X+1]) {
		connectors = append(connectors, RIGHT)
	}
	if coord.Y != len(dc.Circuit)-1 && slices.Contains([]D9Tile{VERTICAL, TOPLEFT, TOPRIGHT}, dc.Circuit[coord.Y+1][coord.X]) {
		connectors = append(connectors, BOTTOM)
	}

	return connectors
}

func (dc *Day9Circuit) calcPrice() int {
	prices := map[D9Tile]int{
		VERTICAL:    2,
		HORIZONTAL:  3,
		BOTTOMRIGHT: 5,
		BOTTOMLEFT:  7,
		TOPRIGHT:    11,
		TOPLEFT:     13,
	}

	total_price := 0
	for y, row := range dc.Circuit {
		for x, tile := range row {
			if price, ok := prices[tile]; ok {
				total_price += price * (1 + y + x*1000)
			}
		}
	}

	return total_price
}

func D9ParseTile(r rune) (D9Tile, bool) {
	switch tile := D9Tile(r); tile {
	case WALL, DAMAGED, HORIZONTAL, VERTICAL, TOPLEFT, TOPRIGHT, BOTTOMLEFT, BOTTOMRIGHT:
		return tile, true
	default:
		return 0, false
	}
}
