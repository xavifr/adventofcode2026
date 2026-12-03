package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
)

type Day3 struct {
	forestSizeX int
	forestSizeY int

	trees Domain.Day3Trees
}

func (d *Day3) Part1(input *bufio.Scanner) error {
	d.parseInput(input)

	squares := []Domain.Day3Square{}

	for tree, _ := range d.trees {
		for nextX := tree.X + 1; nextX < d.forestSizeX; nextX++ {
			tree2 := Domain.Day3Coord{X: nextX, Y: tree.Y}
			if _, ok := d.trees[tree2]; ok {
				is_tree, square := d.checkSquareTree(tree, tree2)
				if is_tree {
					squares = append(squares, *square)
				}
			}
		}
	}

	fmt.Printf("PART1: %d\n", len(squares))
	return nil
}

func (d *Day3) Part2(input *bufio.Scanner) error {
	d.parseInput(input)

	squares := map[Domain.Day3Square]bool{}

	for tree, _ := range d.trees {
		for tree2, _ := range d.trees {
			if tree == tree2 || tree2.X <= tree.X || tree2.Y < tree.Y {
				continue
			}

			var is_tree bool
			var square *Domain.Day3Square

			if tree.X == tree2.X {
				is_tree, square = d.checkSquareTree(tree, tree2)
			} else {
				is_tree, square = d.checkRotatedTree(tree, tree2)
			}

			if is_tree {
				squares[*square] = true
			}

		}
	}

	fmt.Printf("PART2: %d\n", len(squares))

	return nil
}

func (d *Day3) checkSquareTree(tree, tree2 Domain.Day3Coord) (bool, *Domain.Day3Square) {
	vector := Domain.Day3Coord{X: tree2.X - tree.X, Y: tree2.Y - tree.Y}

	treeNear := Domain.Day3Coord{X: tree.X, Y: tree.Y + vector.X}
	treeFar := Domain.Day3Coord{X: tree.X + vector.X, Y: tree.Y + vector.X}
	_, ok1 := d.trees[treeNear]
	_, ok2 := d.trees[treeFar]
	if ok1 && ok2 {
		//treeHash := (tree.X * 1523341) + (tree.Y * 325433) + (treeFar.X * 1534535) + (treeFar.Y * 7653453)
		//fmt.Printf("Found flat tree at %v, %v with hash %d\n", tree, treeFar, treeHash)
		//squares[treeHash] = Domain.Day3Square{Start: tree, End: treeFar}
		return true, &Domain.Day3Square{Start: tree, End: treeFar}
	}

	return false, nil
}

func (d *Day3) checkRotatedTree(tree, tree2 Domain.Day3Coord) (bool, *Domain.Day3Square) {
	vector := Domain.Day3Coord{X: tree2.X - tree.X, Y: tree2.Y - tree.Y}
	treeNear := Domain.Day3Coord{Y: tree.Y + vector.X, X: tree.X - vector.Y}
	treeFar := Domain.Day3Coord{Y: tree2.Y + vector.X, X: tree2.X - vector.Y}
	_, ok1 := d.trees[treeNear]
	_, ok2 := d.trees[treeFar]

	if ok1 && ok2 {
		//treeHash := (tree.X * 151) + (tree.Y * 323) + (treeFar.X * 155) + (treeFar.Y * 765)
		//fmt.Printf("Found rotated tree at %v, %v, %v %v with hash %d\n", tree, tree2, treeNear, treeFar, treeHash)
		//squares[treeHash] = Domain.Day3Square{Start: tree, End: tree2}
		return true, &Domain.Day3Square{Start: tree, End: treeFar}
	}

	return false, nil

}

func (d *Day3) parseInput(input *bufio.Scanner) {
	//input.Split(bufio.ScanRunes)
	d.trees = make(Domain.Day3Trees)

	linect := 0
	for input.Scan() {
		line := input.Text()

		if len(line) == 0 {
			continue
		}

		for rowct, char := range line {
			if char == '#' {
				d.trees[Domain.Day3Coord{X: rowct, Y: linect}] = true
			}
		}

		linect++
		d.forestSizeX = len(line)
	}

	d.forestSizeY = linect
}
