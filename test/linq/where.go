// run

// basic query test with from X in Y where E select A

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

func main() {
	numbers := []int{0, 1, 2, 3, 4, 5, 6}

	var numQuery = from num in numbers where (num % 2) == 0 select num

	check("even numbers", numQuery, []int{0, 2, 4, 6})
}
