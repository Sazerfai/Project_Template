package main

import (
	"fmt"
	"sync"
)

//TODO: Реализовать потокобезопасный счётчик:
//TODO: Тип type Counter struct { value int; mu sync.Mutex }.
//TODO: Методы Inc() и Value().
//TODO: Запустить, 100 горутин, каждая инкрементирует счётчик 1000 раз.
//TODO: В конце вывести итоговое значение и убедиться, что оно корректно.

type Counter struct {
	value int
	mu    sync.Mutex
}

func (c *Counter) Inc() {
	c.mu.Lock()
	c.value++
	c.mu.Unlock()
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func RunCounter() {
	c := &Counter{}

	var wg sync.WaitGroup

	workers := 100
	increment := 1000

	wg.Add(workers)

	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for inc := 0; inc < increment; inc++ {
				c.Inc()
			}
		}()
	}
	wg.Wait()
	fmt.Println("final:", c.Value())
}

//Я честно не совсем понял зачем нужен мьютекс тут, каналы бы сработали в разы лучше
//Разве что способ обучения работе с мютексом, я думаю
//Я помню ты говорил про атомики ещё, но я с ними ещё не работал, позже в будущем гляну
