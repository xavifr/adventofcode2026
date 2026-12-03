package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
)

type Day2 struct {
	program []int
	pos     Domain.Day2Pos
}

func (d *Day2) Part1(input *bufio.Scanner) error {
	d.program = []int{}
	d.parseInput(input)

	d2pos := Domain.Day2Pos{
		Benchs: 0,
		RelPos: d.program[0],
	}

	d.program = d.program[1:]
	for _, p := range d.program {
		d2pos.Jump(p)
	}

	fmt.Printf("PART1: %d\n", d2pos.PathLen())
	return nil
}

func (d *Day2) Part2(input *bufio.Scanner) error {
	d.program = []int{}
	d.parseInput(input)
	d.program = d.rearrangeProgram(d.program)

	fmt.Printf("Rearranged program: %s\n", printProgram(d.program))
	d2pos := Domain.Day2Pos{
		Benchs: 0,
		RelPos: 0,
	}
	for _, p := range d.program {
		d2pos.Jump(p)
	}

	fmt.Printf("PART2: %d\n", d2pos.PathLen())
	return nil
}

func (d *Day2) rearrangeProgram(program []int) []int {
	new_program := []int{}

	last_op := 0
	for len(program) > 0 {
		var op int
		program, op = extractFartestOperation(program, last_op)
		last_op = op
		new_program = append(new_program, op)
	}

	return new_program

}

func printProgram(program []int) string {
	out := ""
	for _, p := range program {
		out = fmt.Sprintf("%s%s", out, Domain.Day2RMap[p])
	}

	return out
}

func extractFartestOperation(program []int, operation int) ([]int, int) {
	idx := searchOp(program, operation)
	if idx != -1 {
		op := program[idx]
		return append(program[:idx], program[idx+1:]...), op
	}

	next_operation := operation
	for {
		next_operation = nextOp(next_operation)
		if next_operation == operation {
			break
		}

		idx := searchOp(program, next_operation)
		if idx != -1 {
			op := program[idx]
			return append(program[:idx], program[idx+1:]...), op
		}

	}

	return nil, 0
}

func searchOp(program []int, op int) int {
	for i, p := range program {
		if p == op {
			return i
		}
	}

	return -1
}

func nextOp(operation int) int {
	if operation > 0 {
		return operation - 1
	} else {
		return Domain.Day2Size - 1
	}
}

func (d *Day2) parseInput(input *bufio.Scanner) {
	input.Split(bufio.ScanRunes)

	for input.Scan() {
		char := input.Text()

		d.program = append(d.program, Domain.Day2Map[char])
	}
}
