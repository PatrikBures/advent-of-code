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
			currentNumber -= val
		} else {
			currentNumber += val
		}

		currentNumber = currentNumber % 100
		if currentNumber < 0 {
			currentNumber += 100
		}

		fmt.Println(currentNumber)

		if currentNumber == 0 {
			password++
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println("Password number:", password)
}
