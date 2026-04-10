package main

import "fmt"

func main() {
	s := make([]int, 0, 2)
	fmt.Printf("len: %d, cap: %d\n", len(s), cap(s))

	s = append(s, 1, 2)
	fmt.Printf("len: %d, cap: %d\n", len(s), cap(s))

	s = append(s, 3)
	fmt.Printf("len: %d, cap: %d\n", len(s), cap(s))
	fmt.Println(s)

}
