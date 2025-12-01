package main

import (
	"testing"
)

type powTestData struct {
	x int
	y int
	result int
}
func TestPow(t *testing.T) {
	testData := [3]powTestData{
		{x: 3, y: 2, result: 9},
		{x: 10, y: 3, result: 1000},
		{x: 10, y: 0, result: 1},
	}

	for _, d := range testData {
		result := pow(d.x, d.y)
		if result != d.result {
			t.Errorf("pow: got %d, expected %d", result, d.result)
		}
	}


}
