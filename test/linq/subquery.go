// run

// test queries nested inside other queries

package main

import (
	"fmt"
	"slices"
)

type City struct {
	Name       string
	Population int
}

type Country struct {
	Name   string
	Cities []City
}

func check[T comparable](name string, got, want []T) {
	if !slices.Equal(got, want) {
		panic(fmt.Sprintf("%s: got %v, want %v", name, got, want))
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5}

	// a query as the source of another query
	// inner query runs first and the outer query goes over its result
	check("query as Y",
		from x in (from n in nums where n > 2 select n * 10) where x < 50 select x + 1,
		[]int{31, 41})

	// the inner query can reuse the outer variable's name
	check("same variable name inside and outside",
		from x in (from x in nums where x%2 == 1 select x) where x > 1 select x * x,
		[]int{9, 25})

	// orderby in the inner query and in both queries
	check("orderby in the inner query",
		from x in (from n in nums where true orderby n descending select n) where x != 3 select x,
		[]int{5, 4, 2, 1})
	check("orderby in both queries",
		from x in (from n in nums where n > 1 orderby n descending select n) where true orderby x % 3 select x,
		[]int{3, 4, 5, 2})

	// a query inside where: the inner query uses the outer variable n
	// (keep n if exactly two numbers are smaller than it)
	check("query inside where",
		from n in nums where len(from m in nums where m < n select m) == 2 select n,
		[]int{3})

	// a query inside select: one inner query per outer element
	// (for each n, how many numbers are smaller than it)
	check("query inside select",
		from n in nums where true select len(from m in nums where m < n select m),
		[]int{0, 1, 2, 3, 4})

	// the query from the LINQ docs, with the inner list picked by the outer query
	countries := []Country{
		{"Japan", []City{{"Tokyo", 37_833_000}, {"Kyoto", 1_464_000}}},
		{"India", []City{{"Delhi", 30_290_000}, {"Mumbai", 20_411_000}}},
	}
	check("cities of the first country with a big city",
		from c in (from country in countries where len(country.Cities) > 0 select country.Cities[0]) where c.Population > 30_000_000 select c.Name,
		[]string{"Tokyo", "Delhi"})
}
