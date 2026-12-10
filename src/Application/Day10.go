package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
)

type Day10 struct {
	mazes []Domain.Day10Maze
}

func (d *Day10) Part1(input *bufio.Scanner) error {
	d.parseInput(input)

	fmt.Printf("N mazes: %d\n", len(d.mazes))

	for _, maze := range d.mazes {
		for !maze.Loop() {
		}
	}

	rate := 1
	for _, maze := range d.mazes {
		rate *= maze.Rate()
	}
	fmt.Printf("PART1: %d\n", rate)
	return nil
}

func (d *Day10) Part2(input *bufio.Scanner) error {
	d.parseInput(input)

	fmt.Printf("PART2: %d\n", 0)
	return nil
}

func (d *Day10) parseInput(input *bufio.Scanner) {
	d.mazes = []Domain.Day10Maze{}
	//input.Split(bufio.ScanRunes)

	currentMaze := Domain.Day10Maze{
		Map:      [][]Domain.D10Tile{},
		Robots:   []*Domain.D10Robot{},
		Shelters: []Domain.D10Coord{},
	}

	for input.Scan() {
		line := input.Text()
		if len(line) == 0 {
			d.mazes = append(d.mazes, currentMaze)
			currentMaze = Domain.Day10Maze{
				Map:      [][]Domain.D10Tile{},
				Robots:   []*Domain.D10Robot{},
				Shelters: []Domain.D10Coord{},
			}
			continue
		}

		row := []Domain.D10Tile{}

		for _, r := range line {
			tile, found := Domain.D10ParseTile(r)
			if !found {
				fmt.Printf("NOPE for %c\n", r)
				panic("ARGH")
			}

			if tile == Domain.ROBOT {
				currentMaze.Robots = append(currentMaze.Robots, &Domain.D10Robot{
					Initial: Domain.D10Coord{
						Y: len(currentMaze.Map),
						X: len(row),
					},
					NextVisit: []Domain.D10Coord{
						{
							Y: len(currentMaze.Map),
							X: len(row),
						},
					},
					BestPath: map[Domain.D10Coord]Domain.D10Coord{},
				})
			} else if tile == Domain.SHELTER {
				currentMaze.Shelters = append(currentMaze.Shelters, Domain.D10Coord{
					Y: len(currentMaze.Map),
					X: len(row),
				})

			}

			row = append(row, tile)

		}

		currentMaze.Map = append(currentMaze.Map, row)
	}

	d.mazes = append(d.mazes, currentMaze)

}
