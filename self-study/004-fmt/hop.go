package main

import "fmt"

func main() {
	var p, q int
	var i int = 1
	fmt.Scan(&p, &q)

	for i <= q {
		if i%p == 0 {
			for j := 0; j < i/p; j++ {
				fmt.Print("Hope")
				if j < i/p-1 {
					fmt.Print(" ")
				}
			}
			fmt.Println()
		} else if i%p != 0 {
			fmt.Println(i)
		}
		i++
	}
}
