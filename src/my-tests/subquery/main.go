package main

import "fmt"

type City struct {
	Name       string
	Population int
}

type Country struct {
	Name   string
	Cities []City
}

// Queries nested inside other queries
func main() {
	nums := []int{1, 2, 3, 4, 5}

	// a query as the source of another query
	// expected: [31 41]
	fmt.Println("query as Y:", from x in (from n in nums where n > 2 select n * 10) where x < 50 select x + 1)

	// the inner query reuses the outer variable's name
	// expected: [9 25]
	fmt.Println("same variable name:", from x in (from x in nums where x%2 == 1 select x) where x > 1 select x * x)

	// orderby in the inner query
	// expected: [5 4 2 1]
	fmt.Println("orderby in inner:", from x in (from n in nums where true orderby n descending select n) where x != 3 select x)

	// orderby in both queries (5 and 2 both have key 2, stable sort keeps 5 first)
	// expected: [3 4 5 2]
	fmt.Println("orderby in both:", from x in (from n in nums where n > 1 orderby n descending select n) where true orderby x % 3 select x)

	// a query inside where, using the outer variable n
	// expected: [3]
	fmt.Println("query inside where:", from n in nums where len(from m in nums where m < n select m) == 2 select n)

	// a query inside select: one inner query per outer element
	// expected: [0 1 2 3 4]
	fmt.Println("query inside select:", from n in nums where true select len(from m in nums where m < n select m))

	// the LINQ docs data, picking each country's first city
	// expected: [Tokyo Delhi]
	countries := []Country{
		{"Japan", []City{{"Tokyo", 37_833_000}, {"Kyoto", 1_464_000}}},
		{"India", []City{{"Delhi", 30_290_000}, {"Mumbai", 20_411_000}}},
	}
	fmt.Println("countries:", from c in (from country in countries where len(country.Cities) > 0 select country.Cities[0]) where c.Population > 30_000_000 select c.Name)
}
