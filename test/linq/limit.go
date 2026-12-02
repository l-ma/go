// run

// tests for the optional limit clause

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

var calls int

// next counts how often it's called, to check that N is evaluated exactly once
func next() int {
	calls++
	return 2
}

func main() {
	numbers := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	scores := []int{90, 71, 82, 93, 75, 82}
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}, {"Eve", 35}}

	// basic: the first 3 matches, in source order
	check("basic",
		from n in numbers where n%2 == 0 select n limit 3,
		[]int{0, 2, 4})

	// with orderby: sort first, then cut (top 3)
	check("top 3",
		from s in scores where s > 80 orderby s descending select s limit 3,
		[]int{93, 90, 82})

	// limit equal to / bigger than the number of results keeps everything
	check("equal",
		from n in numbers where n%2 == 0 select n limit 5,
		[]int{0, 2, 4, 6, 8})
	check("bigger",
		from n in numbers where n%2 == 0 select n limit 100,
		[]int{0, 2, 4, 6, 8})

	// limit 0 gives an empty result
	if got := from n in numbers where true select n limit 0; len(got) != 0 {
		panic(fmt.Sprintf("zero: got %v, want []", got))
	}

	// empty source
	var empty []int
	if got := from n in empty where true select n limit 3; len(got) != 0 {
		panic(fmt.Sprintf("empty source: got %v, want []", got))
	}

	// limit 1 = "first"
	check("first",
		from p in people where p.age > 26 orderby p.age descending select p.name limit 1,
		[]string{"Eve"})

	// N as a variable, an expression, and an untyped constant expression
	k := 2
	check("variable",
		from n in numbers where true select n limit k,
		[]int{0, 1})
	check("expression",
		from n in numbers where true select n limit len(numbers)/2,
		[]int{0, 1, 2, 3, 4})
	check("constant expression",
		from n in numbers where true select n limit 1+1,
		[]int{0, 1})

	// other integer types are converted to int
	var k64 int64 = 3
	var k8 uint8 = 1
	check("int64",
		from n in numbers where true select n limit k64,
		[]int{0, 1, 2})
	check("uint8",
		from n in numbers where true select n limit k8,
		[]int{0})

	// N is evaluated exactly once, not once per element
	calls = 0
	check("evaluated once",
		from n in numbers where true select n limit next(),
		[]int{0, 1})
	if calls != 1 {
		panic(fmt.Sprintf("evaluated once: next() called %d times, want 1", calls))
	}

	// N can't see X: an outer variable with the same name as X is used instead
	num := 3
	check("outer name",
		from num in numbers where true orderby num descending select num limit num,
		[]int{9, 8, 7})

	// the cut can fall between equal keys; the stable sort keeps Ann before Cat
	check("tie",
		from p in people where true orderby p.age select p.name limit 3,
		[]string{"Dan", "Bob", "Ann"})

	// limit on a select that changes the element type
	check("select field",
		from p in people where true select p.name limit 2,
		[]string{"Ann", "Bob"})

	// limit in a subquery, and on the outer query
	check("inner limit",
		from p in (from q in people where true orderby q.age descending select q limit 3) where p.age < 33 select p.name,
		[]string{"Ann", "Cat"})
	check("both limits",
		from x in (from y in numbers where true orderby y descending select y limit 5) where x%2 == 1 select x limit 2,
		[]int{9, 7})
}
