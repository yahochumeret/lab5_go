package book

import "fmt"


type BookDisplay interface {
	Display() string
}

type Book struct {
	Title  string
	Author string
	Year   int
	Pages  int
}

func New(title, author string, year, pages int) *Book {
	return &Book{
		Title:  title,
		Author: author,
		Year:   year,
		Pages:  pages,
	}
}


func (b Book) Display() string {
	return fmt.Sprintf("«%s» — %s (%d, %d стр.)",
		b.Title, b.Author, b.Year, b.Pages)
}
