package main

func main() {
	day := "Friday"

	switch day {
	case "Saturday":
		println("This is start of the week, Don't give up")
	case "Sunday":
		println("This is start of the week, Don't give up")
	case "Thursday", "Friday":

		println("Enjoy your weekend <3")
	default:
		println("This is a regular day, Don't give up")

	}

}
