package tasks

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"lab5-interfaces/person"
)

func Task1() []person.Person {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println(" Создание людей ")
	fmt.Println("(введите 'exit' в поле имени для завершения)")

	people := []person.Person{}

	for {
		fmt.Println("\n Новый человек ")

		
		fmt.Print("Введите имя: ")
		name, _ := reader.ReadString('\n')
		name = strings.TrimSpace(name)

		if strings.ToLower(name) == "exit" {

			break
		}

		if name == "" {
			fmt.Println(" Имя не может быть пустым!")
			continue
		}

		
		fmt.Print("Введите возраст: ")
		ageStr, _ := reader.ReadString('\n')
		ageStr = strings.TrimSpace(ageStr)

		age, err := strconv.Atoi(ageStr)
		if err != nil {
			fmt.Printf(" '%s' — не число!\n", ageStr)
			continue
		}

		
		p := person.New(name, age)
		people = append(people, *p)
		fmt.Printf(" Добавлен: %v\n", p)
	}

	
	fmt.Println("\n Все люди ")
	if len(people) == 0 {
		fmt.Println("  (никого не добавлено)")
		return people
	}

	for i, p := range people {
		fmt.Printf("  [%d] %v\n", i, p) 
	}

	return people
}
