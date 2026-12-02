package main

import "fmt"

type person struct {
	name string
	age  int
}

// expected output: Ann Bob Cat Dan Eve
func main() {
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}, {"Eve", 35}}

	// no where clause, every person is kept
	var names = from p in people select p.name

	for _, name := range names {
		fmt.Printf("%s ", name)
	}
	fmt.Println()
}
