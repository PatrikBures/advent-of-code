package main

import (
	"fmt"
	"os"
	"strings"
)

const (
	TypeSpace = iota
	TypeSplitter
	TypeBeam
)

func visualize(cols [][]int, col_count int, row_count int) {
	for row_idx := range row_count {
		for col_idx := range col_count {
			t := cols[col_idx][row_idx]
			switch t {
			case TypeSpace:
				fmt.Printf(" ")
			case TypeBeam:
				fmt.Printf("|")
			case TypeSplitter:
				fmt.Printf("^")
			}
		}
		fmt.Println()
	}
}

func tick(cols [][]int, col_count int, row_count int) int {
	total_splits := 0
	for row_idx := range row_count {
		for col_idx := range col_count {
			if row_idx == 0 { continue }

			t := cols[col_idx][row_idx]

			switch t {
			case TypeSpace:
				if cols[col_idx][row_idx -1] == TypeBeam {
					cols[col_idx][row_idx] = TypeBeam
				}
			case TypeSplitter:
				if cols[col_idx][row_idx -1] == TypeBeam {
					cols[col_idx-1][row_idx] = TypeBeam
					cols[col_idx+1][row_idx] = TypeBeam
					total_splits++
				}
			}
		}
	}
	return total_splits
}

func main() {

	const path = "input.txt"

	file, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	lines := strings.Split(string(file), "\n")

	// for _, line := range lines {
	// 	fmt.Println(line)
	// }

	row_count := len(lines)
	col_count := len(lines[0])

	cols := make([][]int, col_count)

	for i := range cols {
		cols[i] = make([]int, row_count)
	}

	for row_idx, line := range lines {
		for col_idx, char := range line {
			switch char {
			case '.':
				cols[col_idx][row_idx] = TypeSpace
			case '^':
				cols[col_idx][row_idx] = TypeSplitter
			case 'S':
				cols[col_idx][row_idx] = TypeBeam
			default:
				panic("unrecognized character in input")
			}
		}
	}

	total_splits := tick(cols, col_count, row_count)

	visualize(cols, col_count, row_count)

	println("total splits:", total_splits)
}
