package main

import "fmt"

// expected output: a compile error, not a run:
//
//	./main.go:12:39: where clause can't contain 10
func main() {
	nums := []int{5, 10, 15, 20}

	// change 10 to anything else (e.g., 11) and it runs and prints 5 and 10
	var small = from x in nums where x < 10 select x

	for _, x := range small {
		fmt.Println(x)
	}
}
