// TESTS
package main

import (
	"testing"
)

func TestAbs(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{input: -5, expected: 5},
		{input: 5, expected: 5},
		{input: 0, expected: 0},
	}

	for _, test := range tests {
		result := abs(test.input)
		if result != test.expected {
			t.Errorf("abs(%d) = %d; expected %d", test.input, result, test.expected)
		}
	}
}

func TestPartOne(t *testing.T) {
	leftList := []int{1, 2, 3}
	rightList := []int{3, 2, 1}
	expected := 4 // |1-3| + |2-2| + |3-1| = 2 + 0 + 2 = 4

	result := part_one(leftList, rightList)
	if result != expected {
		t.Errorf("part_one(%v, %v) = %d; expected %d", leftList, rightList, result, expected)
	}
}

func TestCount(t *testing.T) {
	list := []int{1, 2, 2, 3, 3, 3}
	target := 2
	expected := 2

	result := count(list, target)
	if result != expected {
		t.Errorf("count(%v, %d) = %d; expected %d", list, target, result, expected)
	}
}

func TestPartTwo(t *testing.T) {
	leftList := []int{1, 2, 3}
	rightList := []int{3, 2, 1}
	expected := 6 // (1*1) + (1*2) + (1*3) = 1 + 2 + 3 = 6

	result := part_two(leftList, rightList)
	if result != expected {
		t.Errorf("part_two(%v, %v) = %d; expected %d", leftList, rightList, result, expected)
	}
}