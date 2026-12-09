package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
)

type Day7 struct {
	instructions         Domain.Day7Instructions
	indirectInstructions Domain.Day7Instructions
	waypoints            map[string]Domain.Day7Waypoint
}

func (d *Day7) Part1(input *bufio.Scanner) error {
	d.parseInput(input)

	fmt.Printf("instructions: %v\n", d.instructions)

	coords := d.resolveInstr("SHOVEL")

	fmt.Printf("PART1: %d,%d\n", coords.X, coords.Y)
	return nil
}

func (d *Day7) Part2(input *bufio.Scanner) error {
	d.parseInput(input)

	coords := d.resolveInstr("X")

	fmt.Printf("PART2: %d,%d\n", coords.X, coords.Y)
	return nil
}

func (d *Day7) resolveInstr(waypoint string) Domain.Day7Coords {
	instruction := d.instructions[waypoint]
	if instruction.Type == "" {
		instruction = d.indirectInstructions[waypoint]
	}
	if instruction.Type == "" {
		fmt.Printf("Instruction Not found\n")
		return Domain.Day7Coords{}
	}

	fmt.Printf("Trying to find %s\n", instruction.Waypoint)

	if instruction.Type == "exact" {
		wcoord := instruction.Coord
		fmt.Printf("  %s is at %d,%d\n", instruction.Waypoint, wcoord.X, wcoord.Y)
		return wcoord
	} else if instruction.Type == "relative" {
		ref1coord := Domain.Day7Coords{}
		if ref1, ok := d.waypoints[instruction.Reference1]; ok {
			ref1coord = ref1.Coord
		} else {
			fmt.Printf("  Recurse to %s\n", instruction.Reference1)
			ref1coord = d.resolveInstr(instruction.Reference1)
		}
		wcoord := Domain.Day7Coords{
			X: ref1coord.X + instruction.Coord.X,
			Y: ref1coord.Y + instruction.Coord.Y,
		}
		d.waypoints[instruction.Waypoint] = Domain.Day7Waypoint{
			Coord: wcoord,
		}
		fmt.Printf("  %s is at %d,%d\n", instruction.Waypoint, wcoord.X, wcoord.Y)
		return wcoord
	} else if instruction.Type == "between" {
		ref1coord := Domain.Day7Coords{}
		if ref1, ok := d.waypoints[instruction.Reference1]; ok {
			ref1coord = ref1.Coord
		} else {
			fmt.Printf("  Recurse to %s\n", instruction.Reference1)
			ref1coord = d.resolveInstr(instruction.Reference1)
		}
		ref2coord := Domain.Day7Coords{}
		if ref2, ok := d.waypoints[instruction.Reference2]; ok {
			ref2coord = ref2.Coord
		} else {
			fmt.Printf("  Recurse to %s\n", instruction.Reference1)
			ref2coord = d.resolveInstr(instruction.Reference2)
		}

		wcoord := Domain.Day7Coords{
			X: (ref1coord.X + ref2coord.X) / 2,
			Y: (ref1coord.Y + ref2coord.Y) / 2,
		}
		d.waypoints[instruction.Waypoint] = Domain.Day7Waypoint{
			Coord: wcoord,
		}

		fmt.Printf("  %s is at %d,%d\n", instruction.Waypoint, wcoord.X, wcoord.Y)
		return wcoord

	} else if instruction.Type == "continue" {
		ref1coord := Domain.Day7Coords{}
		if ref1, ok := d.waypoints[instruction.Reference1]; ok {
			ref1coord = ref1.Coord
		} else {
			fmt.Printf("  Recurse to %s\n", instruction.Reference1)
			ref1coord = d.resolveInstr(instruction.Reference1)
		}
		ref2coord := Domain.Day7Coords{}
		if ref2, ok := d.waypoints[instruction.Reference2]; ok {
			ref2coord = ref2.Coord
		} else {
			fmt.Printf("  Recurse to %s\n", instruction.Reference1)
			ref2coord = d.resolveInstr(instruction.Reference2)
		}

		wcoord := Domain.Day7Coords{
			X: ref2coord.X + (ref2coord.X - ref1coord.X),
			Y: ref2coord.Y + (ref2coord.Y - ref1coord.Y),
		}
		d.waypoints[instruction.Waypoint] = Domain.Day7Waypoint{
			Coord: wcoord,
		}

		fmt.Printf("  %s is at %d,%d\n", instruction.Waypoint, wcoord.X, wcoord.Y)
		return wcoord

	}
	return Domain.Day7Coords{}
}

func (d *Day7) parseInput(input *bufio.Scanner) {
	d.instructions = Domain.Day7Instructions{}
	d.indirectInstructions = Domain.Day7Instructions{}
	d.waypoints = map[string]Domain.Day7Waypoint{}
	//input.Split(bufio.ScanRunes)

	for input.Scan() {
		line := input.Text()
		if len(line) == 0 {
			continue
		}

		instr, indInstrs := Domain.ParseInstruction(line)

		d.instructions[instr.Waypoint] = instr
		for _, instr := range indInstrs {
			if _, ok := d.indirectInstructions[*&instr.Waypoint]; ok {
				continue
			}
			d.indirectInstructions[*&instr.Waypoint] = instr
		}

	}
}
