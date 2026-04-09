package main

import "fmt"

func main() {
	// defining a empty array with specific length and type
	var scores [5]int
	fmt.Println(scores)

	var numbers = [5]int{1, 2, 3, 4, 5}
	fmt.Println(numbers)

	seasons := [...]string{"Spring", "Summer", "Autum", "Winter"}
	fmt.Println(seasons)
	fmt.Println(seasons[0], seasons[1])
	fmt.Println(len(seasons))
	seasons[0] = "SPRING"
	fmt.Println(seasons[0])

}
