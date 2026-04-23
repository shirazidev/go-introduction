package main

import "fmt"

/*
این الگو برای ایجاد یک دامنهٔ (Scope) موقت و ایزوله مفید است و در سناریوهای پیشرفته‌تر مانند goroutineها کاربرد دارد.
*/

func main() {
	func(message string) {
		fmt.Println(message)
	}("Hello, Immediately Invoked Function Expression (IIFE)!")
}
