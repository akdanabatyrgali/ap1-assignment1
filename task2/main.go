package main

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

type Item interface {
	ID() string
	Title() string
	LoanDays() int
}

type Book struct {
	id, title, author string
	pages             int
}

func (b Book) ID() string {
	return b.id
}

func (b Book) Title() string {
	return b.title
}

func (b Book) LoanDays() int {
	return 21
}

func (b Book) String() string {
	return fmt.Sprintf("Book %s %q", b.id, b.title)
}

type Magazine struct {
	id, title string
	issue     int
}

func (m Magazine) ID() string {
	return m.id
}

func (m Magazine) Title() string {
	return m.title
}

func (m Magazine) LoanDays() int {
	return 7
}

func (m Magazine) String() string {
	return fmt.Sprintf("Magazine %s %q", m.id, m.title)
}

type DVD struct {
	id, title string
	minutes   int
}

func (d DVD) ID() string {
	return d.id
}

func (d DVD) Title() string {
	return d.title
}

func (d DVD) LoanDays() int {
	return 3
}

func (d DVD) String() string {
	return fmt.Sprintf("DVD %s %q", d.id, d.title)
}

type ByTitle []Item

func (b ByTitle) Len() int {
	return len(b)
}

func (b ByTitle) Less(i, j int) bool {
	return strings.ToLower(b[i].Title()) <
		strings.ToLower(b[j].Title())
}

func (b ByTitle) Swap(i, j int) {
	b[i], b[j] = b[j], b[i]
}

func DueDate(it Item, borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, it.LoanDays())
}

func Describe(it Item) string {
	switch v := it.(type) {
	case Book:
		return fmt.Sprintf("by %s, %d pages",
			v.author, v.pages)

	case Magazine:
		return fmt.Sprintf("issue %d", v.issue)

	case DVD:
		return fmt.Sprintf("%d min", v.minutes)

	default:
		return "Unknown item"
	}
}

func main() {
	items := []Item{
		Book{"B-1", "The Gopher's Handbook", "A. Gopher", 352},
		Book{"B-2", "web Apps with Gin", "D. Coder", 280},
		Magazine{"M-3", "Algorithms Today", 7},
		Magazine{"M-7", "Go Monthly", 42},
		DVD{"D-1", "Gophers in Space", 96},
	}

	borrowed := time.Date(
		2026, time.September, 1,
		0, 0, 0, 0, time.UTC,
	)

	sort.Sort(ByTitle(items))

	for _, it := range items {
		fmt.Printf("%-5s %-24s %-25s due %s\n",
			it.ID(),
			it.Title(),
			Describe(it),
			DueDate(it, borrowed).Format("02 Jan 2006"),
		)
	}

	var s1 fmt.Stringer = Magazine{
		"M-3", "Algorithms Today", 7,
	}

	var s2 fmt.Stringer = DVD{
		"D-1", "Gophers in Space", 96,
	}

	fmt.Println(s1)
	fmt.Println(s2)
}
