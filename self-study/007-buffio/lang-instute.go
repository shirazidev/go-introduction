/*
	my answer

package main

import (

	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

)

	func main() {
		scanner := bufio.NewScanner(os.Stdin)

		if !scanner.Scan() {
			return
		}
		n, _ := strconv.Atoi(scanner.Text())

		for i := 0; i < n; i++ {
			scanner.Scan()
			teacherName := scanner.Text()

			scanner.Scan()
			percentagesStr := strings.Fields(scanner.Text())

			sum := 0.0
			count := 0

			for _, p := range percentagesStr {
				var val int
				fmt.Sscan(p, &val)
				sum += float64(val)
				count++
			}
			avg := sum / float64(count)
			var result string
			if avg >= 80 {
				result = "Excellent"
			} else if avg >= 60 {
				result = "Very Good"
			} else if avg >= 40 {
				result = "Good"
			} else {
				result = "Fair"
			}
			fmt.Printf("%s %s\n", teacherName, result)
		}
	}
*/
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var n int
	fmt.Scanln(&n)

	scanner := bufio.NewScanner(os.Stdin)

	for i := 0; i < n; i++ {
		scanner.Scan()
		instructorName := scanner.Text()

		scanner.Scan()
		scoreStrings := strings.Fields(scanner.Text())

		var totalScore int = 0
		var numScores int = 0

		for _, scoreStr := range scoreStrings {
			score, _ := strconv.Atoi(scoreStr)
			totalScore += score
			numScores++
		}

		var averageScore float64
		if numScores > 0 {
			averageScore = float64(totalScore) / float64(numScores)
		} else {
			averageScore = 0
		}

		var evaluation string
		if averageScore >= 80 {
			evaluation = "Excellent"
		} else if averageScore >= 60 {
			evaluation = "Very Good"
		} else if averageScore >= 40 {
			evaluation = "Good"
		} else {
			evaluation = "Fair"
		}

		fmt.Println(instructorName, evaluation)
	}
}
