package main

import "fmt"

func main() {
	letters := []string{"a", "b", "c", "d", "e", "f", "g"}

	for index, letter := range letters {
		fmt.Println(index, letter)
	}
}
