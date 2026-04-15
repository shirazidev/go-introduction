package main

import "fmt"

func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}
func square(num int) int {
	return num * num
}

func devide(a, b float64) (float64, bool) {
	if b == 0 {
		return 0, false
	}
	return a / b, true
}

func main() {
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum(199, 222, 333))
	fmt.Printf("the square of 25 is %d\n", square(25))
	result, ok := devide(10.0, 2.0)
	if ok {
		fmt.Printf("The result is %f\n", result)
	} else {
		fmt.Println("Cannot devide by zero")
	}
	_, ok = devide(5.0, 0.0)
	if !ok {
		fmt.Println("Division failed as expected")
	}
}
