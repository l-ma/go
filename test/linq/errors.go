// errorcheck -e

// test the type checker's errors for queries

package main

type person struct{ name string }

func main() {
	xs := []int{1, 2, 3}
	people := []person{{"Ann"}}

	_ = from x in 5 where true select x          // ERROR "cannot query over"
	_ = from x in xs where x select x            // ERROR "non-boolean condition in where clause"
	_ = from x in xs where true orderby x > 1 select x  // ERROR "cannot order by"
	_ = from p in people where true orderby p select p  // ERROR "cannot order by"
	_ = from x in xs where y > 0 select x        // ERROR "undefined: y"
	_ = from x in xs select y                    // ERROR "undefined: y" "declared and not used: x"
	_ = from x in xs orderby x > 1 select x      // ERROR "cannot order by"
	_ = from x in x select x                     // ERROR "undefined: x"

	f := 2.5
	_ = from x in xs where true select x limit "two" // ERROR "must be an integer"
	_ = from x in xs where true select x limit 1.5   // ERROR "must be an integer"
	_ = from x in xs where true select x limit f     // ERROR "must be an integer"
	_ = from x in xs where true select x limit x     // ERROR "undefined: x"

	var s []int = from x in xs select x count        // ERROR "cannot use"
	_ = s
	_ = (from x in xs select x count)[0]             // ERROR "cannot index"

	_ = from x in xs where true select x
	_ = x // ERROR "undefined: x"
}
