package main

import "fmt"

type City struct {
	Name       string
	Population int64
}

func (c City) String() string {
	return fmt.Sprintf("City { Name = %s, Population = %d }", c.Name, c.Population)
}

// Where is the Go version of LINQ's method syntax (cities.Where(c => ...)).
// Go has no extension methods, so it's a generic function taking the slice
// and a func literal in place of the C# lambda.
func Where[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

// Expected output (both queries):
// City { Name = Tokyo, Population = 37833000 }
// City { Name = Delhi, Population = 30290000 }
func main() {
	cities := []City{
		{"Tokyo", 37_833_000},
		{"Delhi", 30_290_000},
		{"Shanghai", 27_110_000},
		{"São Paulo", 22_043_000},
	}

	// query syntax (our from expression)
	queryMajorCities := from city in cities where city.Population > 30_000_000 select city

	fmt.Println("queryMajorCities:")
	// execute the query to produce the results
	for _, city := range queryMajorCities {
		fmt.Println(city)
	}

	// method-based syntax (plain Go, no compiler changes involved)
	queryMajorCities2 := Where(cities, func(c City) bool { return c.Population > 30_000_000 })

	fmt.Println("queryMajorCities 2:")
	// execute the query to produce the results
	for _, city := range queryMajorCities2 {
		fmt.Println(city)
	}
}
