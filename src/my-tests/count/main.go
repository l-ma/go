package main

import "fmt"

// expected output: 2
func main() {
	nums := []int{1, 2, 3, 4, 5}

	// a query as the source (Y) of another query:
	// the inner query gives [30 40 50], the outer one keeps those under 50 and adds 1
	var subQueryCount = from x in (from n in nums where n > 2 select n * 10) where x < 50 select x + 1 count

	fmt.Println(subQueryCount)
}