package Application

import (
	"adventofcode2026/Domain"
	"bufio"
	"fmt"
	"sort"
	"strconv"
)

type Day1 struct {
	objects Domain.Day1Objects
}

func (d *Day1) Part1(input *bufio.Scanner) error {
	d.objects = Domain.Day1Objects{}

	d.parseInput(input)

	sorted := d.sortObjects()

	fmt.Printf("PART1: %d\n", sorted[0].Key*sorted[1].Key*sorted[2].Key)

	return nil
}

func (d *Day1) Part2(input *bufio.Scanner) error {
	d.objects = Domain.Day1Objects{}

	d.parseInput(input)

	sorted := d.sortObjects()

	fmt.Printf("PART2: %d\n", sorted[len(sorted)-1].Key*sorted[len(sorted)-2].Key*sorted[len(sorted)-3].Key)

	return nil
}

func (d *Day1) sortObjects() []Domain.Day1Object {
	var vals []Domain.Day1Object
	for _, v := range d.objects {
		vals = append(vals, v)
	}

	sort.Slice(vals, func(i, j int) bool {
		return vals[i].Value > vals[j].Value
	})

	return vals
}

func (d *Day1) parseInput(input *bufio.Scanner) {
	for input.Scan() {
		line := input.Text()
		if _, ok := d.objects[line]; !ok {
			key, _ := strconv.Atoi(line)
			d.objects[line] = Domain.Day1Object{Key: key, Value: 0}
		}

		upd := d.objects[line]
		upd.Value++
		d.objects[line] = upd
	}
	// 	expr, _ := regexp.Compile(`(\d+)\s+(\d+)`)
	//
	// 	d.list1 = make([]int, 0)
	// 	d.list2 = make([]int, 0)
	// 	d.map1 = make(map[int]int)
	// 	d.map2 = make(map[int]int)
	//
	// 	for input.Scan() {
	// 		line := input.Text()
	// 		matches := expr.FindStringSubmatch(line)
	// 		num1, _ := strconv.Atoi(matches[1])
	// 		num2, _ := strconv.Atoi(matches[2])
	// 		d.list1 = append(d.list1, num1)
	// 		d.list2 = append(d.list2, num2)
	//
	// 		if _, ok := d.map1[num1]; !ok {
	// 			d.map1[num1] = 0
	// 		}
	//
	// 		if _, ok := d.map2[num2]; !ok {
	// 			d.map2[num2] = 0
	// 		}
	//
	// 		d.map1[num1]++
	// 		d.map2[num2]++
	// 	}

}
