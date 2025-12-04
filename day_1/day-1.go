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

func MoveRight(pos, steps int) (int, int) {
	passes := (pos + steps) / 100
	pos = (pos + steps) % 100
	return pos, passes
}

func MoveLeft(pos, steps int) (int, int) {
	passes := 0
	if steps > 100 {
		passes = (steps / 100)
	} else if steps > pos {
		passes++
	} else if steps == pos {
		passes++
	}
	pos = ((pos-steps)%100 + 100) % 100
	return pos, passes
}

func ExecuteRotationSequence(move string, currentPosition int) (int, int) {
	position := currentPosition
	passes := 0

	dir := move[0]
	steps, _ := strconv.Atoi(move[1:]) // convert rest to int

	switch dir {
	case 'R':
		position, passes = MoveRight(position, steps)
	case 'L':
		position, passes = MoveLeft(position, steps)
	}

	return position, passes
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
		passes := 0
		fmt.Println("\nMove:", move)
		fmt.Println("Starting Position: ", position)

		position, passes = ExecuteRotationSequence(move, position)

		fmt.Println("Ending Position: ", position)
		fmt.Println("Passes: ", passes)
		// password = IncrementPasswordIf(password, position == 0)
		password += passes
		fmt.Println("Password Total:", password)
	}

	fmt.Println("Password:", password)

}
