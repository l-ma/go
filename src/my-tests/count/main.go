package main

import "fmt"

// expected output: 2
func main() {
	nums := []int{1, 2, 3, 4, 5}

	// a query as the source (Y) of another query:
	// the inner query gives [30 40 50], the outer one keeps those under 50 and adds 1
	var subQueryCount = from x in nums where x < 3 select x + 1 count

	fmt.Println(subQueryCount)
}