package main

import "fmt"

func getDimensions(width, height int) (area int, perimeter int) {
	area = width * height
	perimeter = 2 * (width + height)
	return
}

func main() {
	a, p := getDimensions(10, 5)
	fmt.Println("Area is: ", a)
	fmt.Println("Perimeter: ", p)
}
