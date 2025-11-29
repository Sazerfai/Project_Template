package main

import "fmt"

func main() {
	// Задание 1
	input1 := []int{4, 4, 2, 5, 6, 5, 2, 1, 4}
	fmt.Println(UniqueInts(input1)) // Вывод должен быть  [4 2 5 6 1]

	// Задание 2
	input2 := []int{1, 2, 3, 4, 5}
	fmt.Println(SquareWorker(input2)) // Вывод должен быть  [4 9 16 25 1] - порядок случаен

	// Задание 3
	RunCounter()
}
