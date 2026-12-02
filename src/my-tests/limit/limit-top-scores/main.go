package main

import "fmt"

// expected output: 93 90 82
func main() {
	// data source
	scores := []int{90, 71, 82, 93, 75, 82}

	// top 3 scores above 80: sort first, then cut to 3
	var topThree = from score in scores where score > 80 orderby score descending select score limit 3

	for _, s := range topThree {
		fmt.Printf("%d ", s)
	}
	fmt.Println()
}
