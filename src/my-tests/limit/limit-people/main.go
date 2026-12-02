package main

import "fmt"

type person struct {
	name string
	age  int
}

func main() {
	people := []person{{"Ann", 30}, {"Bob", 25}, {"Cat", 30}, {"Dan", 20}, {"Eve", 35}}

	// the two youngest people's names
	// expected: [Dan Bob]
	fmt.Println("youngest two:", from p in people where true orderby p.age select p.name limit 2)

	// the oldest person over 26 (limit 1 = "first")
	// expected: [Eve]
	fmt.Println("oldest:", from p in people where p.age > 26 orderby p.age descending select p.name limit 1)

	// limit cuts between equal keys: Ann and Cat are both 30, stable sort keeps Ann first
	// expected: [Dan Bob Ann]
	fmt.Println("tie:", from p in people where true orderby p.age select p.name limit 3)

	// limit inside a subquery: take the 3 oldest, then keep only those under 33
	// expected: [Ann Cat]
	fmt.Println("subquery:", from p in (from q in people where true orderby q.age descending select q limit 3) where p.age < 33 select p.name)
}
