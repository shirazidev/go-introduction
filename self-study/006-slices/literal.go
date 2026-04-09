package main

import "fmt"

func main() {
	lessons := []string{"Math", "Scientific", "Physics"}
	fmt.Printf("%v\n", lessons)
	fmt.Println(lessons)
	fmt.Println(len(lessons))
	fmt.Println(cap(lessons))
	numbers := make([]int, 5)
	fmt.Printf("%v\n", numbers)

	/*
		creating slices from a array or slice
		if the slices have changes, the main array changes too
		and that's because they're pointing to the same memory
	*/
	colors := [5]string{"Red", "Green", "Blue", "Yellow", "Purple"}
	subset := colors[1:3]
	fmt.Printf("%v\n", subset)
	s1 := colors[:2]
	s2 := colors[2:]
	s3 := colors[:]
	fmt.Printf("\n%v\n%v\n%v\n", s1, s2, s3)

	/*

	 */
	var s []int
	fmt.Println("\n", s)
	fmt.Println("\n", s == nil)
	fmt.Println("\n", len(s), cap(s))
}
