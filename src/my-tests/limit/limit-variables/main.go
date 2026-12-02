package main

import "fmt"

// expected output: 0 2
func main() {
	numbers := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}

	// the limit can be a variable, not just a constant
	k := 2
	var firstEvens = from n in numbers where n%2 == 0 select n limit k

	// execute the query to produce the results
	for _, n := range firstEvens {
		fmt.Printf("%d ", n)
	}
	fmt.Println()
}
