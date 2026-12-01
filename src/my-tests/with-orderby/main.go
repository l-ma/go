package main

import "fmt"

// Expected output: 93 90 82 82
func main() {
	// data source
	scores := []int{90, 71, 82, 93, 75, 82}

	// query expression (must stay on one line: Go inserts a semicolon
	// after a name at the end of a line)
	var scoreQuery = from score in scores where score > 80 orderby score descending select score

	// execute the query to produce the results
	for _, testScore := range scoreQuery {
		fmt.Printf("%d ", testScore)
	}
	fmt.Println()
}
