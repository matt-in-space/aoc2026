package day01

import (
	"aoc/util"
	"cmp"
	"maps"
	"slices"
)

func Part1(input string) int {
	nums := util.Ints(input)
	f := frequencies(nums)
	return product(f, func(a, b int) int {
		return cmp.Compare(f[b], f[a])
	})
}

func Part2(input string) int {
	nums := util.Ints(input)
	f := frequencies(nums)
	return product(f, func(a, b int) int {
		return cmp.Compare(f[a], f[b])
	})
}

func frequencies(ints []int) map[int]int {
	m := make(map[int]int)
	for _, n := range ints {
		m[n] += 1
	}
	return m
}

func product(f map[int]int, fn func(a, b int) int) int {
	keys := slices.Collect(maps.Keys(f))
	slices.SortFunc(keys, fn)
	top := keys[:3]
	return top[0] * top[1] * top[2]
}
