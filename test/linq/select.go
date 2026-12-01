// run

// test different types of select expressions

package main

import (
	"fmt"
	"slices"
)

type person struct {
	name string
	age  int
}

func check[T comparable](name string, got, want []T) {
	if !slices.Equal(got, want) {
		panic(fmt.Sprintf("%s: got %v, want %v", name, got, want))
	}
}

// query inside a function other than main, over a parameter
func doubled(xs []int) []int {
	return from x in xs where x > 1 select x * 2
}

func main() {
	// select computes a new value from X
	check("select x * 2 in another function", doubled([]int{1, 2, 3}), []int{4, 6})

	// result type differs from the element type: []string from []person
	people := []person{{"Ann", 30}, {"Bob", 17}, {"Cat", 45}}
	check("[]string from []person",
		from p in people where p.age >= 18 select p.name,
		[]string{"Ann", "Cat"})

	// arrays work as a source too
	arr := [4]string{"go", "c", "rust", "zig"}
	check("array source",
		from s in arr where len(s) > 1 select s + "!",
		[]string{"go!", "rust!", "zig!"})

	// result slice is nil
	none := from n in []int{1, 2, 3} where n > 100 select n
	if none != nil {
		panic(fmt.Sprintf("no results: got %#v, want nil slice", none))
	}
}
