package main

func main() {
	var sum int

	// we cannot use var to initialize our for loop
	for i := 1; i <= 5; i++ {
		sum += i
		//println(sum)
	}
	println("\t", sum)

	println("\n next example: count down \n")
	// count down
	n := 5
	for n > 0 {
		println("\t", n)
		n--
	}
	println("\n next example: printing odd nums less than 8 \n")
	// printing odd nums less than 8
	for i := 0; i < 15; i++ {
		if i >= 8 {
			break
		}
		if i%2 == 0 {
			continue
		}
		println("\t", i)
	}
}
