package main

import (
	"fmt"

	"catalogapp/catalog"
)

type Member struct {
	ID    int
	Name  string
	Email string
}

type Shelf struct{ titles []string }

func (s *Shelf) Add(t string) { s.titles = append(s.titles, t) }

func byAuthor(books []catalog.Book) map[string][]catalog.Book {
	m := make(map[string][]catalog.Book)
	for _, b := range books {
		m[b.Author] = append(m[b.Author], b)
	}
	return m
}

type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (catalog.Book, error) {
	return catalog.Book{}, catalog.ErrNotFound
}

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)
	if err != nil {
		fmt.Println("not found:", id)
		return
	}
	fmt.Println("found:", b)
}

func main() {

	m1 := Member{ID: 1, Name: "Aruzhan", Email: "aruzhan@astanait.edu.kz"}
	var m2 Member
	m2.ID = 2
	m2.Name = "Dias"
	m2.Email = "dias@astanait.edu.kz"
	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)
	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	scores := map[string]int{"aigerim": 0, "daniyar": 85}
	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		v, ok := scores[name]
		if !ok {
			fmt.Println(name, "- no such student")
		} else if v == 0 {
			fmt.Println(name, "- score 0 (present)")
		} else {
			fmt.Println(name, "- score", v)
		}
	}

	books := []catalog.Book{
		{ID: 1, Title: "The Go Programming Language", Author: "Donovan & Kernighan", Year: 2015},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
	}
	perYear := make(map[int]int)
	for _, b := range books {
		perYear[b.Year]++
	}
	fmt.Println("books from 2022:", perYear[2022])

	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))

	for _, b := range byAuthor(books)["Alex Edwards"] {
		fmt.Println(b.Title)
	}

	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	show(emptyFinder{}, 5)
}
