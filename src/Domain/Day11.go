package Domain

import (
	"regexp"
	"strconv"
)

type D11Operation rune
type D11Condition rune

const (
	D11Sum D11Operation = '+'
	D11Sub D11Operation = '-'

	D11No D11Condition = ' '
	D11GT D11Condition = '>'
	D11LT D11Condition = '<'
)

type D11Instruction struct {
	Operation D11Operation
	Operand   int
	Condition D11Condition
	CompareTo int
}

func (di *D11Instruction) Operate(acc int) int {
	if (di.Condition == D11GT && acc < di.CompareTo) || (di.Condition == D11LT && acc > di.CompareTo) {
		return acc
	}

	switch di.Operation {
	case D11Sum:
		return acc + di.Operand
	case D11Sub:
		return di.Operand - acc
	}

	return acc
}

// func (di *D11Instruction) ReverseOperate(result int) []int {
// 	var possible_acc int
// 	switch di.Operation {
// 	case D11Sum:
// 		possible_acc = result - di.Operand
// 	case D11Sub:
// 		possible_acc = di.Operand - result
// 	}
// 
// 	if (di.Condition == D11GT && acc < di.CompareTo) || (di.Condition == D11LT && acc > di.CompareTo) {
// 		return acc
// 	}
// 
// 	switch di.Operation {
// 	case D11Sum:
// 		return acc + di.Operand
// 	case D11Sub:
// 		return di.Operand - acc
// 	}
// 
// 	return acc
// }

func D11ParseInstruction(instruction string) (D11Instruction, bool) {
	re_sum := regexp.MustCompile(`^acc = acc \+ (-?\d+)(?:\s|$)`)
	re_sub := regexp.MustCompile(`^acc = (-?\d+) - acc`)
	re_cond := regexp.MustCompile(` if acc ([<>]) (-?\d+)$`)

	instr := D11Instruction{}

	matches_sum := re_sum.FindStringSubmatch(instruction)
	matches_sub := re_sub.FindStringSubmatch(instruction)
	if len(matches_sum) != 0 {
		instr.Operation = D11Sum
		op, _ := strconv.Atoi(matches_sum[1])
		instr.Operand = op
	} else if len(matches_sub) != 0 {
		instr.Operation = D11Sub
		op, _ := strconv.Atoi(matches_sub[1])
		instr.Operand = op
	} else {
		return instr, false
	}

	matches_cond := re_cond.FindStringSubmatch(instruction)
	if len(matches_cond) != 0 {
		if matches_cond[1] == string(D11GT) {
			instr.Condition = D11GT
		} else {
			instr.Condition = D11LT
		}
		op, _ := strconv.Atoi(matches_cond[2])
		instr.CompareTo = op
	}

	return instr, true
}
