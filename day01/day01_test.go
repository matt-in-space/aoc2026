package day01

import (
	"testing"
)

const testInput = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	got := Part1(testInput)
	if got != 186276 {
		t.Errorf("Part1() returned value %d", got)
	}
}

func TestPart2(t *testing.T) {
	got := Part2(testInput)
	if got != 193050 {
		t.Errorf("Part1() returned value %d", got)
	}
}
