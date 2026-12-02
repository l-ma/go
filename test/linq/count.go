// run

// tests for the optional count clause: the query's value is the number of results (an int)

package main

import (
	"fmt"
	"slices"
)

type person struct {
	name string
	age  int
}

// checkInt compares a count with the expected number
func checkInt(name string, got, want int) {
	if got != want {
		panic(fmt.Sprintf("%s: got %d, want %d", name, got, want))
	}
}

func check[T comparable](name string, got, want []T) {
	if !slices.Equal(got, want) {
		panic(fmt.Sprintf("%s: got %v, want %v", name, got, want))
	}
}

func main() {
	nums := []int{1, 2, 3, 4, 5}
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}}

	// basic: how many elements match
	checkInt("basic",
		from n in nums where n > 2 select n count,
		3)

	// no where: counts everything
	checkInt("no where",
		from n in nums select n count,
		5)

	// nothing matches, and an empty source
	checkInt("no matches",
		from n in nums where n > 100 select n count,
		0)
	var empty []int
	checkInt("empty source",
		from n in empty select n count,
		0)

	// array source
	arr := [3]string{"a", "b", "c"}
	checkInt("array",
		from s in arr where s != "b" select s count,
		2)

	// select doesn't change the count, whatever its type
	checkInt("select field",
		from p in people where p.age == 30 select p.name count,
		2)
	checkInt("select comparison",
		from n in nums select n > 2 count,
		5)
	// (and the same comparison without count: a []bool, so tmp's type must come from the writer)
	check("select comparison, no count",
		from n in nums select n > 2,
		[]bool{false, false, true, true, true})

	// orderby doesn't change the count
	checkInt("orderby",
		from p in people orderby p.age descending select p.name count,
		4)

	// count after limit: the limit applies first
	checkInt("limit smaller",
		from n in nums select n limit 2 count,
		2)
	checkInt("limit bigger",
		from n in nums where n%2 == 1 select n limit 10 count,
		3)

	// the result is a plain int: assign it, do arithmetic with it
	var c int = from n in nums where n%2 == 0 select n count
	checkInt("int variable", c*10+1, 21)

	// count on a subquery's results
	checkInt("count of a subquery",
		from x in (from n in nums where n > 2 select n * 10) where x < 50 select x + 1 count,
		2)

	// count inside another query (in parentheses, so the inner query owns the count)
	check("count inside where",
		from n in nums where (from m in nums where m < n select m count) == 2 select n,
		[]int{3})
	check("count inside select",
		from n in nums select (from m in nums where m < n select m count),
		[]int{0, 1, 2, 3, 4})

	// "count" as an ordinary variable name, in where and as A (then also as the clause)
	count := 3
	check("count as variable",
		from n in nums where n > count select n,
		[]int{4, 5})
	checkInt("count as A and as clause",
		from n in nums where n < count select count count,
		2)
}
