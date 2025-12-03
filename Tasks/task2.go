package main

import "sync"

//TODO: Написать функцию SquareWorker(nums []int) []int, которая:
//TODO: Стартует горутину для каждого числа из nums,
//TODO: Каждая горутина возводит число в квадрат и отправляет в общий канал,
//TODO: Главная горутина собирает результаты и возвращает слайс тех же размеров, порядок значений не важен

func SquareWorker(nums []int) []int {
	res := make([]int, 0, len(nums))

	resChan := make(chan int)

	var wg sync.WaitGroup

	for _, n := range nums {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			n *= n
			resChan <- n
		}(n)
	}
	//Закрытие и формат с отдельным выполнением сделал по аналогии с управжнениями что делал с нейронками
	//В такой форме можно работать и с передачей значений через методы в том числе
	go func() {
		wg.Wait()
		close(resChan)
	}()

	for rsch := range resChan {
		res = append(res, rsch)
	}
	//Не круто что в цикле аппендим, но я пока не придумал как можно ещё красиво сделать
	return res
}
