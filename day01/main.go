package main

import (
	"bufio"
	"fmt"
	"github.com/gookit/goutil/dump"
	"log"
	"os"
	"strconv"
)

const start_point = 50
const dial_min = 0
const dial_max = 99

// const filename = "example.txt"
// const filename = "test.txt"
const filename = "input1.txt"

type rotation struct {
	direction string
	clicks    int
}

func main() {
	fmt.Println("Advent of Code - Day 01")
	rotations := getRotations()
	zeroCountAtPosition := 0
	totalCLicks := dial_max - dial_min + 1
	position := start_point

	for _, rotation := range rotations {
		direction := rotation.direction
		normalizedClicks := normalizeClicks(rotation, totalCLicks)

		if direction == "L" {
			position = position - normalizedClicks
			if position < 0 {
				position += 100
			}
		} else {
			position = position + normalizedClicks
			if position > 99 {
				position -= 100
			}
		}

		if position == 0 {
			zeroCountAtPosition++
		}
	}

	dump.P(zeroCountAtPosition)
}

func getRotations() []rotation {
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalln(err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Fatalln(err)
		}
	}(file)

	rotations := make([]rotation, 0)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		direction := line[0:1]
		clicks, err := strconv.Atoi(line[1:])
		if err != nil {
			log.Fatalln(err)
		}

		rotations = append(rotations, rotation{direction, clicks})
	}

	return rotations
}

func normalizeClicks(rotation rotation, totalCLicks int) int {
	quotient := rotation.clicks / totalCLicks

	return rotation.clicks - (totalCLicks * quotient)
}
