package tasks

import (
	"fmt"

	"lab5-interfaces/person"
)


func Task2(people []person.Person) {
	if len(people) == 0 {
		fmt.Println(" Список людей пуст! Сначала заполните его в Задании 1.")
		return
	}

	fmt.Println("До дня рождения:")
	for i, p := range people {
		fmt.Printf("  [%d] %v\n", i, p)
	}

	
	for i := range people {
		people[i].Birthday() 
	}

	fmt.Println("\nПосле Birthday():")
	for i, p := range people {
		fmt.Printf("  [%d] %v\n", i, p)
	}
}
