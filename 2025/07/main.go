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
	var timelines [][]bool
	timeline_count := 0
	start_col_idx := -1

	for col_idx := range col_count {
		if cols[col_idx][0] == TypeBeam {
			start_col_idx = col_idx
			break
		}
	}

	if start_col_idx == -1 {
		panic("could not find start beam")
	}

	cur_col_idx := start_col_idx
	cur_row_idx := 0

	timelines = append(timelines, []bool{})
	cur_timelines_idx := 0

	timeline_count_check := -1
	for timeline_count_check != timeline_count {
		timeline_count_check = timeline_count
		fmt.Println("timeline count:", timeline_count)

		hit_bottom := false

		cur_timeline_idx := 0
		cur_timeline_start_len := len(timelines[cur_timeline_idx])
		for true {

			for true {
				
				if cur_row_idx == row_count -1 {
					hit_bottom = true
					break
				}
				if (cols[cur_col_idx][cur_row_idx+1] == TypeSpace) {
					cur_row_idx++
					cols[cur_col_idx][cur_row_idx] = TypeBeam
				} else if cur_timeline_start_len -1 > cur_timeline_idx {
					if timelines[cur_timelines_idx][cur_timeline_idx] == true {
						cur_col_idx++
					} else {
						cur_col_idx--
					}
					cur_timeline_idx++
				} else {
					break
				}
			}

			if hit_bottom { break }


			cur_timeline_len := len(timelines[cur_timelines_idx])

			new_timeline := make([]bool, cur_timeline_len + 1)
			new_timeline[cur_timeline_len] = true

			copy(new_timeline, timelines[cur_timelines_idx])
			timelines = append(timelines, new_timeline)

			timelines[cur_timelines_idx] = append(timelines[cur_timelines_idx], false)

			cur_col_idx--
			cur_timeline_idx++
			timeline_count++
		}
		cur_timelines_idx++
	}



	return timeline_count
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

	timeline_count := tick(cols, col_count, row_count)

	visualize(cols, col_count, row_count)

	println("timeline count:", timeline_count)
}
