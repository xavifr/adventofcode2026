package Domain

import (
	"regexp"
	"strconv"
)

type Day7Coords struct {
	X, Y int
}

type Day7Instruction struct {
	Type       string
	Waypoint   string
	Coord      Day7Coords
	Reference1 string
	Reference2 string
}

type Day7Waypoint struct {
	Coord Day7Coords
}

type Day7Instructions map[string]Day7Instruction

func ParseInstruction(instruction string) (Day7Instruction, []Day7Instruction) {
	reg_direct := regexp.MustCompile(`^([A-Z]+) is at (\d+),(\d+)$`)
	reg_relative := regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
	reg_between := regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)

	matches_direct := reg_direct.FindStringSubmatch(instruction)
	if matches_direct != nil {
		posX, _ := strconv.Atoi(matches_direct[2])
		posY, _ := strconv.Atoi(matches_direct[3])
		return Day7Instruction{
			Type:     "exact",
			Waypoint: matches_direct[1],
			Coord: Day7Coords{
				X: posX,
				Y: posY,
			},
		}, nil
	}

	matches_relative := reg_relative.FindStringSubmatch(instruction)
	if matches_relative != nil {
		posX, _ := strconv.Atoi(matches_relative[2])
		posY, _ := strconv.Atoi(matches_relative[3])
		return Day7Instruction{
			Type:     "relative",
			Waypoint: matches_relative[1],
			Coord: Day7Coords{
				X: posX,
				Y: posY,
			},
			Reference1: matches_relative[4],
		}, []Day7Instruction{
			{
				Type:     "relative",
				Waypoint: matches_relative[4],
				Coord: Day7Coords{
					X: -posX,
					Y: -posY,
				},
				Reference1: matches_relative[1],
			},
		}

	}

	matches_between := reg_between.FindStringSubmatch(instruction)
	if matches_between != nil {
		return Day7Instruction{
			Type:       "between",
			Waypoint:   matches_between[1],
			Reference1: matches_between[2],
			Reference2: matches_between[3],
		}, []Day7Instruction{
			{
				Type:       "continue",
				Waypoint:   matches_between[2],
				Reference1: matches_between[3],
				Reference2: matches_between[1],
			},
			{
				Type:       "continue",
				Waypoint:   matches_between[3],
				Reference1: matches_between[2],
				Reference2: matches_between[1],
			},
		}
	}
	return Day7Instruction{}, nil
}
