package main

import (
	"fmt"
)

func main() {
	y := 42
	z := 42.0
	fmt.Printf("%v 's type is %T\n", y, y)
	fmt.Printf("%v 's type is %T\n", z, z)

	var m float32 = 43.742
	fmt.Printf("%v 's type is %T\n", m, m)
	z = float64(m)
	fmt.Printf("%v 's type is %T\n", z, z)
}
