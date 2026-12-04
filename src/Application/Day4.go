package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
	"strings"
)

type Day4 struct {
	input []string
}

func (d *Day4) Part1(input *bufio.Scanner) error {
	d.parseInput(input)

	operations := 0
	for _, input := range d.input {
		ops := countOperations(input)
		fmt.Printf("Input %s needs operations %d\n", input, ops)
		operations += ops
	}

	fmt.Printf("PART1: %d\n", operations)
	return nil
}

func countOperations(input string) int {
	core := keepCore(input)
	pattern := findPattern(core)
	if pattern == "" {
		return 1
	}
	return len(pattern)
}

func keepCore(input string) string {
	return strings.Trim(input, "?")
}

func getFrequencies(input string) Domain.Day4Frequencies {
	freq := Domain.Day4Frequencies{}

	for i, c := range input {
		if c == '?' {
			continue
		}

		if _, ok := freq[c]; !ok {
			freq[c] = []int{}
		}

		freq[c] = append(freq[c], i)
	}

	return freq
}

func findPattern(input string) string {
	freq := getFrequencies(input)
	//fmt.Printf("Freq is %v\n", freq)
	pattern := ""

	for i := len(freq); i <= len(input); i++ {
		//fmt.Printf("Check len %d\n", i)
		found, validPattern := checkPatternLen(freq, i)
		if found {
			//fmt.Printf("Pattern %s works!!! => %s\n", i, validPattern)
			return validPattern
		}
	}

	return pattern
}

func checkPatternLen(freq Domain.Day4Frequencies, length int) (bool, string) {
	pattern := map[int]rune{}
	for inputRune, rep := range freq {
		for _, pos := range rep {
			runePos := pos % length
			if c, ok := pattern[runePos]; ok && c != inputRune {
				//fmt.Printf("  Rune %c in pos %d collides with rune %c\n", inputRune, runePos, c)
				return false, ""
			}
			//fmt.Printf("  Set rune %c at pos %d\n", inputRune, runePos)
			pattern[runePos] = inputRune
		}
	}

	runes := make([]rune, length)
	for i := 0; i < length; i++ {
		runes[i] = 'r'
	}

	for i, r := range pattern {
		runes[i] = r
	}

	return true, string(runes)
}

func (d *Day4) Part2(input *bufio.Scanner) error {
	d.parseInput(input)

	longInput := strings.Join(d.input, "")

	ops := countOperations(longInput)
	fmt.Printf("Input %s needs operations %d\n", longInput, ops)

	fmt.Printf("PART2: %d\n", ops)
	return nil
}

func (d *Day4) parseInput(input *bufio.Scanner) {
	d.input = []string{}
	//input.Split(bufio.ScanRunes)

	for input.Scan() {
		line := input.Text()
		if len(line) == 0 {
			continue
		}

		d.input = append(d.input, line)

	}

}
