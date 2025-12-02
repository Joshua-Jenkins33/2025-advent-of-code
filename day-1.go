package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

func ExecuteRotationSequence(move string, currentPosition int) int {
	position := currentPosition

	dir := move[0]
	steps, _ := strconv.Atoi(move[1:]) // convert rest to int

	if dir == 'R' {
		position = (position + steps) % 100
	} else if dir == 'L' {
		position = (position - steps) % 100

		// Go's % can be negative; fix that
		if position < 0 {
			position += 100
		}
	}

	return position
}

func IncrementPasswordIf(password int, condition bool) int {
	if condition {
		password++
	}
	return password
}

func main() {
	// Open the file
	lines, err := ReadLines("day-1-input.txt")
	if err != nil {
		panic(err)
	}

	position := 50 // starting point: 0-99
	password := 0

	for _, move := range lines {
		position = ExecuteRotationSequence(move, position)
		password = IncrementPasswordIf(password, position == 0)
	}

	fmt.Println("Password:", password)

}
