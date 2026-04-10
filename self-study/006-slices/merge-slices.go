package main

import "fmt"

func main() {
	even := []int{1, 3, 5}
	odd := []int{2, 4}

	numbers := append(odd, even...)
	fmt.Println(numbers)
}
