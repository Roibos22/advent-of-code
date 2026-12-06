package main

import (
	"bufio"
	"strconv"
	"strings"
	"fmt"
	"sort"
	"os"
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

