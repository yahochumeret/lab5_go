package main

import (
	"fmt"
	"lab5-interfaces/tasks"
)

func main() {
	fmt.Println(" Лабораторная работа №5 ")

	fmt.Println("\n Задание 1: Создание людей ")
	people := tasks.Task1() 

	fmt.Println("\n Задание 2: Birthday ")
	tasks.Task2(people) 

	fmt.Println("\n Задание 3: Circle ")
	tasks.Task3()

	fmt.Println("\n Задание 4 и 5: Интерфейс Shape ")
	tasks.Task4And5()

	fmt.Println("\n Задание 6: Stringer для Book ")
	tasks.Task6()
}
