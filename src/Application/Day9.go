package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
)

type Day9 struct {
	circuit Domain.Day9Circuit
}

func (d *Day9) Part1(input *bufio.Scanner) error {
	d.parseInput(input)

	d.circuit.GetPendings()

	price := d.circuit.Resolve()

	d.circuit.Draw()

	fmt.Printf("PART1: %d\n", price)
	return nil
}

func (d *Day9) Part2(input *bufio.Scanner) error {
	d.parseInput(input)

	fmt.Printf("PART2: %d\n", 0)
	return nil
}

func (d *Day9) parseInput(input *bufio.Scanner) {
	d.circuit = Domain.Day9Circuit{
		Circuit:      [][]Domain.D9Tile{},
		PendingVisit: []Domain.D9Coord{},
	}
	//input.Split(bufio.ScanRunes)

	for input.Scan() {
		line := input.Text()
		if len(line) == 0 {
			continue
		}

		row := []Domain.D9Tile{}

		for _, r := range line {
			tile, found := Domain.D9ParseTile(r)
			if !found {
				fmt.Printf("NOPE for %c\n", r)
				panic("ARGH")
			}
			row = append(row, tile)
		}

		d.circuit.Circuit = append(d.circuit.Circuit, row)
	}
}
