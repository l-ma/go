package main

import "fmt"

type person struct {
	name string
	age  int
}

// expected output: Dan Bob
func main() {
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}, {"Eve", 35}}

	// the two youngest people's names: sort by age, select the name, keep the first 2
	var youngestTwo = from p in people orderby p.age select p.name limit 2

	for _, name := range youngestTwo {
		fmt.Printf("%s ", name)
	}
	fmt.Println()
}
