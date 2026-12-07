package main

import (
	"cmp"
	"fmt"
	"slices"
)

func MinValue[T cmp.Ordered](x, y T) T {
	if x < y {
		return x
	}
	return y
}

func main() {
	fmt.Println(MinValue(3, 5))
	fmt.Println(MinValue(3.6, 3.2))
	fmt.Println(MinValue("dza", "ewqw"))

	salaries := []int{300_000, 250_000, 500_000}
	slices.Sort(salaries)
	fmt.Println(salaries)
	fmt.Println(slices.Max(salaries))
	fmt.Println(slices.Min(salaries))

	skills := []string{"Go", "Python", "Java"}
	fmt.Println(slices.Contains(skills, "Docker"))
}
