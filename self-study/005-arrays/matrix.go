package main

import "fmt"

func main() {
	var matrix [2][3]int
	matrix[0][1] = 5
	matrix[1][2] = 10

	fmt.Println(matrix)

	board := [3][3]string{
		{"x", "o", "x"},
		{"o", "x", "o"},
		{"x", "o", "o"},
	}
	fmt.Println(board)
	fmt.Println(board[2][0])
}
