package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type State uint8

const (
	StateYes State = iota
	StateNo
	StateAccessible
)

func main() {

	const path = "./input.txt"
	const col_qty = 140
	const row_qty = 140
	var cols [140][140]State
	
	fmt.Println("row_qty:", row_qty, "col_qty:", col_qty)

	// --- creates array of arrays ---
	r, err := os.Open(path)
	if err != nil {
		panic(err)
	}

	defer r.Close()

	scanner := bufio.NewScanner(r)

	cur_row := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		for cur_col := range col_qty {
			char := line[cur_col]

			var s State

			if char == '@' {
				 s = StateYes
			} else {
				s = StateNo
			}

			cols[cur_col][cur_row] = s
		}

		cur_row++
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}
	r.Close()

	for cur_row := range row_qty {
		for cur_col := range col_qty {
			s := cols[cur_col][cur_row]
			if s == StateYes {
				fmt.Printf("X")
			} else {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}

}
