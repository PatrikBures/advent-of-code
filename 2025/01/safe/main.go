package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	const path = "./input.txt"


	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}

	defer f.Close()

	scanner := bufio.NewScanner(f)

	currentNumber := 50
	password := 0

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		val, err := strconv.Atoi(line[1:])
		if err != nil {
			fmt.Println("Error reading line:", line)
			continue
		}

		if line[0] == 'L' {
			for range val {
				currentNumber--
				if currentNumber == -1 {
					currentNumber = 99
				} else if currentNumber == 0 {
					password++
				}
			}
		} else {
			for range val {
				currentNumber++
				if currentNumber == 100 {
					currentNumber = 0
				} 
				if currentNumber == 0 {
					password++
				}
			}
		}

		fmt.Println(currentNumber)
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println("Password number:", password)
}
