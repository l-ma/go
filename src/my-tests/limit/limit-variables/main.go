package main

import "fmt"

func main() {
	numbers := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	// limit with a variable
	// expected: [0 2]
	k := 2
	fmt.Println("variable:", from n in numbers where n%2 == 0 select n limit k)

	// limit bigger than the number of results: everything is kept
	// expected: [0 2 4 6 8]
	fmt.Println("too big:", from n in numbers where n%2 == 0 select n limit 100)

	// limit 0: empty result
	// expected: []
	fmt.Println("zero:", from n in numbers where n%2 == 0 select n limit 0)

	// limit with an expression
	// expected: [0 1 2 3 4]
	fmt.Println("expression:", from n in numbers where true select n limit len(numbers)/2)

	// an outer variable with the same name as X: limit sees the OUTER num (3),
	// because N is checked before the query's num is declared
	// expected: [9 8 7]
	num := 3
	fmt.Println("outer name:", from num in numbers where true orderby num descending select num limit num)

	// a non-int integer type is converted to int
	// expected: [0 1]
	var k64 int64 = 2
	fmt.Println("int64:", from n in numbers where true select n limit k64)
}
