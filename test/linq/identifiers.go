// run

// from, in, where, orderby, ascending and descending are contextual keywords so they should still work as ordinary identifiers outside a query

package main

import (
	"fmt"
	"slices"
)

func check[T comparable](name string, got, want []T) {
	if !slices.Equal(got, want) {
		panic(fmt.Sprintf("%s: got %v, want %v", name, got, want))
	}
}

// checkEq is check for single values
func checkEq[T comparable](name string, got, want T) {
	if got != want {
		panic(fmt.Sprintf("%s: got %v, want %v", name, got, want))
	}
}

func sum(from, in int) int { return from + in }

func main() {
	from := 1
	in := 2
	where := 3
	orderby, ascending, descending := 4, 5, 6

	checkEq("from - in + where", from-in+where, 2)
	checkEq("from * 2", from*2, 2)
	checkEq("from, in as parameter names", sum(from, in), 3)
	checkEq("orderby, ascending, descending", orderby+ascending+descending, 15)

	// identifiers named like keywords can also be used inside a query
	xs := []int{1, 2, 3, 4}
	check("keyword-named variables inside a query",
		from x in xs where x > where select x + from,
		[]int{5})
}
