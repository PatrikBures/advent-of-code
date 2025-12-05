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
	rollsRemovedQty := 0
	
	fmt.Println("RowQty:", RowQty, "ColQty:", ColQty)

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


	removedRollsRound := 1
	for removedRollsRound != rollsRemovedQty {

		removedRollsRound = rollsRemovedQty

		for curRow := range RowQty {
			for curCol := range ColQty {
				if cols[curCol][curRow] == StateNo {
					continue
				}
				// -1 because this will count itself
				surroundingRolls := -1

				// fmt.Printf("\nchecking roll at row: %d, col: %d\n", curRow, curCol)
				for curRowPat := -1; curRowPat <= 1; curRowPat++ {
					for curColPat := -1; curColPat <= 1; curColPat++ {
						checkRow := curRow + curRowPat 
						checkCol := curCol + curColPat

						if checkRow < 0 || checkRow >= RowQty || checkCol < 0 || checkCol >= ColQty {
							continue
						}

						// fmt.Printf("a row: %d, col: %d", checkRow, checkCol)

						s := cols[checkCol][checkRow]
						if s != StateNo {
							// fmt.Printf(" @")
							surroundingRolls += 1
						}

						// fmt.Println()
					}
				} 

				if surroundingRolls < 4 {
					// fmt.Printf("%d < 4, is accessible\n", surroundingRolls)
					cols[curCol][curRow] = StateNo
					rollsRemovedQty++
				} else {
					// fmt.Printf("%d < 4, is not accessible\n", surroundingRolls)
				}
			}
		}
	}

	for curRow := range RowQty {
		for curCol := range ColQty {
			switch cols[curCol][curRow] {
			case StateYes:
				fmt.Printf("@")
			default:
				fmt.Printf("-")
			}

		}
		fmt.Println()
	}

	fmt.Println("rolls removed qty:", rollsRemovedQty)

}
