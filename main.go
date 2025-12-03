package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Instruction struct {
	RotateDirection string
	RotateNumber    int
}

func main() {

	file, err := os.Open("input.txt")

	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var instructions []Instruction
	for scanner.Scan() {
		line := scanner.Text()

		if len(line) > 0 {
			var n Instruction
			strLen := len(line)
			n.RotateDirection = string(line[0])
			n.RotateNumber, _ = strconv.Atoi(line[1:strLen])
			instructions = append(instructions, n)
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("error during scanning: %v", err)
	}

	// sample := []string{"L68", "L30", "R48", "L5", "R60", "L55", "L1", "L99", "R14", "L82"}

	//start point
	const startPoint = 50

	// instructions = parseInput(sample)

	// fmt.Println(instructions)

	calculateDialPosition(startPoint, instructions)
}

func calculateDialPosition(startPos int, n []Instruction) {
	var currentPos, numberOfTimesAtZero int
	currentPos = startPos

	for _, v := range n {
		fmt.Println("Direction:", v.RotateDirection, "Number:", v.RotateNumber)

		if v.RotateNumber > 100 {
			quotient := v.RotateNumber / 100
			numberOfTimesAtZero += quotient
			v.RotateNumber = v.RotateNumber % 100
		}

		startFromZero := false

		if currentPos == 0 {
			startFromZero = true
		}

		if v.RotateDirection == "L" {
			currentPos -= v.RotateNumber
			if currentPos < 0 {
				currentPos = currentPos + 100
				if !startFromZero {
					numberOfTimesAtZero += 1
				}
			} else if currentPos == 0 {
				numberOfTimesAtZero += 1
			}
			fmt.Println("New Position after left rotation: ", currentPos)
		} else {
			currentPos += v.RotateNumber
			if currentPos > 100 {
				currentPos = currentPos - 100

				if !startFromZero {
					numberOfTimesAtZero += 1
				}
			} else if currentPos == 100 {
				currentPos = currentPos - 100
				numberOfTimesAtZero += 1
			}
			fmt.Println("New Position after right rotation: ", currentPos)
		}

		fmt.Println("Number of times at 0 for rotation: ", numberOfTimesAtZero)
	}

	fmt.Println("Number of times at 0: ", numberOfTimesAtZero)
}

func parseInput(inputCommand []string) []Instruction {
	var insts []Instruction

	for _, v := range inputCommand {
		if len(v) > 0 {
			var n Instruction
			strLen := len(v)
			n.RotateDirection = string(v[0])
			n.RotateNumber, _ = strconv.Atoi(v[1:strLen])
			insts = append(insts, n)
		}
	}

	return insts
}
