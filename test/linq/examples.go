// run

// all the example programs from src/my-tests in one self-checking file,
// one block per program (same data and queries), so every clause is covered together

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

func checkInt(name string, got, want int) {
	if got != want {
		panic(fmt.Sprintf("%s: got %d, want %d", name, got, want))
	}
}

func main() {
	// first-test: where + select
	{
		numbers := []int{0, 1, 2, 3, 4, 5, 6}
		var numQuery = from num in numbers where (num % 2) == 0 select num
		check("first-test", numQuery, []int{0, 2, 4, 6})
	}

	// with-orderby: where + orderby descending
	{
		scores := []int{90, 71, 82, 93, 75, 82}
		var scoreQuery = from score in scores where score > 80 orderby score descending select score
		check("with-orderby", scoreQuery, []int{93, 90, 82, 82})
	}

	// optional-where: no where clause, select a field
	{
		people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}, {"Eve", 35}}
		var names = from p in people select p.name
		check("optional-where", names, []string{"Ann", "Bob", "Cat", "Dan", "Eve"})
	}

	// subquery: a query as the source of another query
	{
		nums := []int{1, 2, 3, 4, 5}
		var subQuery = from x in (from n in nums where n > 2 select n * 10) where x < 50 select x + 1
		check("subquery", subQuery, []int{31, 41})
	}

	// limit/limit-top-scores: where + orderby descending + limit
	{
		scores := []int{90, 71, 82, 93, 75, 82}
		var topThree = from score in scores where score > 80 orderby score descending select score limit 3
		check("limit-top-scores", topThree, []int{93, 90, 82})
	}

	// limit/limit-variables: limit with a variable
	{
		numbers := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
		k := 2
		var firstEvens = from n in numbers where n%2 == 0 select n limit k
		check("limit-variables", firstEvens, []int{0, 2})
	}

	// limit/limit-people: no where + orderby + select a field + limit
	{
		people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}, {"Eve", 35}}
		var youngestTwo = from p in people orderby p.age select p.name limit 2
		check("limit-people", youngestTwo, []string{"Dan", "Bob"})
	}

	// count: the query's value is the number of results (an int)
	{
		nums := []int{1, 2, 3, 4, 5}
		var subQueryCount = from x in nums where x < 3 select x + 1 count
		checkInt("count", subQueryCount, 2)
	}
}
