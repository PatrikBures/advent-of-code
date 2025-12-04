package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

const ColQty = 140
const RowQty = 140

type State uint8
const (
	StateYes State = iota
	StateNo
	StateAccessible
)

func convertFile(r io.Reader, cols *[ColQty][RowQty]State) error {

	scanner := bufio.NewScanner(r)

	curRow := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		for curCol := range ColQty {
			char := line[curCol]

			var s State

			if char == '@' {
				 s = StateYes
			} else {
				s = StateNo
			}

			cols[curCol][curRow] = s
		}

		curRow++
	}

	if err := scanner.Err(); err != nil {
		return err
	}
	
	return nil
}

func main() {

	const path = "./input.txt"
	var cols [ColQty][RowQty]State
	
	fmt.Println("RowQty:", RowQty, "ColQty:", ColQty)

	// --- creates array of arrays ---
	r, err := os.Open(path)
	if err != nil {
		panic(err)
	}

	defer r.Close()

	convertFile(r, &cols)

	_, err = r.Seek(0, 0)
	if err != nil {
		panic(err)
	}

	for curRow := range RowQty {
		for curCol := range ColQty {
			s := cols[curCol][curRow]
			if s == StateYes {
				fmt.Printf("X")
			} else {
				fmt.Printf(" ")
			}
		}
		fmt.Println()
	}

}
