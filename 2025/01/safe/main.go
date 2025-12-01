package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
)

func charToInt(c byte) int {

	digits := []byte{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}

	i := 0
	for i = 0; i < 10; i++ {
		if c == digits[i] {
			break
		}
	}

	return i
}

func pow(x int, y int) int {
	n := 1
	for range y {
		n *= x
	}

	return n
}

func stringToInt(s string) int {
	num := 0
	y := 0

	// reverse for loop
	// -2 instead of -1 because also skipping new line
	for i := len(s)-2; i >= 0; i-- {

		n := charToInt(s[i])
		add := n * pow(10, y)

		num += add

		y ++
	}

			return num
}

func main() {

	const path = "./input.txt"


	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}

	defer func() {
		if err := f.Close(); err != nil {
			panic(err)
		}
	}()

	r := bufio.NewReader(f)

	// minNum := 0
	currentNumber := 50
	// maxNum := 99

	for {
		s, err := r.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			panic(err)
		}

		if errors.Is(err, io.EOF) {
			break
		}

		left := false

		if s[0] == 'L' {
			left = true 
		}

		num := stringToInt(s[1:])
		if left {
			num = -num
		}

		if num > 99 {
			num = num % 100
		}

		newNumber := currentNumber + num
		if newNumber > 99 {
			currentNumber = newNumber - 100
		} else if newNumber < 0 {
			currentNumber = newNumber + 100
		} else {
			currentNumber = newNumber
		}
	}

	fmt.Println("Password number:", currentNumber)
}
