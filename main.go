package main

import (
	"aoc/day01"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type solution struct {
	part1, part2 func(string) int
}

var days = map[string]solution{
	"01": {day01.Part1, day01.Part2},
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run . <day> [input-file]")
		os.Exit(1)
	}

	day := os.Args[1]
	if len(day) == 1 {
		day = "0" + day
	}

	sol, ok := days[day]
	if !ok {
		fmt.Fprintf(os.Stderr, "day %s is not implemented", day)
		os.Exit(1)
	}

	path := filepath.Join("inputs", day+".txt")
	if len(os.Args) > 2 {
		path = os.Args[2]
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	input := strings.TrimSpace(string(data))

	fmt.Println("Part 1: ", sol.part1(input))
	fmt.Println("Part 2: ", sol.part2(input))
}
