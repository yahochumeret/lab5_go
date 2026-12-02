package tasks

import (
	"fmt"
	"lab5-interfaces/book"
)


func Task6() {
	books := []book.Book{
		*book.New("Война и мир", "Л. Толстой", 1869, 1225),
		*book.New("Преступление и наказание", "Ф. Достоевский", 1866, 671),
		*book.New("Мастер и Маргарита", "М. Булгаков", 1967, 480),
		*book.New("1984", "Дж. Оруэлл", 1949, 328),
		*book.New("Гарри Поттер", "Дж. Роулинг", 1997, 500),
	}

	fmt.Println("Список книг:")
	for i, b := range books {
		
		fmt.Printf("  [%d] %v\n", i, b)
	}

}
