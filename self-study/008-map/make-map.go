package main

import "fmt"

func main() {
	ages := make(map[string]int)
	ages["Alice"] = 30
	ages["Bob"] = 40
	fmt.Println(ages)
}
