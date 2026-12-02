// run

// tests for queries without a where clause (from X in Y [orderby ...] select A [limit N])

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
	numbers := []int{3, 1, 4, 1, 5}
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}}

	// no where: every element is kept
	check("identity",
		from n in numbers select n,
		[]int{3, 1, 4, 1, 5})

	// no where gives the same result as where true
	check("same as where true",
		from n in numbers select n,
		from n in numbers where true select n)

	// no where, select changes each element
	check("select expression",
		from n in numbers select n * 10,
		[]int{30, 10, 40, 10, 50})
	check("select field",
		from p in people select p.name,
		[]string{"Ann", "Bob", "Cat", "Dan"})

	// no where, with orderby (X must still be visible in orderby)
	check("orderby",
		from n in numbers orderby n select n,
		[]int{1, 1, 3, 4, 5})
	check("orderby descending",
		from n in numbers orderby n descending select n,
		[]int{5, 4, 3, 1, 1})
	check("orderby field, stable",
		from p in people orderby p.age select p.name,
		[]string{"Dan", "Bob", "Ann", "Cat"})

	// no where, with limit, and with orderby + limit
	check("limit",
		from n in numbers select n limit 2,
		[]int{3, 1})
	check("orderby limit",
		from p in people orderby p.age descending select p.name limit 2,
		[]string{"Ann", "Cat"})

	// array source
	arr := [3]string{"a", "b", "c"}
	check("array",
		from s in arr select s + s,
		[]string{"aa", "bb", "cc"})

	// empty and nil sources give an empty result
	var empty []int
	if got := from n in empty select n; len(got) != 0 {
		panic(fmt.Sprintf("empty source: got %v, want []", got))
	}

	// subqueries without where, inner and outer
	check("subquery",
		from x in (from n in numbers select n * 2) select x + 1,
		[]int{7, 3, 9, 3, 11})
	check("subquery mixed",
		from x in (from n in numbers orderby n select n) where x > 1 select x,
		[]int{3, 4, 5})

	// "where" used as an ordinary variable name, in Y and in A
	where := []int{7, 8}
	check("where as Y",
		from w in where select w,
		[]int{7, 8})
	k := 1
	check("where as part of A",
		from n in numbers select n + len(where) + k,
		[]int{6, 4, 7, 4, 8})
}
