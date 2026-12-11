package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
)

type Day11 struct {
	instructions []Domain.D11Instruction
}

func (d *Day11) Part1(input *bufio.Scanner) error {
	d.parseInput(input)

	acc := 2026

	for _, instr := range d.instructions {
		acc = instr.Operate(acc)
	}

	fmt.Printf("PART1: %d\n", acc)
	return nil
}

func (d *Day11) Part2(input *bufio.Scanner) error {
	d.parseInput(input)

	// 	slices.Reverse(d.instructions)
	//
	// 	acc := 2026
	// 	for _, instr := range d.instructions {
	// 		acc = instr.ReverseOperate(acc)
	// 	}
	//
	// 	fmt.Printf("PART2: %d\n", acc)
	return nil
}

func (d *Day11) parseInput(input *bufio.Scanner) {
	d.instructions = []Domain.D11Instruction{}
	//input.Split(bufio.ScanRunes)

	for input.Scan() {
		line := input.Text()
		if len(line) == 0 {
			continue
		}

		instr, found := Domain.D11ParseInstruction(line)
		if !found {
			fmt.Printf("Discarding instruction %s\n", line)
			continue
		}

		d.instructions = append(d.instructions, instr)

	}

}
