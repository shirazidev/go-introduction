package main

import "fmt"

/*
	We cannot add a key or a value to a nil map!
	This could make a panic error.
	This should be used to return empty maps.
*/

func nilMap() {
	var ages map[string]int
	fmt.Println(ages)
	fmt.Println(ages == nil)
}
