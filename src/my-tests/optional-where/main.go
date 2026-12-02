package main

import "fmt"

type person struct {
	name string
	age  int
}

func main() {
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}, {"Eve", 35}}

	// expected: [Ann Bob Cat Dan Eve]
	fmt.Println("names:", from p in people select p.name)
}