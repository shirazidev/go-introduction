package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
)

type Book struct {
	isbn  int
	title string
}

func main() {
	in := bufio.NewReader(os.Stdin)
	var n int
	fmt.Fscan(in, &n)
	m := make(map[int]string, n)

	for i := 0; i < n; i++ {
		var cmd string
		fmt.Fscan(in, &cmd)
		if cmd == "ADD" {
			var isbn int

			fmt.Fscan(in, &isbn)
			title, err := in.ReadString('\n')
			if err != nil && err.Error() != "EOF" {
				log.Fatal(err)
			}

			title = strings.TrimSpace(title)
			m[isbn] = title
		}
		if cmd == "REMOVE" {
			var isbn int
			fmt.Fscan(in, &isbn)
			delete(m, isbn)
		}
	}
	books := make([]Book, 0, len(m))

	for isbn, title := range m {
		books = append(books, Book{isbn: isbn, title: title})
	}

	sort.Slice(books, func(i, j int) bool {

		if books[i].title == books[j].title {
			return books[i].isbn < books[j].isbn
		}

		return books[i].title < books[j].title
	})
	for _, b := range books {
		fmt.Println(b.isbn)
	}
}
