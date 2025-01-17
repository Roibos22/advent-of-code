package main

import (
	"bufio"
	"strconv"
	"strings"
	"fmt"
	"sort"
	"os"
	"reflect"
	"testing"
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func parse_file(filename string) ([]int, []int) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println("Error opening file:", err)
		return nil, nil
	}
	defer file.Close()

	leftList, rightList := []int{}, []int{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			fmt.Println("Error: line does not contain two fields:", line)
			continue
		}

		leftValue, err := strconv.Atoi(fields[0])
		if err != nil {
			fmt.Println("Error converting left value:", err)
			continue
		}
		rightValue, err := strconv.Atoi(fields[1])
		if err != nil {
			fmt.Println("Error converting right value:", err)
			continue
		}

		leftList = append(leftList, leftValue)
		rightList = append(rightList, rightValue)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	sort.Ints(leftList)
	sort.Ints(rightList)

	return leftList, rightList
}

func part_one(leftList, rightList []int) int {
	var distance int = 0
	for i:= 0; i < len(leftList); i++ {
		distance += abs(leftList[i] - rightList[i])
	}
	return distance
}

func count(list []int, target int) int {
	count := 0
	for _, value := range list {
		if value == target {
			count++
		}
	}
	return count
}

func part_two(leftList, rightList []int) int {
	similiarity_score := 0
	for i := 0; i < len(leftList); i++ {
		similiarity_score += count(rightList, leftList[i]) * leftList[i]
	}
	return similiarity_score
}

func main() {
	leftList, rightList := parse_file("input.txt")
	fmt.Println("Part 1 -> ", part_one(leftList, rightList))
	fmt.Println("Part 2 -> ", part_two(leftList, rightList))
}

// TESTS

// TestAbs tests the abs function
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

// TestParseFile tests the parse_file function (mocking file operations is complex, so this is a placeholder)
func TestParseFile(t *testing.T) {
	// This is a placeholder. In practice, you would use a mock file or a temporary file.
	// Example: Use os.WriteFile to create a temporary file for testing.
}

// TestPartOne tests the part_one function
func TestPartOne(t *testing.T) {
	leftList := []int{1, 2, 3}
	rightList := []int{3, 2, 1}
	expected := 4 // |1-3| + |2-2| + |3-1| = 2 + 0 + 2 = 4

	result := part_one(leftList, rightList)
	if result != expected {
		t.Errorf("part_one(%v, %v) = %d; expected %d", leftList, rightList, result, expected)
	}
}

// TestCount tests the count function
func TestCount(t *testing.T) {
	list := []int{1, 2, 2, 3, 3, 3}
	target := 2
	expected := 2

	result := count(list, target)
	if result != expected {
		t.Errorf("count(%v, %d) = %d; expected %d", list, target, result, expected)
	}
}

// TestPartTwo tests the part_two function
func TestPartTwo(t *testing.T) {
	leftList := []int{1, 2, 3}
	rightList := []int{3, 2, 1}
	expected := 10 // (1*1) + (1*2) + (1*3) = 1 + 2 + 3 = 6

	result := part_two(leftList, rightList)
	if result != expected {
		t.Errorf("part_two(%v, %v) = %d; expected %d", leftList, rightList, result, expected)
	}
}