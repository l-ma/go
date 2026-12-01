// run

// tests for the optional orderby clause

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

func main() {
	scores := []int{90, 71, 82, 93, 75, 82}

	// descending (the LINQ docs example)
	check("descending",
		from score in scores where score > 80 orderby score descending select score,
		[]int{93, 90, 82, 82})

	// explicit ascending, and ascending as the default
	check("explicit ascending",
		from score in scores where score > 80 orderby score ascending select score,
		[]int{82, 82, 90, 93})
	check("default ascending",
		from score in scores where score > 80 orderby score select score,
		[]int{82, 82, 90, 93})

	// key differs from the result; Ann and Cat have equal keys and should stay in their original order
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}}
	check("key differs from result, stable",
		from p in people where true orderby p.age select p.name,
		[]string{"Dan", "Bob", "Ann", "Cat"})
	check("descending, stable",
		from p in people where true orderby p.age descending select p.name,
		[]string{"Ann", "Cat", "Bob", "Dan"})

	// string keys
	check("string keys",
		from p in people where p.age > 20 orderby p.name descending select p.age,
		[]int{30, 25, 30})

	// nothing to sort
	check("nothing to sort",
		from n in []int{} where true orderby n select n,
		[]int{})
}
