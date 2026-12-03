package util

import (
	"strconv"
	"strings"
)

func Lines(s string) []string {
	return strings.Split(s, "\n")
}

func Ints(s string) []int {
	var out []int
	for f := range strings.FieldsSeq(s) {
		num, err := strconv.Atoi(f)
		if err != nil {
			panic(err)
		}
		out = append(out, num)
	}
	return out
}
