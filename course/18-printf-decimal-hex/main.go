package main

import (
	"fmt"
)

func main() {
	adams := 42
	fmt.Printf("42 as binary: %b\n", adams)
	fmt.Printf("42 as hex: %x\n", adams)

	// Print values as both binary and hexadecimal
	a, b, c, d, e := 1312, 12, 21, 10, 20
	fmt.Printf("%v \t binary: %b \t hexa: %#x \n", a, a, a)
	fmt.Printf("%v \t binary: %b \t hexa: %#x \n", b, b, b)
	fmt.Printf("%v \t binary: %b \t hexa: %#x \n", c, c, c)
	fmt.Printf("%v \t binary: %b \t hexa: %#x \n", d, d, d)
	fmt.Printf("%v \t binary: %b \t hexa: %#x \n", e, e, e)
}
